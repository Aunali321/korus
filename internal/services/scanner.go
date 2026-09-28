package services

import (
	"bufio"
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/dhowden/tag"
	"github.com/fsnotify/fsnotify"
)

// lrcPattern matches LRC timestamp format [mm:ss] or [mm:ss.xx]
var lrcPattern = regexp.MustCompile(`\[\d{2}:\d{2}`)

func isLRCFormat(text string) bool {
	return lrcPattern.MatchString(text)
}

type ScanStatus struct {
	Status      string     `json:"status"`
	Phase       string     `json:"phase"`
	Progress    int        `json:"progress"`
	StartedAt   *time.Time `json:"started_at,omitempty"`
	CompletedAt *time.Time `json:"completed_at,omitempty"`
	CurrentFile string     `json:"current_file,omitempty"`
	Total       int        `json:"total"`
}

type ScannerService struct {
	db              *sql.DB
	mediaRoot       string
	excludePattern  *regexp.Regexp
	scanEmbedded    bool
	ffprobePath     string
	ffmpegPath      string
	scanning        int32
	watchEnabled    bool
	workers         int
	coverCachePath  string
	autoPlaylists   bool
	enrichEnabled   bool
	metadataService *MetadataService
	artistImgCache  string
}

func NewScannerService(db *sql.DB, mediaRoot, ffprobePath, ffmpegPath, exclude string, scanEmbeddedCover bool, watch bool, workers int, coverCachePath string, autoPlaylists bool, enrichEnabled bool, metadataURL string) *ScannerService {
	var re *regexp.Regexp
	if exclude != "" {
		re = regexp.MustCompile(exclude)
	}
	if workers < 1 {
		workers = 8
	}
	if coverCachePath == "" {
		coverCachePath = "./cache/covers"
	}

	var metaSvc *MetadataService
	if enrichEnabled && metadataURL != "" {
		metaSvc = NewMetadataService(metadataURL)
	}

	return &ScannerService{
		db:              db,
		mediaRoot:       mediaRoot,
		excludePattern:  re,
		scanEmbedded:    scanEmbeddedCover,
		ffprobePath:     ffprobePath,
		ffmpegPath:      ffmpegPath,
		watchEnabled:    watch,
		workers:         workers,
		coverCachePath:  coverCachePath,
		autoPlaylists:   autoPlaylists,
		enrichEnabled:   enrichEnabled,
		metadataService: metaSvc,
		artistImgCache:  filepath.Join(coverCachePath, "artists"),
	}
}

func (s *ScannerService) IsScanning() bool { return atomic.LoadInt32(&s.scanning) == 1 }

func (s *ScannerService) StartScan(ctx context.Context) (int64, error) {
	if !atomic.CompareAndSwapInt32(&s.scanning, 0, 1) {
		return 0, errors.New("scan already running")
	}

	// Insert scan status row immediately so it's visible to status queries
	res, err := s.db.ExecContext(ctx, `INSERT INTO scan_status(status, phase, progress, total) VALUES ('running', 'scanning', 0, 0)`)
	if err != nil {
		atomic.StoreInt32(&s.scanning, 0)
		return 0, fmt.Errorf("insert scan status: %w", err)
	}
	scanID, _ := res.LastInsertId()

	// Run the actual scan in a goroutine
	go s.runScan(scanID)

	return scanID, nil
}

