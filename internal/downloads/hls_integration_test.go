package downloads

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/henriqqw/animecaos/internal/domain"
	"github.com/henriqqw/animecaos/internal/media"
	"github.com/henriqqw/animecaos/internal/platform"
	"github.com/henriqqw/animecaos/internal/store"
)

// The queue hands FFmpeg the playlist through the media gateway, as in the app.
// The fixture has 40 fMP4 segments, like the AnimeFire CDN: enough to
// make the rewritten playlist longer than the 2 KB that net/http buffers before
// it switches to chunked transfer encoding.
func TestHLSDownloadThroughGatewayFinishes(t *testing.T) {
	if os.Getenv("ANIMECAOS_DOWNLOAD_TEST") != "1" {
		t.Skip("set ANIMECAOS_DOWNLOAD_TEST=1 to download a generated HLS episode with FFmpeg")
	}
	ffmpeg, err := platform.Binary("ffmpeg")
	if err != nil {
		t.Fatal(err)
	}
	fixture := t.TempDir()
	// Relative names inside cmd.Dir: with a Windows path, FFmpeg writes init.mp4
	// to the current directory instead of next to the playlist.
	generate := exec.Command(ffmpeg, "-hide_banner", "-loglevel", "error",
		"-f", "lavfi", "-i", "testsrc2=size=160x90:rate=10",
		"-f", "lavfi", "-i", "sine=frequency=440:sample_rate=44100",
		"-t", "40", "-c:v", "libx264", "-g", "10", "-c:a", "aac",
		"-f", "hls", "-hls_time", "1", "-hls_playlist_type", "vod", "-hls_segment_type", "fmp4",
		"-hls_segment_filename", "seg%03d.m4s", "episode.m3u8")
	generate.Dir = fixture
	platform.HideConsole(generate)
	if b, err := generate.CombinedOutput(); err != nil {
		t.Fatalf("fixture: %s %v", b, err)
	}
	upstream := httptest.NewServer(http.FileServer(http.Dir(fixture)))
	defer upstream.Close()
	gateway, err := media.NewGateway()
	if err != nil {
		t.Fatal(err)
	}
	defer gateway.Close()
	stream := domain.Stream{URL: upstream.URL + "/episode.m3u8", Kind: "hls", Audio: "legendado"}

	probe, release := gateway.Register(stream)
	response, err := http.Get(probe)
	if err != nil {
		t.Fatal(err)
	}
	playlist, _ := io.ReadAll(response.Body)
	response.Body.Close()
	release()
	if len(playlist) <= 2048 {
		t.Fatalf("the rewritten fixture playlist has %d bytes; it must pass 2 KB to cover chunked delivery", len(playlist))
	}

	t.Run("gateway", func(t *testing.T) { downloadFixture(t, gateway, stream) })

	// With the gateway blocked, FFmpeg reads the source itself, and nothing
	// gives a length to a playlist the source sends in chunks or a video
	// extension to its segments.
	files := http.FileServer(http.Dir(fixture))
	chunked := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasSuffix(r.URL.Path, ".m3u8") {
			r.URL.Path = strings.Replace(r.URL.Path, ".jpg", ".m4s", 1)
			files.ServeHTTP(w, r)
			return
		}
		b, _ := os.ReadFile(filepath.Join(fixture, "episode.m3u8"))
		w.(http.Flusher).Flush()
		_, _ = w.Write(bytes.ReplaceAll(b, []byte(".m4s"), []byte(".jpg")))
	}))
	defer chunked.Close()
	gateway.Close()
	stream.URL = chunked.URL + "/episode.m3u8"
	t.Run("blocked gateway", func(t *testing.T) { downloadFixture(t, gateway, stream) })
}

func downloadFixture(t *testing.T, gateway *media.Gateway, stream domain.Stream) {
	ffprobe, err := platform.Binary("ffprobe")
	if err != nil {
		t.Fatal(err)
	}
	db, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	finished := make(chan domain.Download, 1)
	resolve := func(_ context.Context, _ domain.Anime, _ domain.Episode) ([]domain.Stream, error) {
		return []domain.Stream{stream}, nil
	}
	q := New(db, gateway, resolve, t.TempDir(), 1, func(d domain.Download) {
		if d.Status == "done" || d.Status == "failed" || d.Status == "cancelled" {
			select {
			case finished <- d:
			default:
			}
		}
	})
	defer q.Close()
	if _, err := q.Enqueue(domain.Anime{Title: "Fixture"}, domain.Episode{ID: "1", Provider: "test", Season: 1, Number: 1}, false); err != nil {
		t.Fatal(err)
	}
	var item domain.Download
	select {
	case item = <-finished:
	case <-time.After(time.Minute):
		t.Fatal("download did not finish")
	}
	if item.Status != "done" {
		t.Fatalf("download %s: %s", item.Status, item.Error)
	}
	probeOutput := exec.Command(ffprobe, "-v", "error", "-show_entries", "format=duration", "-of", "default=noprint_wrappers=1:nokey=1", item.Path)
	platform.HideConsole(probeOutput)
	b, err := probeOutput.Output()
	if err != nil {
		t.Fatal(err)
	}
	if duration, _ := strconv.ParseFloat(strings.TrimSpace(string(b)), 64); duration < 39.5 {
		t.Fatalf("downloaded %s lasts %.2fs; the fixture lasts 40s", item.Path, duration)
	}
}
