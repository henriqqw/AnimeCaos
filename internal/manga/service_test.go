package manga

import (
	"archive/zip"
	"context"
	"encoding/json"
	"github.com/henriqqw/animecaos/internal/domain"
	"github.com/henriqqw/animecaos/internal/netx"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestDiscoverUsesCatalogOrderingAndGenreTags(t *testing.T) {
	var mu sync.Mutex
	var requests []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/manga/tag" {
			json.NewEncoder(w).Encode(map[string]any{"data": []any{
				map[string]any{"id": "action-id", "attributes": map[string]any{"name": map[string]string{"en": "Action"}, "group": "genre"}},
				map[string]any{"id": "theme-id", "attributes": map[string]any{"name": map[string]string{"en": "Martial Arts"}, "group": "theme"}},
			}})
			return
		}
		if r.URL.Path != "/manga" {
			http.NotFound(w, r)
			return
		}
		query := r.URL.Query()
		mu.Lock()
		requests = append(requests, r.URL.RawQuery)
		mu.Unlock()
		title, id := "Newest", "newest-id"
		if query.Get("status[]") == "ongoing" {
			title, id = "Ongoing", "ongoing-id"
		} else if query.Get("order[followedCount]") == "desc" {
			title, id = "Popular", "popular-id"
		}
		json.NewEncoder(w).Encode(map[string]any{"data": []any{map[string]any{
			"id": id,
			"attributes": map[string]any{
				"title": map[string]string{"en": title}, "description": map[string]string{"en": "Description"},
				"status": "ongoing", "availableTranslatedLanguages": []string{"pt-br"},
			},
			"relationships": []any{map[string]any{"type": "cover_art", "attributes": map[string]string{"fileName": "cover"}}},
		}}})
	}))
	defer server.Close()
	s := New(netx.New())
	s.Base = server.URL
	s.Gate.Interval = 0

	discovery, err := s.Discover(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(discovery.Popular) != 1 || discovery.Popular[0].ID != "popular-id" || len(discovery.Featured) != 1 || discovery.Featured[0].ID != "popular-id" {
		t.Fatalf("popular/featured shelves were not built from the follower ranking: %#v", discovery)
	}
	if len(discovery.RecentlyUpdated) != 1 || discovery.RecentlyUpdated[0].ID != "newest-id" || len(discovery.Publishing) != 1 || discovery.Publishing[0].ID != "ongoing-id" {
		t.Fatalf("catalog shelves do not reflect their requested sort/status: %#v", discovery)
	}
	if discovery.Popular[0].Cover != "https://uploads.mangadex.org/covers/popular-id/cover.256.jpg" || discovery.Popular[0].Banner != "https://uploads.mangadex.org/covers/popular-id/cover.512.jpg" {
		t.Fatalf("unexpected cover variants: %#v", discovery.Popular[0])
	}
	if len(discovery.Categories) != 1 || discovery.Categories[0].ID != "action-id" || discovery.Categories[0].Name != "Ação" {
		t.Fatalf("expected the translated genre but not a theme tag: %#v", discovery.Categories)
	}
	mu.Lock()
	got := append([]string(nil), requests...)
	mu.Unlock()
	sort.Strings(got)
	if len(got) != 3 {
		t.Fatalf("expected three catalog requests, got %d", len(got))
	}
	contains := func(fragment string) bool {
		for _, request := range got {
			if strings.Contains(request, fragment) {
				return true
			}
		}
		return false
	}
	if !contains("order%5BfollowedCount%5D=desc") || !contains("order%5BlatestUploadedChapter%5D=desc") || !contains("status%5B%5D=ongoing") {
		t.Fatalf("expected follower, recent chapter, and ongoing queries; got %v", got)
	}
}

func TestByCategoryFiltersByOfficialTagID(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		query := r.URL.Query()
		if query.Get("includedTags[]") != "action-id" || query.Get("order[followedCount]") != "desc" {
			t.Errorf("unexpected category query: %s", r.URL.RawQuery)
		}
		if query.Get("contentRating[]") == "" || query.Get("limit") != "20" {
			t.Errorf("category request omitted content or result bounds: %s", r.URL.RawQuery)
		}
		json.NewEncoder(w).Encode(map[string]any{"data": []any{}})
	}))
	defer server.Close()
	s := New(netx.New())
	s.Base = server.URL
	s.Gate.Interval = 0
	if _, err := s.ByCategory(context.Background(), "action-id"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ByCategory(context.Background(), " "); err == nil {
		t.Fatal("empty category id was accepted")
	}
}