func (s *ScannerService) runScan(scanID int64) {
	defer atomic.StoreInt32(&s.scanning, 0)
	ctx := context.Background()

	var files []string
	var playlists []string
	err := filepath.WalkDir(s.mediaRoot, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if s.excludePattern != nil && s.excludePattern.MatchString(path) {
				return fs.SkipDir
			}
			return nil
		}
		if s.excludePattern != nil && s.excludePattern.MatchString(path) {
			return nil
		}
		if isAudioFile(path) {
			files = append(files, path)
		} else if s.autoPlaylists && isPlaylistFile(path) {
			playlists = append(playlists, path)
		}
		return nil
	})
	if err != nil {
		_, _ = s.db.ExecContext(ctx, `UPDATE scan_status SET status='failed' WHERE id=?`, scanID)
		return
	}

	// Update total count now that we know it
	_, _ = s.db.ExecContext(ctx, `UPDATE scan_status SET total=? WHERE id=?`, len(files), scanID)

	var mu sync.Mutex
	seenSongs := map[int64]struct{}{}
	seenAlbums := map[int64]struct{}{}
	seenArtists := map[int64]struct{}{}
	var enrichInfos []songEnrichInfo

	var processedCount int64
	var currentFile atomic.Value
	currentFile.Store("")

	progressDone := make(chan struct{})
	go func() {
		ticker := time.NewTicker(500 * time.Millisecond)
		defer ticker.Stop()
		lastReported := int64(-1)
		for {
			select {
			case <-progressDone:
				count := atomic.LoadInt64(&processedCount)
				file, _ := currentFile.Load().(string)
				_, _ = s.db.ExecContext(ctx, `UPDATE scan_status SET current_file = ?, progress = ? WHERE id = ?`,
					file, count, scanID)
				return
			case <-ticker.C:
				count := atomic.LoadInt64(&processedCount)
				if count != lastReported {
					file, _ := currentFile.Load().(string)
					_, _ = s.db.ExecContext(ctx, `UPDATE scan_status SET current_file = ?, progress = ? WHERE id = ?`,
						file, count, scanID)
					lastReported = count
				}
			}
		}
	}()

	fileChan := make(chan string, len(files))
	var wg sync.WaitGroup

	for w := 0; w < s.workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for file := range fileChan {
				localSongs := map[int64]struct{}{}
				localAlbums := map[int64]struct{}{}
				localArtists := map[int64]struct{}{}

				currentFile.Store(file)

				info, err := s.ingestFile(ctx, file, localSongs, localAlbums, localArtists)
				if err != nil {
					atomic.AddInt64(&processedCount, 1)
				} else {
					mu.Lock()
					for id := range localSongs {
						seenSongs[id] = struct{}{}
					}
					for id := range localAlbums {
						seenAlbums[id] = struct{}{}
					}
					for id := range localArtists {
						seenArtists[id] = struct{}{}
					}
					if info != nil {
						enrichInfos = append(enrichInfos, *info)
					}
					mu.Unlock()

					atomic.AddInt64(&processedCount, 1)
				}
			}
		}()
	}

	for _, file := range files {
		fileChan <- file
	}
	close(fileChan)

	wg.Wait()

	close(progressDone)
	time.Sleep(100 * time.Millisecond)

	// Enrich songs with metadata (if enabled)
	if s.enrichEnabled && len(enrichInfos) > 0 {
		_, _ = s.db.ExecContext(ctx, `UPDATE scan_status SET phase = 'enriching' WHERE id = ?`, scanID)
		s.enrichSongs(ctx, scanID, enrichInfos)
	} else if len(enrichInfos) > 0 {
		// Fallback to conservative parsing when enrichment is disabled
		_, _ = s.db.ExecContext(ctx, `UPDATE scan_status SET phase = 'processing' WHERE id = ?`, scanID)
		s.fallbackArtistParsing(ctx, scanID, enrichInfos, nil)
	}

	// Reconciliation: derive albums.artist_id from song_artists. Compilation
	// albums (multiple distinct primary artists across songs) become NULL.
	// This must run after enrichment/fallback so song_artists is populated,
	// and before cleanup so phantom artists become orphan-eligible.
	log.Printf("scan: reconciling album artists")
	_, _ = s.db.ExecContext(ctx, `UPDATE scan_status SET phase = 'reconciling' WHERE id = ?`, scanID)
	if err := s.reconcileAlbumArtists(ctx); err != nil {
		log.Printf("scan: reconciliation failed: %v", err)
	}

	log.Printf("scan: starting cleanup phase")
	_, _ = s.db.ExecContext(ctx, `UPDATE scan_status SET phase = 'cleanup' WHERE id = ?`, scanID)
	if err := s.cleanup(ctx, seenSongs, seenAlbums, seenArtists); err != nil {
		log.Printf("scan: cleanup failed: %v", err)
		_, _ = s.db.ExecContext(ctx, `UPDATE scan_status SET status='failed' WHERE id=?`, scanID)
		return
	}
	log.Printf("scan: cleanup complete")

	if s.autoPlaylists {
		log.Printf("scan: starting playlist import")
		_, _ = s.db.ExecContext(ctx, `UPDATE scan_status SET phase = 'playlists' WHERE id = ?`, scanID)
		s.importPlaylists(ctx, playlists)
		log.Printf("scan: playlist import complete")
	}

	now := time.Now()
	_, _ = s.db.ExecContext(ctx, `UPDATE scan_status SET status='completed', phase='completed', progress=?, completed_at=? WHERE id=?`, len(files), now, scanID)
	log.Printf("scan: completed successfully")
}

