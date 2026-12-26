package app

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/henriqqw/animecaos/internal/domain"
	"github.com/henriqqw/animecaos/internal/integrations"
	"github.com/henriqqw/animecaos/internal/securestore"
	"github.com/henriqqw/animecaos/internal/tracking"
)

func TestChapterNumberCountsTheWholePart(t *testing.T) {
	for number, want := range map[string]int{
		"12": 12, "12.5": 12, "10.1": 10, " 7 ": 7, "1": 1, "1e3": 1000,
		"": 0, "0": 0, "0.5": 0, "-3": 0, "Oneshot": 0, "NaN": 0, "Inf": 0, "1e12": 0,
	} {
		if got := tracking.ChapterNumber(number); got != want {
			t.Errorf("tracking.ChapterNumber(%q) = %d, want %d", number, got, want)
		}
	}
}

// tokenVault is a credential store with AniList and MyAnimeList tokens that
// only the fixture servers of the test accept.
type tokenVault map[string]string

func (v tokenVault) Get(key string) (string, error) {
	value, ok := v[key]
	if !ok {
		return "", securestore.ErrNotFound
	}
	return value, nil
}
func (tokenVault) Set(string, string) error { return nil }
func (tokenVault) Delete(string) error      { return nil }

// trackers stands in for MangaDex, AniList and MyAnimeList, counting the
// requests each receives and keeping the list writes as lines.
type trackers struct {
	mu      sync.Mutex
	counts  map[string]int
	written []string
}

func (f *trackers) note(key, write string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.counts[key]++
	if write != "" {
		f.written = append(f.written, write)
	}
}

func (f *trackers) count(key string) int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.counts[key]
}

func (f *trackers) writes() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.written...)
}

