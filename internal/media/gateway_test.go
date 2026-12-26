package media

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/henriqqw/animecaos/internal/domain"
)

func TestGatewayHLSDisguisedAsJPEG(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Referer") != "https://animefire.one/" {
			t.Error("referer lost")
		}
		switch r.URL.Path {
		case "/master.jpg":
			w.Header().Set("Content-Type", "image/jpeg")
			io.WriteString(w, "#EXTM3U\n#EXT-X-STREAM-INF:BANDWIDTH=100,RESOLUTION=1280x720\nvariants/video.jpg\n")
		case "/variants/video.jpg":
			io.WriteString(w, "#EXTM3U\n#EXT-X-MAP:URI=\"../init.jpg\"\n#EXT-X-KEY:METHOD=AES-128,URI=\"../key.jpg\"\n#EXTINF:2,\n../segment.jpg\n#EXT-X-ENDLIST\n")
		case "/segment.jpg":
			io.WriteString(w, "segment content")
		default:
			io.WriteString(w, "bytes")
		}
	}))
	defer upstream.Close()
	g, e := NewGateway()
	if e != nil {
		t.Fatal(e)
	}
	defer g.Close()
	u, release := g.Register(domain.Stream{URL: upstream.URL + "/master.jpg", Kind: "hls", Headers: map[string]string{"Referer": "https://animefire.one/"}})
	get := func(u string) string {
		r, e := http.Get(u)
		if e != nil {
			t.Fatal(e)
		}
		defer r.Body.Close()
		b, _ := io.ReadAll(r.Body)
		return string(b)
	}
	master := get(u)
	v := Variants(master, u)
	if len(v) != 1 || !strings.Contains(v[0].URL, "variant.m3u8") {
		t.Fatal(master)
	}
	playlist := get(v[0].URL)
	if strings.Contains(playlist, "../") || !strings.Contains(playlist, "init.mp4") || !strings.Contains(playlist, "key.bin") {
		t.Fatal(playlist)
	}
	for _, line := range strings.Split(playlist, "\n") {
		if strings.HasPrefix(line, "http") && get(line) != "segment content" {
			t.Fatal("segment mismatch")
		}
	}
	g.mu.Lock()
	count := len(g.targets)
	g.mu.Unlock()
	get(u)
	g.mu.Lock()
	if len(g.targets) != count {
		t.Error("duplicate manifest registrations")
	}
	g.mu.Unlock()
	release()
	r, e := http.Get(u)
	if e != nil {
		t.Fatal(e)
	}
	r.Body.Close()
	if r.StatusCode != 404 {
		t.Fatal("released session still accessible")
	}
}

// FFmpeg closes a chunked response at its last chunk, and its next read of the
// download input returns an I/O error. At the end of the download FFmpeg reports
// that error instead of the end of the file, and -xerror fails a complete
// episode. net/http starts chunking once a handler writes more than 2 KB without
// a declared length, and every real episode playlist passes that.
func TestGatewayDeclaresTheLengthOfRewrittenPlaylists(t *testing.T) {
	var manifest strings.Builder
	manifest.WriteString("#EXTM3U\n#EXT-X-TARGETDURATION:6\n#EXT-X-PLAYLIST-TYPE:VOD\n#EXT-X-MAP:URI=\"init.jpg\"\n")
	for i := range 240 {
		fmt.Fprintf(&manifest, "#EXTINF:6.006,\nsegment-%03d.jpg\n", i)
	}
	manifest.WriteString("#EXT-X-ENDLIST\n")
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		io.WriteString(w, manifest.String())
	}))
	defer upstream.Close()
	g, err := NewGateway()
	if err != nil {
		t.Fatal(err)
	}
	defer g.Close()
	u, release := g.Register(domain.Stream{URL: upstream.URL + "/playlist.jpg", Kind: "hls"})
	defer release()

	response, err := http.Get(u)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	body, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(string(body), "#EXT-X-ENDLIST\n") || strings.Count(string(body), "/segment.ts") != 240 {
		t.Fatalf("rewritten playlist is incomplete:\n%s", body)
	}
	if response.ContentLength != int64(len(body)) || len(response.TransferEncoding) > 0 {
		t.Fatalf("playlist of %d bytes sent with Content-Length %d and Transfer-Encoding %v", len(body), response.ContentLength, response.TransferEncoding)
	}
}

func TestSelectHighestAndFallback(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/master.jpg":
			io.WriteString(w, "#EXTM3U\n#EXT-X-STREAM-INF:BANDWIDTH=500,RESOLUTION=852x480\n480.jpg\n#EXT-X-STREAM-INF:BANDWIDTH=1500,RESOLUTION=1920x1080\n1080.jpg\n#EXT-X-STREAM-INF:BANDWIDTH=1000,RESOLUTION=1280x720\n720.jpg\n")
		case "/1080.jpg":
			http.NotFound(w, r)
		default:
			io.WriteString(w, "#EXTM3U\n#EXTINF:1,\nseg.jpg\n")
		}
	}))
	defer s.Close()
	best, e := Best(context.Background(), domain.Stream{URL: s.URL + "/master.jpg", Kind: "hls"})
	if e != nil || !strings.HasSuffix(best.URL, "720.jpg") {
		t.Fatalf("%+v %v", best, e)
	}
}
func TestValidateRejectsHTML(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, "<html>error</html>") }))
	defer s.Close()
	if Validate(context.Background(), domain.Stream{URL: s.URL, Kind: "hls"}) == nil {
		t.Fatal("HTML is not HLS")
	}
}