func (s *ScannerService) ingestFile(ctx context.Context, path string, seenSongs map[int64]struct{}, seenAlbums map[int64]struct{}, seenArtists map[int64]struct{}) (*songEnrichInfo, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open file: %w", err)
	}
	defer f.Close()
	meta, err := tag.ReadFrom(f)
	if err != nil {
		return nil, fmt.Errorf("read tags: %w", err)
	}
	artistName := meta.Artist()
	albumTitle := meta.Album()
	title := meta.Title()

	// Check for invalid/placeholder metadata and try fallbacks
	if isInvalidMetadata(artistName) || isInvalidMetadata(albumTitle) || isInvalidMetadata(title) {
		// Try stream-level tags (opus/ogg files)
		streamMeta := s.probeStreamTags(path)

		if isInvalidMetadata(artistName) && !isInvalidMetadata(streamMeta.Artist) {
			artistName = streamMeta.Artist
		}
		if isInvalidMetadata(albumTitle) && !isInvalidMetadata(streamMeta.Album) {
			albumTitle = streamMeta.Album
		}
		if isInvalidMetadata(title) && !isInvalidMetadata(streamMeta.Title) {
			title = streamMeta.Title
		}

		// Use filename as album fallback
		if isInvalidMetadata(albumTitle) {
			albumTitle = "Unknown Album"
		}

		// Use filename as title fallback
		if isInvalidMetadata(title) {
			base := filepath.Base(path)
			title = strings.TrimSuffix(base, filepath.Ext(base))
		}

		// If artist still unknown, use "Unknown Artist"
		if isInvalidMetadata(artistName) {
			artistName = "Unknown Artist"
		}
	}

	// Final validation - need at least title
	if title == "" {
		return nil, errors.New("missing metadata")
	}

	// Extract ISRC for enrichment
	isrc := extractISRC(meta)

	// Use album artist for grouping if available, otherwise use artist
	albumArtist := meta.AlbumArtist()
	if albumArtist == "" {
		albumArtist = artistName
	}

	var artistID int64
	err = s.db.QueryRowContext(ctx, `SELECT id FROM artists WHERE name = ?`, albumArtist).Scan(&artistID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			res, err := s.db.ExecContext(ctx, `INSERT INTO artists(name) VALUES (?)`, albumArtist)
			if err != nil {
				return nil, err
			}
			artistID, _ = res.LastInsertId()
		} else {
			return nil, err
		}
	}
	seenArtists[artistID] = struct{}{}

	// Album identity lookup. Order matters:
	//   1. If this file is already known, reuse its album. This is what makes
	//      re-scans idempotent across reconciliation: an album whose artist_id
	//      was reconciled to NULL (compilation) would otherwise miss the
	//      (artist_id, title) lookup and a duplicate album row would be
	//      created, orphaning play_history/favorites references.
	//   2. Otherwise look up by (artist_id, title) for albums whose artist
	//      hasn't changed.
	//   3. Otherwise look up by (title, artist_id IS NULL) — the album was
	//      previously reconciled to a compilation and we're adding a new
	//      track to it.
	//   4. Otherwise create a new album row.
	var albumID int64
	err = s.db.QueryRowContext(ctx, `SELECT album_id FROM songs WHERE file_path = ?`, path).Scan(&albumID)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}
	if albumID == 0 {
		err = s.db.QueryRowContext(ctx, `SELECT id FROM albums WHERE artist_id = ? AND title = ?`, artistID, albumTitle).Scan(&albumID)
	}
	if albumID == 0 && errors.Is(err, sql.ErrNoRows) {
		err = s.db.QueryRowContext(ctx, `SELECT id FROM albums WHERE artist_id IS NULL AND title = ?`, albumTitle).Scan(&albumID)
	}
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			year := meta.Year()
			res, err := s.db.ExecContext(ctx, `INSERT INTO albums(artist_id, title, year) VALUES (?, ?, ?)`, artistID, albumTitle, year)
			if err != nil {
				return nil, err
			}
			albumID, _ = res.LastInsertId()
		} else {
			return nil, err
		}
	}
	seenAlbums[albumID] = struct{}{}

	trackNo, _ := meta.Track()
	audioMeta := s.probe(path)

	var existingLyrics, existingSynced, existingMBID string
	_ = s.db.QueryRowContext(ctx, `SELECT lyrics, lyrics_synced, COALESCE(mbid, '') FROM songs WHERE file_path = ?`, path).Scan(&existingLyrics, &existingSynced, &existingMBID)

	rawLyrics := meta.Lyrics()
	lyrics := existingLyrics
	lyricsSynced := existingSynced

	// Detect LRC format and store in correct column
	if rawLyrics != "" {
		if isLRCFormat(rawLyrics) {
			lyricsSynced = rawLyrics
		} else {
			lyrics = rawLyrics
		}
	}
	mbid := existingMBID

	// UPSERT, NOT INSERT OR REPLACE. SQLite's REPLACE deletes the existing
	// row and inserts a new one when there's a PK/UNIQUE conflict, which
	// fires ON DELETE CASCADE on play_history.song_id and song_artists.song_id
	// — wiping the user's listening history on every re-scan of an existing
	// file. ON CONFLICT DO UPDATE updates the row in place; FK references
	// stay intact.
	_, err = s.db.ExecContext(ctx, `
		INSERT INTO songs(album_id, title, track_number, duration_ms, sample_rate, bit_depth, channels, file_path, lyrics, lyrics_synced, mbid)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, NULLIF(?, ''))
		ON CONFLICT(file_path) DO UPDATE SET
			album_id = excluded.album_id,
			title = excluded.title,
			track_number = excluded.track_number,
			duration_ms = excluded.duration_ms,
			sample_rate = excluded.sample_rate,
			bit_depth = excluded.bit_depth,
			channels = excluded.channels,
			lyrics = excluded.lyrics,
			lyrics_synced = excluded.lyrics_synced,
			mbid = COALESCE(excluded.mbid, songs.mbid)
	`, albumID, title, trackNo, audioMeta.DurationMs, audioMeta.SampleRate, audioMeta.BitDepth, audioMeta.Channels, path, lyrics, lyricsSynced, mbid)
	if err != nil {
		return nil, fmt.Errorf("insert song: %w", err)
	}

	var songID int64
	if err := s.db.QueryRowContext(ctx, `SELECT id FROM songs WHERE file_path = ?`, path).Scan(&songID); err == nil {
		seenSongs[songID] = struct{}{}
		// Delete old FTS entry and insert new one (FTS5 contentless tables don't support ON CONFLICT)
		_, _ = s.db.ExecContext(ctx, `DELETE FROM songs_fts WHERE rowid = ?`, songID)
		_, _ = s.db.ExecContext(ctx, `INSERT INTO songs_fts (rowid, song_id, title, artist_name, album_title)
			VALUES (?, ?, ?, ?, ?)`, songID, songID, title, artistName, albumTitle)
	}

	if s.scanEmbedded {
		coverPath, err := s.extractCover(ctx, path, albumID)
		if err == nil && coverPath != "" {
			_, _ = s.db.ExecContext(ctx, `UPDATE albums SET cover_path = ? WHERE id = ?`, coverPath, albumID)
		}
	}

	return &songEnrichInfo{
		songID:     songID,
		isrc:       isrc,
		artistName: artistName,
		filePath:   path,
	}, nil
}