func TestChapterDownloadAndCBZ(t *testing.T) {
	var base string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/at-home/server/chapter":
			json.NewEncoder(w).Encode(map[string]any{"baseUrl": base, "chapter": map[string]any{"hash": "hash", "data": []string{"missing.jpg", "2.png"}, "dataSaver": []string{"1.jpg", "2.jpg"}}})
		case "/data-saver/hash/1.jpg":
			io.WriteString(w, "jpeg-page")
		case "/data/hash/2.png":
			io.WriteString(w, "png-page")
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	base = server.URL
	s := New(netx.New())
	s.Base = base
	s.Gate.Interval = 0
	dir := t.TempDir()
	progress := 0
	path, e := s.Download(context.Background(), domain.Manga{Title: "Mangá / teste"}, domain.Chapter{ID: "chapter", Number: "1", Volume: "1"}, dir, func(n, total int) {
		progress = n
		if total != 2 {
			t.Error("wrong total")
		}
	})
	if e != nil {
		t.Fatal(e)
	}
	if progress != 2 {
		t.Fatal("missing progress")
	}
	z, e := zip.OpenReader(path)
	if e != nil {
		t.Fatal(e)
	}
	defer z.Close()
	if len(z.File) != 2 || filepath.Ext(z.File[1].Name) != ".png" {
		t.Fatal("page types/order lost")
	}
	r, e := z.File[0].Open()
	if e != nil {
		t.Fatal(e)
	}
	b, _ := io.ReadAll(r)
	r.Close()
	if string(b) != "jpeg-page" {
		t.Fatal("CBZ data mismatch")
	}
	entries, _ := os.ReadDir(filepath.Dir(path))
	if len(entries) != 1 {
		t.Fatal("partial files retained")
	}
}
func TestFailedChapterNeverPublished(t *testing.T) {
	var base string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/at-home/server/ch" {
			json.NewEncoder(w).Encode(map[string]any{"baseUrl": base, "chapter": map[string]any{"hash": "hash", "data": []string{"1.jpg"}}})
		} else {
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	base = server.URL
	s := New(netx.New())
	s.Base = base
	s.Gate.Interval = 0
	dir := t.TempDir()
	_, e := s.Download(context.Background(), domain.Manga{Title: "Title"}, domain.Chapter{ID: "ch", Number: "1"}, dir, func(int, int) {})
	if e == nil {
		t.Fatal("missing page accepted")
	}
	filepath.WalkDir(dir, func(path string, d os.DirEntry, e error) error {
		if !d.IsDir() {
			t.Errorf("partial published: %s", path)
		}
		return nil
	})
}

func TestChaptersExposeScanlationGroupForAttribution(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasSuffix(r.URL.Path, "/feed") {
			http.NotFound(w, r)
			return
		}
		json.NewEncoder(w).Encode(map[string]any{
			"total": 1,
			"data": []any{map[string]any{
				"id":            "chapter-1",
				"attributes":    map[string]any{"title": "Romance Dawn", "chapter": "1", "volume": "1", "pages": 18},
				"relationships": []any{map[string]any{"type": "scanlation_group", "attributes": map[string]any{"name": "Grupo de tradução"}}},
			}},
		})
	}))
	defer server.Close()
	s := New(netx.New())
	s.Base = server.URL
	s.Gate.Interval = 0
	chapters, err := s.ChaptersLanguage(context.Background(), "manga-id", "pt-br")
	if err != nil {
		t.Fatal(err)
	}
	if len(chapters) != 1 || chapters[0].Group != "Grupo de tradução" {
		t.Fatalf("chapter group attribution not preserved: %#v", chapters)
	}
}

func TestPageSourcesFallsBackToSaverWhenOriginalPageIsMissing(t *testing.T) {
	var base string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/at-home/server/chapter" {
			http.NotFound(w, r)
			return
		}
		json.NewEncoder(w).Encode(map[string]any{
			"baseUrl": base,
			"chapter": map[string]any{
				"hash":      "chapter-hash",
				"data":      []string{"", "original.jpg"},
				"dataSaver": []string{"saved.jpg", ""},
			},
		})
	}))
	defer server.Close()
	base = server.URL + "/token/"

	s := New(netx.New())
	s.Base = server.URL
	s.Gate.Interval = 0
	pages, err := s.PageSources(context.Background(), "chapter")
	if err != nil {
		t.Fatal(err)
	}
	if len(pages) != 2 {
		t.Fatalf("expected two pages, got %d", len(pages))
	}
	if want := base + "data-saver/chapter-hash/saved.jpg"; pages[0].URL != want {
		t.Fatalf("saver-only page URL = %q, want %q", pages[0].URL, want)
	}
	if want := base + "data/chapter-hash/original.jpg"; pages[1].URL != want {
		t.Fatalf("original page URL = %q, want %q", pages[1].URL, want)
	}
}

func TestPageSourcesRejectsInvalidServerAndEmptyChapter(t *testing.T) {
	var base string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]any{
			"baseUrl": base,
			"chapter": map[string]any{"hash": "hash", "data": []string{"1.jpg"}},
		})
	}))
	defer server.Close()
	s := New(netx.New())
	s.Base = server.URL
	s.Gate.Interval = 0

	if _, err := s.PageSources(context.Background(), " "); err == nil {
		t.Fatal("empty chapter id should be rejected")
	}
	base = "javascript:alert(1)"
	if _, err := s.PageSources(context.Background(), "chapter"); err == nil {
		t.Fatal("non-HTTP page server should be rejected")
	}
}