// syncedService is a Service with AniList and MyAnimeList connected, whose
// MangaDex, AniList and MyAnimeList are the fixture servers of f.
func syncedService(t *testing.T, f *trackers) *Service {
	t.Helper()
	mangadex := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.note("mangadex "+r.URL.Path, "")
		io.WriteString(w, `{"result":"ok","data":{"id":"md-one-piece","type":"manga","attributes":{"links":{"al":"30013","mal":"13"}}}}`)
	}))
	t.Cleanup(mangadex.Close)
	anilist := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Query     string         `json:"query"`
			Variables map[string]any `json:"variables"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("decode GraphQL request: %v", err)
		}
		if strings.Contains(body.Query, "SaveMediaListEntry") {
			f.note("anilist write", fmt.Sprintf("anilist %v chapter %v %v", body.Variables["id"], body.Variables["progress"], body.Variables["status"]))
			io.WriteString(w, `{"data":{"SaveMediaListEntry":{"id":1,"progress":1}}}`)
			return
		}
		f.note("anilist read", "")
		io.WriteString(w, `{"data":{"Media":{"chapters":null,"mediaListEntry":{"progress":1,"status":"CURRENT"}}}}`)
	}))
	t.Cleanup(anilist.Close)
	mal := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			f.note("mal read", "")
			io.WriteString(w, `{"num_chapters":0,"my_list_status":{"status":"reading","num_chapters_read":1}}`)
			return
		}
		body, _ := io.ReadAll(r.Body)
		form, _ := url.ParseQuery(string(body))
		f.note("mal write", fmt.Sprintf("mal %s chapter %s %s", r.URL.Path, form.Get("num_chapters_read"), form.Get("status")))
	}))
	t.Cleanup(mal.Close)

	s, err := New(context.Background(), t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.Close)
	s.manga.Base = mangadex.URL
	s.manga.Gate.Interval = 0
	s.metadata.URL = anilist.URL
	s.metadata.Gate.Interval = 0
	s.accounts = integrations.NewAccountsWithCredentials(s.db, s.metadata, tokenVault{
		"oauth:anilist": `{"accessToken":"ani-token"}`,
		"oauth:mal":     `{"accessToken":"mal-token"}`,
	})
	s.tracker.Accounts = s.accounts
	s.accounts.MALAPIBase = mal.URL + "/v2"
	s.accounts.MALGate.Interval = 0
	return s
}

func TestFinishedChapterSyncsMangaProgressOncePerDay(t *testing.T) {
	f := &trackers{counts: map[string]int{}}
	s := syncedService(t, f)
	onePiece := domain.Manga{ID: "md-one-piece", Title: "One Piece"}
	save := func(chapter domain.Chapter, page int) {
		t.Helper()
		if err := s.SaveMangaProgress(domain.MangaProgress{Manga: onePiece, Chapter: chapter, Page: page}); err != nil {
			t.Fatal(err)
		}
	}

	// The reader saves the page on screen and saves again on leaving: the
	// last page arrives three times, and only the first one syncs.
	two := domain.Chapter{ID: "ch-2", Number: "2", Pages: 5}
	for _, page := range []int{0, 3, 4, 4, 4} {
		save(two, page)
	}
	s.syncs.Wait()
	for key, want := range map[string]int{"mangadex /manga/md-one-piece": 1, "anilist read": 1, "anilist write": 1, "mal read": 1, "mal write": 1} {
		if got := f.count(key); got != want {
			t.Errorf("%s: %d requests, want %d", key, got, want)
		}
	}

	// The next chapter takes the IDs from the cache.
	save(domain.Chapter{ID: "ch-3", Number: "3", Pages: 4}, 3)
	s.syncs.Wait()
	if got := f.count("mangadex /manga/md-one-piece"); got != 1 {
		t.Errorf("MangaDex was asked %d times for the IDs, want once", got)
	}

	// A oneshot has no chapter number: it enters the log and syncs nothing.
	save(domain.Chapter{ID: "ch-oneshot", Pages: 3}, 2)
	s.syncs.Wait()
	if got := f.count("anilist read"); got != 2 {
		t.Errorf("AniList was read %d times, want twice", got)
	}

	want := []string{
		"anilist 30013 chapter 2 CURRENT",
		"mal /v2/manga/13/my_list_status chapter 2 reading",
		"anilist 30013 chapter 3 CURRENT",
		"mal /v2/manga/13/my_list_status chapter 3 reading",
	}
	if got := f.writes(); strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("writes:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// Without a connected account, a finished chapter asks MangaDex nothing.
func TestFinishedChapterWithoutAccountsAsksNothing(t *testing.T) {
	var requests atomic.Int32
	mangadex := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		http.NotFound(w, r)
	}))
	defer mangadex.Close()
	s, err := New(context.Background(), t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	s.manga.Base = mangadex.URL
	chapter := domain.Chapter{ID: "ch-2", Number: "2", Pages: 5}
	if err := s.SaveMangaProgress(domain.MangaProgress{Manga: domain.Manga{ID: "md-one-piece"}, Chapter: chapter, Page: 4}); err != nil {
		t.Fatal(err)
	}
	s.syncs.Wait()
	if n := requests.Load(); n != 0 {
		t.Fatalf("MangaDex got %d requests", n)
	}
}

// Close waits for a sync in progress, which the cancel of the service
// context ends without an error on screen, and no sync starts after Close.
func TestCloseWaitsForSyncsAndStartsNoneAfter(t *testing.T) {
	var errorsShown atomic.Int32
	s, err := New(context.Background(), t.TempDir(), func(name string, _ any) {
		if name == "error" {
			errorsShown.Add(1)
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	var ended atomic.Bool
	s.goSync(func() error {
		<-s.ctx.Done()
		ended.Store(true)
		return s.ctx.Err()
	})
	s.Close()
	if !ended.Load() {
		t.Fatal("Close returned before the sync ended")
	}
	if n := errorsShown.Load(); n != 0 {
		t.Fatalf("a sync cancelled by Close showed %d errors", n)
	}
	var ran atomic.Bool
	s.goSync(func() error { ran.Store(true); return nil })
	s.syncs.Wait()
	if ran.Load() {
		t.Fatal("a sync started after Close")
	}
}