// reconcileAlbumArtists derives albums.artist_id from song_artists.
//
// Two-tier rule based on confidence:
//
//   - Phantom-pointing albums (current artist_id is a row with no
//     song_artists references and no external_id — i.e. created from a raw
//     album_artist tag during ingest, never seen by enrichment): treat as
//     untrusted, low evidence threshold.
//     1 distinct primary AND >= 2 songs  -> reassign to that primary
//     otherwise                          -> NULL (compilation)
//
//   - Real-artist-pointing albums (current artist_id has external_id or is
//     referenced by song_artists somewhere): trusted by default, but recompute
//     when evidence STRONGLY contradicts the existing tag.
//     2+ distinct primaries AND >= 3 songs                -> NULL (compilation)
//     1 distinct primary AND >= 3 songs AND differs       -> reassign
//     otherwise                                            -> leave alone
//
// The 3-song threshold for real artists guards against partial-library
// false positives (e.g. having 1-2 Pritam-composed tracks from a Mohit
// Chauhan album shouldn't reattribute the album to Pritam).
//
// No string matching, no separator parsing, no language assumptions —
// purely structural rules over song_artists. Idempotent.
func (s *ScannerService) reconcileAlbumArtists(ctx context.Context) error {
	// Tier 1: phantom-pointing albums.
	res1, err := s.db.ExecContext(ctx, `
		WITH phantom_ids AS (
			SELECT id FROM artists
			WHERE id NOT IN (SELECT artist_id FROM song_artists)
			  AND external_id IS NULL
		),
		album_score AS (
			SELECT s.album_id,
			       COUNT(DISTINCT sa.artist_id) AS n,
			       COUNT(DISTINCT s.id)         AS songs,
			       MIN(sa.artist_id)            AS sole
			FROM songs s
			JOIN song_artists sa ON sa.song_id = s.id AND sa.role = 'primary'
			GROUP BY s.album_id
		)
		UPDATE albums
		SET artist_id = (
			SELECT CASE WHEN n = 1 AND songs >= 2 THEN sole ELSE NULL END
			FROM album_score WHERE album_id = albums.id
		)
		WHERE id IN (SELECT album_id FROM album_score)
		  AND artist_id IN (SELECT id FROM phantom_ids)
	`)
	if err != nil {
		return err
	}

	// Tier 2: real-artist-pointing albums with strong contrary evidence.
	res2, err := s.db.ExecContext(ctx, `
		WITH phantom_ids AS (
			SELECT id FROM artists
			WHERE id NOT IN (SELECT artist_id FROM song_artists)
			  AND external_id IS NULL
		),
		album_score AS (
			SELECT s.album_id,
			       COUNT(DISTINCT sa.artist_id) AS n,
			       COUNT(DISTINCT s.id)         AS songs,
			       MIN(sa.artist_id)            AS sole
			FROM songs s
			JOIN song_artists sa ON sa.song_id = s.id AND sa.role = 'primary'
			GROUP BY s.album_id
		)
		UPDATE albums
		SET artist_id = (
			SELECT CASE
				WHEN n >= 2 AND songs >= 3 THEN NULL
				WHEN n = 1 AND songs >= 3 AND sole <> albums.artist_id THEN sole
				ELSE albums.artist_id
			END
			FROM album_score WHERE album_id = albums.id
		)
		WHERE id IN (
			SELECT album_id FROM album_score
			WHERE (n >= 2 AND songs >= 3)
			   OR (n = 1 AND songs >= 3)
		)
		AND artist_id IS NOT NULL
		AND artist_id NOT IN (SELECT id FROM phantom_ids)
	`)
	if err != nil {
		return err
	}

	n1, _ := res1.RowsAffected()
	n2, _ := res2.RowsAffected()
	if n1+n2 > 0 {
		log.Printf("reconciliation: updated %d phantom-pointing albums, %d real-artist albums with strong contrary evidence", n1, n2)
	}
	return nil
}

func (s *ScannerService) cleanup(ctx context.Context, songs map[int64]struct{}, albums map[int64]struct{}, artists map[int64]struct{}) error {
	// Collect IDs to delete first, then delete in separate operations
	// This avoids holding open cursors while writing

	// Remove songs not seen
	var songsToDelete []int64
	rows, err := s.db.QueryContext(ctx, `SELECT id FROM songs`)
	if err != nil {
		return err
	}
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err == nil {
			if _, ok := songs[id]; !ok {
				songsToDelete = append(songsToDelete, id)
			}
		}
	}
	rows.Close()

	for _, id := range songsToDelete {
		_, _ = s.db.ExecContext(ctx, `DELETE FROM songs WHERE id = ?`, id)
		_, _ = s.db.ExecContext(ctx, `DELETE FROM songs_fts WHERE rowid = ?`, id)
	}

	// Remove albums not seen
	var albumsToDelete []int64
	albRows, err := s.db.QueryContext(ctx, `SELECT id FROM albums`)
	if err != nil {
		return err
	}
	for albRows.Next() {
		var id int64
		if err := albRows.Scan(&id); err == nil {
			if _, ok := albums[id]; !ok {
				albumsToDelete = append(albumsToDelete, id)
			}
		}
	}
	albRows.Close()

	for _, id := range albumsToDelete {
		_, _ = s.db.ExecContext(ctx, `DELETE FROM albums WHERE id = ?`, id)
	}

	// Remove artists not seen AND not referenced in song_artists.
	// Artists created by enrichment are linked via song_artists, so we must preserve them.
	// albums.artist_id is nullable for compilations — filter NULL to avoid NOT IN/NULL pitfall.
	var artistsToDelete []int64
	artRows, err := s.db.QueryContext(ctx, `
		SELECT id FROM artists
		WHERE id NOT IN (SELECT DISTINCT artist_id FROM song_artists)
		  AND id NOT IN (SELECT DISTINCT artist_id FROM albums WHERE artist_id IS NOT NULL)
	`)
	if err != nil {
		return err
	}
	for artRows.Next() {
		var id int64
		if err := artRows.Scan(&id); err == nil {
			artistsToDelete = append(artistsToDelete, id)
		}
	}
	artRows.Close()

	for _, id := range artistsToDelete {
		_, _ = s.db.ExecContext(ctx, `DELETE FROM artists WHERE id = ?`, id)
	}

	return nil
}

