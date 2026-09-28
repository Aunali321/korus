package services

import (
	"context"
	"fmt"

	"github.com/Aunali321/korus/internal/db"
	"github.com/Aunali321/korus/internal/models"
)

// SortKey names a column the library can be browsed by.
type SortKey string

const (
	SortAdded  SortKey = "added"
	SortTitle  SortKey = "title"
	SortName   SortKey = "name"
	SortArtist SortKey = "artist"
	SortAlbum  SortKey = "album"
	SortYear   SortKey = "year"
	SortRandom SortKey = "random"
)

// Browse is one page of a sorted, optionally filtered library listing.
type Browse struct {
	Sort   SortKey
	Desc   bool
	Filter string
	Limit  int
	Offset int
}

// Page is one slice of a longer listing, with the size of the whole.
type Page[T any] struct {
	Items []T `json:"items"`
	Total int `json:"total"`
}

// songArtistName is a song's first credited performer, falling back to the
// album artist. Compilations have no album artist, so sorting or filtering by
// that alone would lump every compilation track together.
const songArtistName = `COALESCE(
	(SELECT sa_a.name FROM song_artists sa JOIN artists sa_a ON sa_a.id = sa.artist_id
	 WHERE sa.song_id = s.id AND sa.role = 'primary' ORDER BY sa.position LIMIT 1),
	ar.name, '')`

var (
	songSorts = map[SortKey]string{
		SortAdded:  "s.id",
		SortTitle:  "s.title COLLATE NOCASE",
		SortArtist: songArtistName + " COLLATE NOCASE",
		SortAlbum:  "al.title COLLATE NOCASE",
		SortYear:   "al.year",
		SortRandom: "RANDOM()",
	}
	albumSorts = map[SortKey]string{
		SortAdded:  "al.created_at",
		SortTitle:  "al.title COLLATE NOCASE",
		SortArtist: "COALESCE(ar.name, '') COLLATE NOCASE",
		SortYear:   "al.year",
	}
	artistSorts = map[SortKey]string{
		SortAdded: "a.created_at",
		SortName:  "a.name COLLATE NOCASE",
	}
)

// BrowseSongs lists the library's songs. The filter matches title, album and
// artist, every term somewhere across them.
func (s *LibraryService) BrowseSongs(ctx context.Context, b Browse) (Page[models.Song], error) {
	page := Page[models.Song]{Items: []models.Song{}}
	where, args := browseWhere(b, `s.title || ' ' || COALESCE(al.title, '') || ' ' || `+songArtistName)
	order, err := browseOrder(songSorts, b, "s.id")
	if err != nil {
		return page, err
	}
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM songs s `+db.SongJoins+` WHERE `+where, args...).Scan(&page.Total); err != nil {
		return page, fmt.Errorf("count songs: %w", err)
	}
	page.Items, err = s.querySongs(ctx, `
		SELECT `+db.SongColumns+`
		FROM songs s
		`+db.SongJoins+`
		WHERE `+where+`
		ORDER BY `+order+`
		LIMIT ? OFFSET ?
	`, append(args, b.Limit, b.Offset)...)
	return page, err
}

// BrowseAlbums lists the library's albums. The filter matches title and album
// artist.
func (s *LibraryService) BrowseAlbums(ctx context.Context, b Browse) (Page[models.Album], error) {
	page := Page[models.Album]{Items: []models.Album{}}
	where, args := browseWhere(b, `al.title || ' ' || COALESCE(ar.name, '')`)
	order, err := browseOrder(albumSorts, b, "al.id")
	if err != nil {
		return page, err
	}
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM albums al `+db.AlbumJoins+` WHERE `+where, args...).Scan(&page.Total); err != nil {
		return page, fmt.Errorf("count albums: %w", err)
	}
	rows, err := s.db.QueryContext(ctx, `
		SELECT `+db.AlbumColumns+`
		FROM albums al
		`+db.AlbumJoins+`
		WHERE `+where+`
		ORDER BY `+order+`
		LIMIT ? OFFSET ?
	`, append(args, b.Limit, b.Offset)...)
	if err != nil {
		return page, err
	}
	defer rows.Close()
	page.Items, err = db.ScanAlbums(rows)
	return page, err
}

// BrowseArtists lists the library's artists. The filter matches the name.
func (s *LibraryService) BrowseArtists(ctx context.Context, b Browse) (Page[models.Artist], error) {
	page := Page[models.Artist]{Items: []models.Artist{}}
	where, args := browseWhere(b, "a.name")
	order, err := browseOrder(artistSorts, b, "a.id")
	if err != nil {
		return page, err
	}
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM artists a WHERE `+where, args...).Scan(&page.Total); err != nil {
		return page, fmt.Errorf("count artists: %w", err)
	}
	rows, err := s.db.QueryContext(ctx, `
		SELECT `+db.ArtistColumns+`
		FROM artists a
		WHERE `+where+`
		ORDER BY `+order+`
		LIMIT ? OFFSET ?
	`, append(args, b.Limit, b.Offset)...)
	if err != nil {
		return page, err
	}
	defer rows.Close()
	page.Items, err = db.ScanArtists(rows)
	return page, err
}

func browseWhere(b Browse, haystack string) (string, []any) {
	terms := searchTerms(b.Filter)
	if len(terms) == 0 {
		return "1 = 1", nil
	}
	return likeAll(terms, "("+haystack+")")
}

// browseOrder resolves the sort key against the columns a listing allows,
// breaking ties by id so pages never overlap or skip rows. Random order is the
// exception: each request draws a fresh shuffle, for playing rather than paging.
func browseOrder(sorts map[SortKey]string, b Browse, id string) (string, error) {
	if b.Sort == SortRandom && sorts[SortRandom] != "" {
		return sorts[SortRandom], nil
	}
	column, ok := sorts[b.Sort]
	if !ok {
		return "", fmt.Errorf("%w: cannot sort by %q", ErrInvalid, b.Sort)
	}
	dir := "ASC"
	if b.Desc {
		dir = "DESC"
	}
	return fmt.Sprintf("%s IS NULL, %s %s, %s %s", column, column, dir, id, dir), nil
}
