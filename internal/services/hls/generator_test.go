package hls

import (
	"context"
	"os/exec"
	"path/filepath"
	"testing"
)

// Eviction drops files one at a time, so a track can keep its init segment
// while losing later segments. Those must be regenerated, not reported missing.
func TestSegmentRegeneratedAfterPartialEviction(t *testing.T) {
	ffmpeg, err := exec.LookPath("ffmpeg")
	if err != nil {
		t.Skip("ffmpeg not installed")
	}

	dir := t.TempDir()
	source := filepath.Join(dir, "tone.flac")
	if out, err := exec.Command(ffmpeg, "-f", "lavfi", "-i", "sine=duration=20", source).CombinedOutput(); err != nil {
		t.Fatalf("create source: %v\n%s", err, out)
	}

	cache, err := NewCache(CacheConfig{Dir: filepath.Join(dir, "cache"), MaxSizeMB: 100})
	if err != nil {
		t.Fatal(err)
	}
	gen := NewGenerator(GeneratorConfig{FFmpegPath: ffmpeg, SegmentDuration: 4, Cache: cache})
	req := SegmentRequest{TrackID: 1, SourcePath: source, Format: "flac", DurationMs: 20000, SegmentNum: 3}
	ctx := context.Background()

	if _, err := gen.GenerateInitSegment(ctx, req); err != nil {
		t.Fatalf("initial generation: %v", err)
	}

	cache.Delete(cache.SegmentKey(req.TrackID, req.Format, req.Bitrate, req.SegmentNum))

	if !cache.Has(cache.InitKey(req.TrackID, req.Format, req.Bitrate)) {
		t.Fatal("init segment should survive partial eviction")
	}
	data, err := gen.GenerateSegment(ctx, req)
	if err != nil {
		t.Fatalf("evicted segment not regenerated: %v", err)
	}
	if len(data) == 0 {
		t.Fatal("regenerated segment is empty")
	}
}