func (s *ScannerService) Status(ctx context.Context) (ScanStatus, error) {
	var st ScanStatus
	var currentFile sql.NullString
	err := s.db.QueryRowContext(ctx, `
		SELECT status, phase, progress, started_at, completed_at, total, current_file FROM scan_status ORDER BY id DESC LIMIT 1
	`).Scan(&st.Status, &st.Phase, &st.Progress, &st.StartedAt, &st.CompletedAt, &st.Total, &currentFile)
	if errors.Is(err, sql.ErrNoRows) {
		return ScanStatus{Status: "idle", Phase: "idle"}, nil
	}
	if err != nil {
		return st, err
	}
	st.CurrentFile = currentFile.String
	return st, nil
}

func (s *ScannerService) Watch(ctx context.Context) error {
	if !s.watchEnabled {
		return nil
	}
	w, err := fsnotify.NewWatcher()
	if err != nil {
		return err
	}
	defer w.Close()
	filepath.WalkDir(s.mediaRoot, func(path string, d fs.DirEntry, err error) error {
		if err == nil && d.IsDir() {
			// Skip hidden directories
			if strings.HasPrefix(d.Name(), ".") && path != s.mediaRoot {
				return fs.SkipDir
			}
			_ = w.Add(path)
		}
		return nil
	})
	debounce := time.NewTimer(time.Second * 5)
	debounce.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case ev := <-w.Events:
			// Ignore events from hidden files/directories and database files
			if strings.Contains(ev.Name, "/.") || strings.HasSuffix(ev.Name, ".db") {
				continue
			}
			if ev.Op&(fsnotify.Create|fsnotify.Write|fsnotify.Remove|fsnotify.Rename) != 0 {
				debounce.Reset(time.Second * 5)
			}
		case <-debounce.C:
			// Only trigger if not already scanning
			if !s.IsScanning() {
				go s.StartScan(context.Background())
			}
		case err := <-w.Errors:
			return err
		}
	}
}

type audioMetadata struct {
	DurationMs int
	SampleRate int
	BitDepth   int
	Channels   int
}

func (s *ScannerService) probe(path string) audioMetadata {
	cmd := exec.Command(s.ffprobePath, "-v", "quiet", "-print_format", "json", "-show_format", "-show_streams", path)
	var out bytes.Buffer
	cmd.Stdout = &out
	_ = cmd.Run()
	var data struct {
		Format struct {
			Duration string `json:"duration"`
		} `json:"format"`
		Streams []struct {
			CodecType        string `json:"codec_type"`
			SampleRate       string `json:"sample_rate"`
			Channels         int    `json:"channels"`
			BitsPerSample    int    `json:"bits_per_sample"`
			BitsPerRawSample string `json:"bits_per_raw_sample"`
		} `json:"streams"`
	}
	meta := audioMetadata{}
	if err := json.Unmarshal(out.Bytes(), &data); err == nil {
		if dur, err := strconv.ParseFloat(data.Format.Duration, 64); err == nil {
			meta.DurationMs = int(dur * 1000)
		}
		for _, stream := range data.Streams {
			if stream.CodecType == "audio" {
				meta.SampleRate = parseStringToInt(stream.SampleRate)
				meta.Channels = stream.Channels
				// bit_depth can come from bits_per_sample or bits_per_raw_sample
				// For lossy formats (MP3, AAC, etc.) these are often 0 - default to 16-bit
				if stream.BitsPerSample > 0 {
					meta.BitDepth = stream.BitsPerSample
				} else if stream.BitsPerRawSample != "" {
					meta.BitDepth = parseStringToInt(stream.BitsPerRawSample)
				}
				if meta.BitDepth == 0 {
					meta.BitDepth = 16 // Default to 16-bit for lossy formats
				}
				break
			}
		}
	}
	return meta
}

func parseStringToInt(v string) int {
	i, _ := strconv.Atoi(v)
	return i
}

// streamTags holds metadata extracted from stream-level tags (for opus/ogg files)
type streamTags struct {
	Artist string
	Album  string
	Title  string
}

// probeStreamTags extracts tags from audio stream (useful for opus files where tags are stream-level)
func (s *ScannerService) probeStreamTags(path string) streamTags {
	cmd := exec.Command(s.ffprobePath, "-v", "quiet", "-print_format", "json", "-show_streams", path)
	var out bytes.Buffer
	cmd.Stdout = &out
	_ = cmd.Run()

	var data struct {
		Streams []struct {
			CodecType string            `json:"codec_type"`
			Tags      map[string]string `json:"tags"`
		} `json:"streams"`
	}

	var tags streamTags
	if err := json.Unmarshal(out.Bytes(), &data); err == nil {
		for _, stream := range data.Streams {
			if stream.CodecType == "audio" && stream.Tags != nil {
				tags.Artist = stream.Tags["artist"]
				if tags.Artist == "" {
					tags.Artist = stream.Tags["ARTIST"]
				}
				tags.Album = stream.Tags["album"]
				if tags.Album == "" {
					tags.Album = stream.Tags["ALBUM"]
				}
				tags.Title = stream.Tags["title"]
				if tags.Title == "" {
					tags.Title = stream.Tags["TITLE"]
				}
				break
			}
		}
	}
	return tags
}

// isInvalidMetadata checks if a metadata value is missing or placeholder
func isInvalidMetadata(s string) bool {
	if s == "" {
		return true
	}
	lower := strings.ToLower(strings.TrimSpace(s))
	return lower == "na" || lower == "n/a" || lower == "unknown" || lower == "various artists"
}

