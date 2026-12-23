package tests

import (
	"net/http"
	"net/http/httptest"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/labstack/echo/v4"

	"github.com/Aunali321/korus/internal/api/handlers"
	"github.com/Aunali321/korus/internal/services/hls"
)

// A track ending exactly on a segment boundary gets a tiny trailing segment
// from ffmpeg that its duration alone does not predict.
func TestEverySegmentInManifestIsServed(t *testing.T) {
	ffmpeg, err := exec.LookPath("ffmpeg")
	if err != nil {
		t.Skip("ffmpeg not installed")
	}

	database := newTestDB(t)
	defer database.Close()
	_, songIDs := seedLibrary(t, database)
	songID := strconv.FormatInt(songIDs[0], 10)

	dir := t.TempDir()
	source := filepath.Join(dir, "tone.flac")
	if out, err := exec.Command(ffmpeg, "-f", "lavfi", "-i", "sine=duration=20", "-af", "apad=pad_len=1", source).CombinedOutput(); err != nil {
		t.Fatalf("create source: %v\n%s", err, out)
	}
	if _, err := database.ExecContext(t.Context(),
		`UPDATE songs SET file_path = ?, duration_ms = 20000 WHERE id = ?`, source, songID); err != nil {
		t.Fatal(err)
	}

	cfg := hls.DefaultConfig()
	cfg.CacheDir = filepath.Join(dir, "cache")
	cfg.FFmpegPath = ffmpeg
	service, err := hls.NewService(cfg)
	if err != nil {
		t.Fatal(err)
	}

	e := echo.New()
	h := handlers.NewHLSHandler(database, service)
	e.GET("/stream/:id/manifest.m3u8", h.Manifest)
	e.GET("/stream/:id/:segment", h.Segment)
	get := func(name string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/stream/"+songID+"/"+name, nil))
		return rec
	}

	manifest := get("manifest.m3u8?format=flac")
	if manifest.Code != http.StatusOK {
		t.Fatalf("manifest status %d: %s", manifest.Code, manifest.Body)
	}

	segments := 0
	for line := range strings.Lines(manifest.Body.String()) {
		if strings.HasPrefix(line, "#") {
			continue
		}
		segments++
		if rec := get(strings.TrimSpace(line)); rec.Code != http.StatusOK {
			t.Errorf("%s status %d: %s", strings.TrimSpace(line), rec.Code, rec.Body)
		}
	}
	if segments != 6 {
		t.Fatalf("expected 5 full segments and a trailing one, got %d", segments)
	}

	if rec := get(strconv.Itoa(segments) + ".m4s?format=flac"); rec.Code != http.StatusNotFound {
		t.Errorf("segment past the end: status %d, want 404", rec.Code)
	}
}
