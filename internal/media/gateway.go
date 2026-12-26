// Package media provides local, bounded HTTP sessions for remote media. Rewriting
// manifests avoids relying on misleading CDN suffixes such as AnimeFire's .jpg.
package media

import (
	"bufio"
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"github.com/henriqqw/animecaos/internal/domain"
	"github.com/henriqqw/animecaos/internal/netx"
	"io"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

type target struct {
	URL          string
	Headers      map[string]string
	Session      string
	Alternatives []string
	received     *atomic.Int64 // shared by the session; see Received
}
type Gateway struct {
	mu       sync.Mutex
	targets  map[string]target
	archives map[string]archivePage
	server   *http.Server
	base     string
	client   *http.Client
}

func ID() string {
	var b [16]byte
	_, e := rand.Read(b[:])
	if e != nil {
		panic(e)
	}
	return hex.EncodeToString(b[:])
}
func NewGateway() (*Gateway, error) {
	l, e := net.Listen("tcp", "127.0.0.1:0")
	if e != nil {
		return nil, e
	}
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.ResponseHeaderTimeout = 30 * time.Second
	g := &Gateway{targets: map[string]target{}, archives: map[string]archivePage{}, base: "http://" + l.Addr().String(), client: &http.Client{Transport: transport, CheckRedirect: netx.RejectAdvertisingRedirect}}
	g.server = &http.Server{Handler: http.HandlerFunc(g.serve), ReadHeaderTimeout: 5 * time.Second}
	go g.server.Serve(l)
	return g, nil
}
func (g *Gateway) Close() error { return g.server.Close() }
func (g *Gateway) Register(s domain.Stream) (string, func()) {
	session := ID()
	ext := "file.mp4"
	if s.Kind == "hls" {
		ext = "master.m3u8"
	}
	u := g.add(target{URL: s.URL, Headers: s.Headers, Session: session, received: new(atomic.Int64)}, ext)
	return u, func() {
		g.mu.Lock()
		defer g.mu.Unlock()
		for k, t := range g.targets {
			if t.Session == session {
				delete(g.targets, k)
			}
		}
	}
}

// Received is how many bytes of media the source of u, an address that Register
// gave, has sent so far. Playlists do not count: a source can answer with one
// and then have none of its segments.
func (g *Gateway) Received(u string) int64 {
	g.mu.Lock()
	defer g.mu.Unlock()
	if t, ok := g.targets[strings.TrimPrefix(u, g.base+"/media/")]; ok && t.received != nil {
		return t.received.Load()
	}
	return 0
}

func (g *Gateway) add(added target, ext string) string {
	key := ID() + "/" + ext
	g.mu.Lock()
	for existing, t := range g.targets {
		if t.Session == added.Session && t.URL == added.URL {
			g.mu.Unlock()
			return g.base + "/media/" + existing
		}
	}
	g.targets[key] = added
	g.mu.Unlock()
	return g.base + "/media/" + key
}

func (g *Gateway) RegisterImage(primary string, alternatives []string, headers map[string]string) (string, func()) {
	u, release := g.Register(domain.Stream{URL: primary, Headers: headers})
	key := strings.TrimPrefix(u, g.base+"/media/")
	g.mu.Lock()
	t := g.targets[key]
	t.Alternatives = append([]string{}, alternatives...)
	g.targets[key] = t
	g.mu.Unlock()
	return u, release
}

var uriRE = regexp.MustCompile(`URI="([^"]+)"`)

func (g *Gateway) rewrite(manifest, base string, t target) string {
	baseURL, _ := url.Parse(base)
	resolve := func(ref, ext string) string {
		u, e := url.Parse(ref)
		if e != nil {
			return ""
		}
		u = baseURL.ResolveReference(u)
		if u.Scheme != "https" && u.Scheme != "http" {
			return ""
		}
		return g.add(target{URL: u.String(), Headers: t.Headers, Session: t.Session, received: t.received}, ext)
	}
	lines := strings.Split(manifest, "\n")
	variant := false
	for i, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "#") {
			if strings.HasPrefix(line, "#EXT-X-STREAM-INF:") {
				variant = true
			}
			ext := "playlist.m3u8"
			if strings.HasPrefix(line, "#EXT-X-KEY:") {
				ext = "key.bin"
			}
			if strings.HasPrefix(line, "#EXT-X-MAP:") {
				ext = "init.mp4"
			}
			lines[i] = uriRE.ReplaceAllStringFunc(line, func(s string) string { m := uriRE.FindStringSubmatch(s); return `URI="` + resolve(m[1], ext) + `"` })
		} else {
			ext := "segment.ts"
			if variant {
				ext = "variant.m3u8"
				variant = false
			}
			lines[i] = resolve(line, ext)
		}
	}
	return strings.Join(lines, "\n")
}
func (g *Gateway) serve(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" && r.Method != "HEAD" {
		w.WriteHeader(405)
		return
	}
	if strings.HasPrefix(r.URL.Path, "/archive/") {
		g.serveArchive(w, r)
		return
	}
	key := strings.TrimPrefix(r.URL.Path, "/media/")
	g.mu.Lock()
	t, ok := g.targets[key]
	g.mu.Unlock()
	if !ok {
		http.NotFound(w, r)
		return
	}
	var resp *http.Response
	var e error
	for i, u := range append([]string{t.URL}, t.Alternatives...) {
		if netx.IsAdvertisingURL(u) {
			e = fmt.Errorf("URL de anúncio ou rastreamento ignorada")
			continue
		}
		req, err := http.NewRequestWithContext(r.Context(), r.Method, u, nil)
		if err != nil {
			e = err
			continue
		}
		for k, v := range t.Headers {
			req.Header.Set(k, v)
		}
		if req.Header.Get("User-Agent") == "" {
			req.Header.Set("User-Agent", netx.UserAgent)
		}
		if v := r.Header.Get("Range"); v != "" {
			req.Header.Set("Range", v)
		}
		resp, e = g.fetch(req)
		if e == nil && resp.StatusCode >= 200 && resp.StatusCode < 300 {
			break
		}
		if location := locationOf(resp); location != "" && netx.IsAdvertisingURL(location) {
			resp.Body.Close()
			resp = nil
			e = fmt.Errorf("redirecionamento para anúncio ou rastreador bloqueado")
			continue
		}
		if resp != nil && i < len(t.Alternatives) {
			resp.Body.Close()
		}
	}
	if e != nil {
		http.Error(w, "fonte indisponível", http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		w.WriteHeader(resp.StatusCode)
		return
	}
	reader := bufio.NewReader(resp.Body)
	prefix, _ := reader.Peek(16)
	if strings.HasPrefix(strings.TrimSpace(string(prefix)), "#EXTM3U") {
		b, e := io.ReadAll(io.LimitReader(reader, 4<<20))
		if e != nil {
			http.Error(w, "manifesto inválido", http.StatusBadGateway)
			return
		}
		playlist := g.rewrite(string(b), resp.Request.URL.String(), t)
		w.Header().Set("Content-Type", "application/vnd.apple.mpegurl")
		// Without a declared length, net/http chunks any playlist over 2 KB.
		// FFmpeg closes a chunked input at its last chunk and records an I/O
		// error on the next read; at the end of a download it reports that
		// error in place of the end of the file, and -xerror fails the episode.
		w.Header().Set("Content-Length", strconv.Itoa(len(playlist)))
		io.WriteString(w, playlist)
		return
	}
	for _, k := range []string{"Content-Type", "Content-Length", "Content-Range", "Accept-Ranges"} {
		if v := resp.Header.Get(k); v != "" {
			w.Header().Set(k, v)
		}
	}
	w.WriteHeader(resp.StatusCode)
	io.Copy(w, countingReader{reader, t.received})
}