func (s *ScannerService) extractCover(ctx context.Context, src string, albumID int64) (string, error) {
	if err := os.MkdirAll(s.coverCachePath, 0o755); err != nil {
		return "", err
	}
	outPath := filepath.Join(s.coverCachePath, fmt.Sprintf("%d.jpg", albumID))
	// Extract and resize to 500x500, compress as JPEG with quality 85
	cmd := exec.CommandContext(ctx, s.ffmpegPath,
		"-y", "-i", src,
		"-an",                                                                                       // No audio
		"-vf", "scale=500:500:force_original_aspect_ratio=decrease,pad=500:500:(ow-iw)/2:(oh-ih)/2", // Resize and pad to 500x500
		"-frames:v", "1", // Just one frame
		"-q:v", "2", // JPEG quality (2 is high quality, smaller file)
		outPath)
	if err := cmd.Run(); err != nil {
		return "", err
	}
	if _, err := os.Stat(outPath); err != nil {
		return "", err
	}
	return outPath, nil
}

func isAudioFile(path string) bool {
	ext := strings.ToLower(filepath.Ext(path))
	switch ext {
	case ".mp3", ".flac", ".m4a", ".aac", ".ogg", ".wav", ".opus":
		return true
	default:
		return false
	}
}

func isPlaylistFile(path string) bool {
	ext := strings.ToLower(filepath.Ext(path))
	return ext == ".m3u" || ext == ".m3u8"
}

func (s *ScannerService) importPlaylists(ctx context.Context, m3uFiles []string) {
	seenPaths := make(map[string]struct{})
	for _, path := range m3uFiles {
		seenPaths[path] = struct{}{}
		if err := s.importM3U(ctx, path); err != nil {
			log.Printf("import playlist %s: %v", path, err)
		}
	}
	s.cleanupPlaylists(ctx, seenPaths)
}

func (s *ScannerService) importM3U(ctx context.Context, path string) error {
	f, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("open m3u: %w", err)
	}
	defer f.Close()

	var trackPaths []string
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		trackPath := line
		if !filepath.IsAbs(trackPath) {
			trackPath = filepath.Join(filepath.Dir(path), trackPath)
		}
		trackPath = filepath.Clean(trackPath)
		trackPaths = append(trackPaths, trackPath)
	}
	if err := scanner.Err(); err != nil {
		return fmt.Errorf("scan m3u: %w", err)
	}

	if len(trackPaths) == 0 {
		return nil
	}

	name := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))

	var adminID int64
	err = s.db.QueryRowContext(ctx, `SELECT id FROM users WHERE role = 'admin' ORDER BY id LIMIT 1`).Scan(&adminID)
	if err != nil {
		return fmt.Errorf("find admin user: %w", err)
	}

	var playlistID int64
	err = s.db.QueryRowContext(ctx, `SELECT id FROM playlists WHERE source_path = ?`, path).Scan(&playlistID)
	if errors.Is(err, sql.ErrNoRows) {
		res, err := s.db.ExecContext(ctx, `INSERT INTO playlists(user_id, name, description, public, source_path) VALUES(?, ?, '', 1, ?)`,
			adminID, name, path)
		if err != nil {
			return fmt.Errorf("create playlist: %w", err)
		}
		playlistID, _ = res.LastInsertId()
	} else if err != nil {
		return fmt.Errorf("query playlist: %w", err)
	} else {
		_, _ = s.db.ExecContext(ctx, `UPDATE playlists SET name = ? WHERE id = ?`, name, playlistID)
		_, _ = s.db.ExecContext(ctx, `DELETE FROM playlist_songs WHERE playlist_id = ?`, playlistID)
	}

	for i, trackPath := range trackPaths {
		var songID int64
		err := s.db.QueryRowContext(ctx, `SELECT id FROM songs WHERE file_path = ?`, trackPath).Scan(&songID)
		if err != nil {
			continue
		}
		_, _ = s.db.ExecContext(ctx, `INSERT OR IGNORE INTO playlist_songs(playlist_id, song_id, position) VALUES(?, ?, ?)`,
			playlistID, songID, i+1)
	}

	return nil
}

