package integrations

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
	"testing"

	"github.com/henriqqw/animecaos/internal/netx"
	"github.com/henriqqw/animecaos/internal/store"
)

// mangaLists stands in for the AniList GraphQL endpoint (/graphql) and the
// MyAnimeList manga API (/v2). aniList is the Media the AniList lookup
// returns and mal the body of the MyAnimeList lookup; each write is kept
// as one line.
type mangaLists struct {
	server   *httptest.Server
	mu       sync.Mutex
	requests int
	written  []string
}

func newMangaLists(t *testing.T, aniList, mal string) *mangaLists {
	t.Helper()
	f := &mangaLists{}
	f.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		f.requests++
		f.mu.Unlock()
		switch {
		case r.URL.Path == "/graphql":
			if got := r.Header.Get("Authorization"); got != "Bearer ani-token" {
				t.Errorf("AniList authorization = %q", got)
			}
			var body struct {
				Query     string         `json:"query"`
				Variables map[string]any `json:"variables"`
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Errorf("decode GraphQL request: %v", err)
			}
			if strings.Contains(body.Query, "SaveMediaListEntry") {
				f.write(fmt.Sprintf("anilist %v progress=%v status=%v", body.Variables["id"], body.Variables["progress"], body.Variables["status"]))
				io.WriteString(w, `{"data":{"SaveMediaListEntry":{"id":1,"progress":1}}}`)
				return
			}
			if !strings.Contains(body.Query, "type:MANGA") || !strings.Contains(body.Query, "chapters") {
				t.Errorf("the AniList lookup does not ask for a manga and its chapters: %s", body.Query)
			}
			io.WriteString(w, `{"data":{"Media":`+aniList+`}}`)
		case r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/v2/manga/"):
			if got := r.URL.Query().Get("fields"); got != "num_chapters,my_list_status" {
				t.Errorf("MyAnimeList lookup fields = %q", got)
			}
			if got := r.Header.Get("Authorization"); got != "Bearer access-token" {
				t.Errorf("MyAnimeList authorization = %q", got)
			}
			io.WriteString(w, mal)
		case r.Method == http.MethodPatch && strings.HasPrefix(r.URL.Path, "/v2/manga/") && strings.HasSuffix(r.URL.Path, "/my_list_status"):
			if got := r.Header.Get("X-MAL-CLIENT-ID"); got != "public-client" {
				t.Errorf("client id header = %q", got)
			}
			if got := r.Header.Get("Content-Type"); got != "application/x-www-form-urlencoded" {
				t.Errorf("content type = %q", got)
			}
			body, _ := io.ReadAll(r.Body)
			form, err := url.ParseQuery(string(body))
			if err != nil {
				t.Errorf("invalid form body: %v", err)
			}
			id := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/v2/manga/"), "/my_list_status")
			f.write(fmt.Sprintf("mal %s chapters=%s status=%s", id, form.Get("num_chapters_read"), form.Get("status")))
		default:
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.String())
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(f.server.Close)
	return f
}

func (f *mangaLists) write(line string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.written = append(f.written, line)
}

func (f *mangaLists) writes() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.written...)
}

func (f *mangaLists) count() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.requests
}

// accounts connects AniList and MyAnimeList with test tokens that only the
// fixture accepts.
func (f *mangaLists) accounts(t *testing.T) *Accounts {
	t.Helper()
	db, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	for provider, token := range map[string]string{"anilist": "ani-token", "mal": "access-token"} {
		if err := db.Put("auth", provider, Token{Access: token}); err != nil {
			t.Fatal(err)
		}
	}
	meta := NewMetadata(netx.New(), db)
	meta.URL = f.server.URL + "/graphql"
	meta.Gate.Interval = 0
	t.Cleanup(func() { meta.Close() })
	accounts := newTestAccounts(db, meta)
	accounts.Client.HTTP = f.server.Client()
	accounts.MALAPIBase = f.server.URL + "/v2"
	accounts.MALGate.Interval = 0
	return accounts
}