func TestValidatePreservesProviderUserAgent(t *testing.T) {
	const expected = "Mozilla/5.0 ProviderPlayer/1.0"
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("User-Agent"); got != expected {
			t.Errorf("User-Agent = %q, want %q", got, expected)
			http.Error(w, "wrong user agent", http.StatusForbidden)
			return
		}
		w.WriteHeader(http.StatusPartialContent)
		io.WriteString(w, "media")
	}))
	defer s.Close()
	if err := Validate(context.Background(), domain.Stream{URL: s.URL, Kind: "file", Headers: map[string]string{"User-Agent": expected}}); err != nil {
		t.Fatal(err)
	}
}

func TestGatewayPreservesProviderUserAgent(t *testing.T) {
	const expected = "Mozilla/5.0 ProviderPlayer/1.0"
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("User-Agent"); got != expected {
			t.Errorf("User-Agent = %q, want %q", got, expected)
			http.Error(w, "wrong user agent", http.StatusForbidden)
			return
		}
		w.Header().Set("Content-Type", "video/mp4")
		w.WriteHeader(http.StatusPartialContent)
		io.WriteString(w, "media")
	}))
	defer upstream.Close()
	g, err := NewGateway()
	if err != nil {
		t.Fatal(err)
	}
	defer g.Close()
	u, release := g.Register(domain.Stream{URL: upstream.URL, Kind: "file", Headers: map[string]string{"User-Agent": expected}})
	defer release()
	r, err := http.Get(u)
	if err != nil {
		t.Fatal(err)
	}
	r.Body.Close()
	if r.StatusCode != http.StatusPartialContent {
		t.Fatalf("status = %d, want %d", r.StatusCode, http.StatusPartialContent)
	}
}

func TestGatewayDoesNotExposeRedirectToAdvertisingHost(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Location", "https://t.dtscout.com/tracker")
		w.WriteHeader(http.StatusFound)
	}))
	defer upstream.Close()
	g, err := NewGateway()
	if err != nil {
		t.Fatal(err)
	}
	defer g.Close()
	u, release := g.Register(domain.Stream{URL: upstream.URL + "/episode.mp4", Kind: "file"})
	defer release()

	response, err := http.Get(u)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusBadGateway || strings.Contains(response.Header.Get("Location"), "dtscout") {
		t.Fatalf("gateway exposed advertising redirect: status=%d location=%q", response.StatusCode, response.Header.Get("Location"))
	}
}

func TestGatewayCountsTheMediaOfASessionAndRetriesPassingFailures(t *testing.T) {
	previous := retryDelay
	retryDelay = time.Millisecond
	defer func() { retryDelay = previous }()
	var calls atomic.Int32
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/list.m3u8":
			io.WriteString(w, "#EXTM3U\n#EXTINF:5,\nsegment.ts\n#EXTINF:5,\ngone.ts\n#EXT-X-ENDLIST\n")
		case "/segment.ts":
			if calls.Add(1) < 3 {
				w.WriteHeader(http.StatusBadGateway)
				return
			}
			w.Write(make([]byte, 5000))
		default:
			calls.Add(100)
			http.NotFound(w, r)
		}
	}))
	defer upstream.Close()
	g, err := NewGateway()
	if err != nil {
		t.Fatal(err)
	}
	defer g.Close()
	u, release := g.Register(domain.Stream{URL: upstream.URL + "/list.m3u8", Kind: "hls"})
	read := func(address string) (int, string) {
		response, err := http.Get(address)
		if err != nil {
			t.Fatal(err)
		}
		defer response.Body.Close()
		body, _ := io.ReadAll(response.Body)
		return response.StatusCode, string(body)
	}
	_, playlist := read(u)
	if got := g.Received(u); got != 0 {
		t.Fatalf("the playlist counted as %d bytes of media", got)
	}
	lines := strings.Split(playlist, "\n")
	if status, body := read(lines[2]); status != 200 || len(body) != 5000 || calls.Load() != 3 {
		t.Fatalf("segment: status %d, %d bytes, %d requests; want it on the third", status, len(body), calls.Load())
	}
	if got := g.Received(u); got != 5000 {
		t.Fatalf("Received = %d, want 5000", got)
	}
	if status, _ := read(lines[4]); status != 404 || calls.Load() != 103 {
		t.Fatalf("a missing segment gave %d after %d requests; it must not be asked for again", status, calls.Load()-3)
	}
	release()
	if got := g.Received(u); got != 0 {
		t.Fatalf("a released session still counts %d bytes", got)
	}
}