func (s *ScannerService) cleanupPlaylists(ctx context.Context, seenPaths map[string]struct{}) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, source_path FROM playlists WHERE source_path IS NOT NULL`)
	if err != nil {
		return
	}
	defer rows.Close()

	for rows.Next() {
		var id int64
		var sourcePath string
		if err := rows.Scan(&id, &sourcePath); err != nil {
			continue
		}
		if _, ok := seenPaths[sourcePath]; !ok {
			_, _ = s.db.ExecContext(ctx, `DELETE FROM playlists WHERE id = ?`, id)
		}
	}
}

// songEnrichInfo holds info needed for enrichment
type songEnrichInfo struct {
	songID     int64
	isrc       string
	artistName string
	filePath   string
}

// extractISRC extracts ISRC from tag metadata
func extractISRC(meta tag.Metadata) string {
	raw := meta.Raw()

	// Try common ISRC tag names across formats
	for _, key := range []string{"ISRC", "isrc", "TSRC", "tsrc", "©isr"} {
		if v, ok := raw[key]; ok {
			if s, ok := v.(string); ok && s != "" {
				// Strip null bytes and other non-printable characters
				clean := strings.Map(func(r rune) rune {
					if r < 32 || r == 127 {
						return -1 // drop
					}
					return r
				}, s)
				clean = strings.TrimSpace(clean)
				if clean != "" {
					return clean
				}
			}
		}
	}
	return ""
}

// featurePatterns are patterns that indicate a featured artist
var featurePatterns = []string{
	" feat. ", " feat ", " ft. ", " featuring ",
	" Feat. ", " Feat ", " Ft. ", " Featuring ",
	" (feat. ", " (ft. ", " [feat. ", " [ft. ",
}

// parseArtistsConservative parses artists using safe patterns only
func parseArtistsConservative(artistStr string) []string {
	artistStr = strings.TrimSpace(artistStr)
	if artistStr == "" {
		return nil
	}

	// Semicolon is the MusicBrainz standard - always safe
	if strings.Contains(artistStr, ";") {
		parts := strings.Split(artistStr, ";")
		result := make([]string, 0, len(parts))
		for _, p := range parts {
			p = strings.TrimSpace(p)
			if p != "" {
				result = append(result, p)
			}
		}
		if len(result) > 0 {
			return result
		}
	}

	// Try feature patterns
	for _, pattern := range featurePatterns {
		if idx := strings.Index(artistStr, pattern); idx > 0 {
			main := strings.TrimSpace(artistStr[:idx])
			feat := strings.TrimSpace(artistStr[idx+len(pattern):])
			// Clean up trailing parenthesis/bracket
			feat = strings.TrimSuffix(feat, ")")
			feat = strings.TrimSuffix(feat, "]")
			if main != "" && feat != "" {
				return []string{main, feat}
			}
		}
	}

	// No safe split found
	return []string{artistStr}
}

// enrichSongs enriches songs with metadata from the enrichment API
func (s *ScannerService) enrichSongs(ctx context.Context, scanID int64, songs []songEnrichInfo) {
	if s.metadataService == nil || len(songs) == 0 {
		return
	}

	// Collect ISRCs, skipping songs that already have artist relationships
	isrcToSongs := make(map[string][]songEnrichInfo)
	for _, song := range songs {
		if song.isrc == "" {
			continue
		}
		// Skip songs already enriched
		var count int
		if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM song_artists WHERE song_id = ?`, song.songID).Scan(&count); err == nil && count > 0 {
			continue
		}
		isrcToSongs[song.isrc] = append(isrcToSongs[song.isrc], song)
	}

	if len(isrcToSongs) == 0 {
		log.Printf("enrichment: no new songs need enrichment, using fallback parsing")
		s.fallbackArtistParsing(ctx, scanID, songs, nil)
		return
	}

	isrcs := make([]string, 0, len(isrcToSongs))
	for isrc := range isrcToSongs {
		isrcs = append(isrcs, isrc)
	}

	log.Printf("enrichment: looking up %d ISRCs", len(isrcs))

	// Log first few ISRCs for debugging
	if len(isrcs) > 0 {
		sample := isrcs
		if len(sample) > 5 {
			sample = sample[:5]
		}
		log.Printf("enrichment: sample ISRCs: %v", sample)
	}

	// Update total for enriching phase
	_, _ = s.db.ExecContext(ctx, `UPDATE scan_status SET progress = 0, total = ? WHERE id = ?`, len(isrcs), scanID)

	// Batch lookup ISRCs
	resp, err := s.metadataService.BatchLookupISRCs(ctx, isrcs)
	if err != nil {
		log.Printf("metadata enrichment failed: %v", err)
		return
	}

	log.Printf("enrichment: got %d ISRC results", len(resp.ISRCs))

	// Collect artist external IDs that need image fetching
	artistsToFetch := make(map[string]MetadataArtist)

	// Process results
	processed := 0
	for isrc, tracks := range resp.ISRCs {
		if len(tracks) == 0 {
			continue
		}

		// Use most popular track
		track := tracks[0]
		songsWithISRC := isrcToSongs[isrc]

		for _, songInfo := range songsWithISRC {
			// Create song_artists relationships
			for pos, artist := range track.Artists {
				artistID, err := s.getOrCreateArtistByExternal(ctx, artist)
				if err != nil {
					continue
				}

				role := "primary"
				if pos > 0 {
					role = "featured"
				}

				_, _ = s.db.ExecContext(ctx, `
					INSERT OR REPLACE INTO song_artists(song_id, artist_id, role, position)
					VALUES (?, ?, ?, ?)
				`, songInfo.songID, artistID, role, pos)

				// Queue artist for image fetch if they have images
				if len(artist.Images) > 0 {
					artistsToFetch[artist.ID] = artist
				}
			}
		}
		processed++
		// Update progress
		_, _ = s.db.ExecContext(ctx, `UPDATE scan_status SET progress = ? WHERE id = ?`, processed, scanID)
	}

	log.Printf("enrichment: fetching images for %d artists", len(artistsToFetch))

	// Fetch artist images
	s.fetchArtistImages(ctx, artistsToFetch)

	// For songs without enrichment, fall back to conservative parsing
	s.fallbackArtistParsing(ctx, scanID, songs, resp.ISRCs)
}

// getOrCreateArtistByExternal finds or creates an artist by external ID
func (s *ScannerService) getOrCreateArtistByExternal(ctx context.Context, meta MetadataArtist) (int64, error) {
	var artistID int64

	// Try to find by external_id first
	err := s.db.QueryRowContext(ctx, `SELECT id FROM artists WHERE external_id = ?`, meta.ID).Scan(&artistID)
	if err == nil {
		return artistID, nil
	}

	if !errors.Is(err, sql.ErrNoRows) {
		return 0, err
	}

	// Try to find by exact name match (might already exist without external_id)
	err = s.db.QueryRowContext(ctx, `SELECT id FROM artists WHERE name = ? AND external_id IS NULL`, meta.Name).Scan(&artistID)
	if err == nil {
		// Update with external_id
		_, _ = s.db.ExecContext(ctx, `UPDATE artists SET external_id = ? WHERE id = ?`, meta.ID, artistID)
		return artistID, nil
	}

	// Create new artist
	res, err := s.db.ExecContext(ctx, `INSERT INTO artists(name, external_id) VALUES (?, ?)`, meta.Name, meta.ID)
	if err != nil {
		return 0, err
	}

	return res.LastInsertId()
}