// locationOf is where resp redirects to, or "" when it does not.
func locationOf(resp *http.Response) string {
	if resp == nil {
		return ""
	}
	return resp.Header.Get("Location")
}

type countingReader struct {
	io.Reader
	count *atomic.Int64
}

func (r countingReader) Read(p []byte) (int, error) {
	n, err := r.Reader.Read(p)
	if r.count != nil {
		r.count.Add(int64(n))
	}
	return n, err
}

const (
	fetchAttempts = 3
	// A failure that took longer than this is not a passing one: another
	// attempt would only hold the player.
	fastFailure = 5 * time.Second
)

// fetch asks again when the source fails for a moment. An episode has hundreds
// of segments, and FFmpeg gives up the download at the first one that fails.
func (g *Gateway) fetch(req *http.Request) (*http.Response, error) {
	for attempt := 1; ; attempt++ {
		started := time.Now()
		resp, err := g.client.Do(req)
		passing := err != nil || resp.StatusCode >= 500 || resp.StatusCode == http.StatusTooManyRequests
		if !passing || attempt == fetchAttempts || time.Since(started) > fastFailure {
			return resp, err
		}
		if resp != nil {
			resp.Body.Close()
		}
		select {
		case <-req.Context().Done():
			return nil, req.Context().Err()
		case <-time.After(time.Duration(attempt) * retryDelay):
		}
	}
}

var retryDelay = 300 * time.Millisecond

func Validate(ctx context.Context, s domain.Stream) error {
	if netx.IsAdvertisingURL(s.URL) {
		return fmt.Errorf("URL de anúncio ou rastreamento ignorada")
	}
	r, e := http.NewRequestWithContext(ctx, "GET", s.URL, nil)
	if e != nil {
		return e
	}
	for k, v := range s.Headers {
		r.Header.Set(k, v)
	}
	if r.Header.Get("User-Agent") == "" {
		r.Header.Set("User-Agent", netx.UserAgent)
	}
	r.Header.Set("Range", "bytes=0-1023")
	client := http.Client{Timeout: 12 * time.Second, CheckRedirect: netx.RejectAdvertisingRedirect}
	resp, e := client.Do(r)
	if e != nil {
		return e
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("vídeo indisponível na origem (HTTP %d)", resp.StatusCode)
	}
	b, e := io.ReadAll(io.LimitReader(resp.Body, 1024))
	if e != nil {
		return e
	}
	if s.Kind == "hls" && !strings.HasPrefix(strings.TrimSpace(string(b)), "#EXTM3U") {
		return fmt.Errorf("a origem não retornou um manifesto HLS")
	}
	if len(b) == 0 {
		return fmt.Errorf("vídeo vazio")
	}
	return nil
}