// mangaDexEdge reproduz a borda do MangaDex observada em 06/12/2026: pedido com
// User-Agent de navegador é redirecionado para o desafio anti-bot, uma página
// HTML, e pedido sem User-Agent recebe 400.
func mangaDexEdge(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		agent := r.Header.Get("User-Agent")
		switch {
		case r.URL.Path == "/edge/challenge":
			w.Header().Set("Content-Type", "text/html")
			io.WriteString(w, "<!doctype html><title>MangaDex</title>")
		case agent == "":
			http.Error(w, "You must set an appropriate User-Agent header", http.StatusBadRequest)
		case strings.HasPrefix(agent, "Mozilla/"):
			http.Redirect(w, r, "/edge/challenge", http.StatusFound)
		default:
			next.ServeHTTP(w, r)
		}
	})
}

func TestDiscoverWorksBehindMangaDexBotChallenge(t *testing.T) {
	server := httptest.NewServer(mangaDexEdge(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/manga/tag" {
			json.NewEncoder(w).Encode(map[string]any{"data": []any{
				map[string]any{"id": "action-id", "attributes": map[string]any{"name": map[string]string{"en": "Action"}, "group": "genre"}},
			}})
			return
		}
		json.NewEncoder(w).Encode(map[string]any{"data": []any{map[string]any{
			"id": "manga-id", "attributes": map[string]any{"title": map[string]string{"en": "Manga"}},
		}}})
	})))
	defer server.Close()
	s := New(netx.New())
	s.Base = server.URL
	s.Gate.Interval = 0

	discovery, err := s.Discover(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if discovery.Warning != "" || len(discovery.Popular) != 1 || len(discovery.Publishing) != 1 || len(discovery.Categories) != 1 {
		t.Fatalf("discovery = %+v, want every shelf and the categories loaded", discovery)
	}
}

func TestChapterDownloadWorksBehindMangaDexBotChallenge(t *testing.T) {
	var base string
	server := httptest.NewServer(mangaDexEdge(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/at-home/server/chapter":
			json.NewEncoder(w).Encode(map[string]any{"baseUrl": base, "chapter": map[string]any{"hash": "hash", "data": []string{"1.jpg"}}})
		case "/data/hash/1.jpg":
			io.WriteString(w, "jpeg-page")
		default:
			http.NotFound(w, r)
		}
	})))
	defer server.Close()
	base = server.URL
	s := New(netx.New())
	s.Base = base
	s.Gate.Interval = 0

	path, err := s.Download(context.Background(), domain.Manga{Title: "Mangá"}, domain.Chapter{ID: "chapter", Number: "1"}, t.TempDir(), func(int, int) {})
	if err != nil {
		t.Fatal(err)
	}
	z, err := zip.OpenReader(path)
	if err != nil {
		t.Fatal(err)
	}
	defer z.Close()
	page, err := z.File[0].Open()
	if err != nil {
		t.Fatal(err)
	}
	defer page.Close()
	if b, _ := io.ReadAll(page); string(b) != "jpeg-page" {
		t.Fatalf("page = %q, want the image served to the app", b)
	}
}

func TestLiveMangaDex(t *testing.T) {
	if os.Getenv("ANIMECAOS_LIVE") != "1" {
		t.Skip("set ANIMECAOS_LIVE=1")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	s := New(netx.New())
	discovery, e := s.Discover(ctx)
	if e != nil || discovery.Warning != "" || len(discovery.Categories) == 0 {
		t.Fatalf("discover: %v %q", e, discovery.Warning)
	}
	items, e := s.Search(ctx, "One Piece")
	if e != nil || len(items) == 0 {
		t.Fatalf("search: %v", e)
	}
	chapters, e := s.Chapters(ctx, items[0].ID)
	if e != nil || len(chapters) == 0 {
		t.Fatalf("chapters: %v", e)
	}
	pages, e := s.PageSources(ctx, chapters[0].ID)
	if e != nil || len(pages) == 0 {
		t.Fatalf("pages: %v", e)
	}
	var home struct {
		Base    string `json:"baseUrl"`
		Chapter struct {
			Hash  string   `json:"hash"`
			Saver []string `json:"dataSaver"`
		} `json:"chapter"`
	}
	s.get(ctx, "/at-home/server/"+chapters[0].ID, &home)
	if len(home.Chapter.Saver) > 0 {
		r, e := s.Client.Do(ctx, "GET", home.Base+"/data-saver/"+home.Chapter.Hash+"/"+home.Chapter.Saver[0], nil, requestHeaders())
		if r != nil {
			r.Body.Close()
		}
		t.Logf("original first page %s; saver result %v", pages[0], e)
	}
	path, e := s.Download(ctx, items[0], chapters[0], t.TempDir(), func(int, int) {})
	if e != nil {
		t.Fatal(e)
	}
	z, e := zip.OpenReader(path)
	if e != nil {
		t.Fatal(e)
	}
	defer z.Close()
	if len(z.File) != len(pages) {
		t.Fatal("missing pages")
	}
	t.Logf("%s: %d chapters, downloaded %d pages into a readable CBZ", items[0].Title, len(chapters), len(z.File))
}