// fetchArtistImages downloads and caches artist images concurrently
func (s *ScannerService) fetchArtistImages(ctx context.Context, artists map[string]MetadataArtist) {
	if len(artists) == 0 {
		return
	}

	if err := os.MkdirAll(s.artistImgCache, 0o755); err != nil {
		return
	}

	// Use worker pool for concurrent downloads
	workers := s.workers
	if workers > 10 {
		workers = 10 // Cap at 10 for external HTTP requests
	}
	type job struct {
		extID  string
		artist MetadataArtist
	}

	jobs := make(chan job, len(artists))
	var wg sync.WaitGroup

	client := &http.Client{Timeout: 10 * time.Second}

	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range jobs {
				if len(j.artist.Images) == 0 {
					continue
				}

				// Get artist ID from database
				var artistID int64
				err := s.db.QueryRowContext(ctx, `SELECT id FROM artists WHERE external_id = ?`, j.extID).Scan(&artistID)
				if err != nil {
					continue
				}

				// Check if already has image
				var existingImg sql.NullString
				_ = s.db.QueryRowContext(ctx, `SELECT image_path FROM artists WHERE id = ?`, artistID).Scan(&existingImg)
				if existingImg.Valid && existingImg.String != "" {
					if _, err := os.Stat(existingImg.String); err == nil {
						continue
					}
				}

				// Find best image (largest available)
				var bestImg MetadataImage
				for _, img := range j.artist.Images {
					if img.Width > bestImg.Width {
						bestImg = img
					}
				}
				if bestImg.URL == "" {
					continue
				}

				// Download image
				imgPath := filepath.Join(s.artistImgCache, fmt.Sprintf("%d.jpg", artistID))
				if err := s.downloadImage(ctx, client, bestImg.URL, imgPath); err != nil {
					continue
				}

				_, _ = s.db.ExecContext(ctx, `UPDATE artists SET image_path = ? WHERE id = ?`, imgPath, artistID)
			}
		}()
	}

	for extID, artist := range artists {
		jobs <- job{extID: extID, artist: artist}
	}
	close(jobs)

	wg.Wait()
	log.Printf("enrichment: finished fetching artist images")
}

func (s *ScannerService) downloadImage(ctx context.Context, client *http.Client, url, destPath string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}

	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("status %d", resp.StatusCode)
	}

	f, err := os.Create(destPath)
	if err != nil {
		return err
	}
	defer f.Close()

	_, err = io.Copy(f, resp.Body)
	return err
}

// fallbackArtistParsing creates song_artists for songs that weren't enriched
func (s *ScannerService) fallbackArtistParsing(ctx context.Context, scanID int64, allSongs []songEnrichInfo, enrichedISRCs map[string][]MetadataTrack) {
	// Count songs that need processing (not already enriched)
	var songsToProcess []songEnrichInfo
	for _, song := range allSongs {
		if enrichedISRCs != nil {
			if _, ok := enrichedISRCs[song.isrc]; ok {
				continue
			}
		}
		songsToProcess = append(songsToProcess, song)
	}

	if len(songsToProcess) == 0 {
		return
	}

	log.Printf("fallback: processing %d songs", len(songsToProcess))

	// Update phase and total for processing
	_, _ = s.db.ExecContext(ctx, `UPDATE scan_status SET phase = 'processing', progress = 0, total = ? WHERE id = ?`, len(songsToProcess), scanID)

	processed := 0
	for _, song := range songsToProcess {
		// Verify songID matches expected file
		var dbFilePath string
		var dbTitle string
		err := s.db.QueryRowContext(ctx, `SELECT file_path, title FROM songs WHERE id = ?`, song.songID).Scan(&dbFilePath, &dbTitle)
		if err != nil {
			log.Printf("fallback: song %d NOT FOUND in DB! expected file=%s", song.songID, song.filePath)
			processed++
			_, _ = s.db.ExecContext(ctx, `UPDATE scan_status SET progress = ? WHERE id = ?`, processed, scanID)
			continue
		}
		if dbFilePath != song.filePath {
			log.Printf("fallback: ID MISMATCH! songID=%d expected=%s actual=%s (title=%s)", song.songID, song.filePath, dbFilePath, dbTitle)
			processed++
			_, _ = s.db.ExecContext(ctx, `UPDATE scan_status SET progress = ? WHERE id = ?`, processed, scanID)
			continue
		}

		// Check if song already has artists in song_artists table
		var count int
		err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM song_artists WHERE song_id = ?`, song.songID).Scan(&count)
		if count > 0 {
			processed++
			_, _ = s.db.ExecContext(ctx, `UPDATE scan_status SET progress = ? WHERE id = ?`, processed, scanID)
			continue
		}

		// Parse artists conservatively
		artists := parseArtistsConservative(song.artistName)

		for pos, artistName := range artists {
			var artistID int64
			err := s.db.QueryRowContext(ctx, `SELECT id FROM artists WHERE name = ?`, artistName).Scan(&artistID)
			if err != nil {
				if errors.Is(err, sql.ErrNoRows) {
					res, err := s.db.ExecContext(ctx, `INSERT INTO artists(name) VALUES (?)`, artistName)
					if err != nil {
						continue
					}
					artistID, _ = res.LastInsertId()
				} else {
					continue
				}
			}

			role := "primary"
			if pos > 0 {
				role = "featured"
			}

			_, _ = s.db.ExecContext(ctx, `
				INSERT OR IGNORE INTO song_artists(song_id, artist_id, role, position)
				VALUES (?, ?, ?, ?)
			`, song.songID, artistID, role, pos)
		}

		processed++
		_, _ = s.db.ExecContext(ctx, `UPDATE scan_status SET progress = ? WHERE id = ?`, processed, scanID)
	}
}