func sameLines(t *testing.T, got, want []string) {
	t.Helper()
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("writes:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// While a manga is being published, AniList has no chapter total and
// MyAnimeList gives 0: the entry moves to the chapter and stays as reading.
func TestSyncMangaMovesChaptersWhileTheTotalIsUnknown(t *testing.T) {
	f := newMangaLists(t,
		`{"chapters":null,"mediaListEntry":{"progress":1088,"status":"CURRENT"}}`,
		`{"num_chapters":0,"my_list_status":{"status":"reading","num_chapters_read":1088}}`)
	accounts := f.accounts(t)
	if err := accounts.SyncManga(context.Background(), "anilist", "public-client", 30013, 1090); err != nil {
		t.Fatal(err)
	}
	if err := accounts.SyncManga(context.Background(), "mal", "public-client", 13, 1090); err != nil {
		t.Fatal(err)
	}
	sameLines(t, f.writes(), []string{"anilist 30013 progress=1090 status=CURRENT", "mal 13 chapters=1090 status=reading"})
	if got := f.count(); got != 4 {
		t.Fatalf("got %d requests, want a lookup and a write on each list", got)
	}
}

// At the total the tracker has, the entry is completed. A chapter past that
// total, such as an extra MangaDex numbers after the last chapter, writes
// the total. The IDs and totals here are made up.
func TestSyncMangaCompletesAtTheTrackerTotal(t *testing.T) {
	f := newMangaLists(t, `{"chapters":139,"mediaListEntry":null}`, `{"num_chapters":139}`)
	accounts := f.accounts(t)
	if err := accounts.SyncManga(context.Background(), "anilist", "public-client", 9001, 141); err != nil {
		t.Fatal(err)
	}
	if err := accounts.SyncManga(context.Background(), "mal", "public-client", 9002, 139); err != nil {
		t.Fatal(err)
	}
	sameLines(t, f.writes(), []string{"anilist 9001 progress=139 status=COMPLETED", "mal 9002 chapters=139 status=completed"})
}

func TestSyncMangaKeepsListsThatAreAheadOrCompleted(t *testing.T) {
	for _, c := range []struct {
		name, aniList, mal string
	}{
		{"completed", `{"chapters":null,"mediaListEntry":{"progress":50,"status":"COMPLETED"}}`, `{"num_chapters":0,"my_list_status":{"status":"completed","num_chapters_read":50}}`},
		{"ahead", `{"chapters":null,"mediaListEntry":{"progress":70,"status":"CURRENT"}}`, `{"num_chapters":0,"my_list_status":{"status":"reading","num_chapters_read":70}}`},
		{"same chapter", `{"chapters":null,"mediaListEntry":{"progress":60,"status":"CURRENT"}}`, `{"num_chapters":0,"my_list_status":{"status":"reading","num_chapters_read":60}}`},
	} {
		t.Run(c.name, func(t *testing.T) {
			f := newMangaLists(t, c.aniList, c.mal)
			accounts := f.accounts(t)
			if err := accounts.SyncManga(context.Background(), "anilist", "public-client", 30013, 60); err != nil {
				t.Fatal(err)
			}
			if err := accounts.SyncManga(context.Background(), "mal", "public-client", 13, 60); err != nil {
				t.Fatal(err)
			}
			sameLines(t, f.writes(), nil)
			if got := f.count(); got != 2 {
				t.Fatalf("got %d requests, want one lookup on each list", got)
			}
		})
	}
}

func TestSyncMangaRefusesWhatItCannotSync(t *testing.T) {
	f := newMangaLists(t, `null`, `{}`)
	accounts := f.accounts(t)
	for _, c := range []struct {
		provider        string
		mediaID, number int
	}{
		{"discord", 30013, 5},
		{"anilist", 0, 5},
		{"mal", 13, 0},
	} {
		if err := accounts.SyncManga(context.Background(), c.provider, "public-client", c.mediaID, c.number); err == nil {
			t.Errorf("%+v: no error", c)
		}
	}
	if got := f.count(); got != 0 {
		t.Fatalf("got %d requests, want none", got)
	}
}

// A manga marked as reading again on AniList keeps that mark while the
// progress moves.
func TestSyncMangaKeepsTheRereadingMark(t *testing.T) {
	lists := newMangaLists(t, `{"chapters":null,"mediaListEntry":{"progress":3,"status":"REPEATING"}}`, `{}`)
	if err := lists.accounts(t).SyncManga(context.Background(), "anilist", "", 30013, 4); err != nil {
		t.Fatal(err)
	}
	sameLines(t, lists.writes(), []string{"anilist 30013 progress=4 status=REPEATING"})
}
