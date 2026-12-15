package integrations

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/henriqqw/animecaos/internal/domain"
	"github.com/henriqqw/animecaos/internal/netx"
	"github.com/henriqqw/animecaos/internal/store"
)

// trackerLists stands in for the AniList GraphQL endpoint (/graphql) and the
// MyAnimeList API (/v2) as the list import reads them. chunks are the
// MediaListCollection chunks AniList returns, in order; malPages the
// MyAnimeList list pages of each status; byMAL the AniList media of each
// MyAnimeList ID. Each request is kept as one line.
type trackerLists struct {
	server   *httptest.Server
	chunks   []string
	malPages map[string][]string
	byMAL    map[int]string
	mu       sync.Mutex
	lines    []string
}

func newTrackerLists(t *testing.T) *trackerLists {
	t.Helper()
	f := &trackerLists{malPages: map[string][]string{}, byMAL: map[int]string{}}
	f.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/graphql":
			var body struct {
				Query     string         `json:"query"`
				Variables map[string]any `json:"variables"`
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Errorf("decode GraphQL request: %v", err)
			}
			auth := r.Header.Get("Authorization")
			switch {
			case strings.Contains(body.Query, "Viewer"):
				f.note("anilist viewer " + auth)
				io.WriteString(w, `{"data":{"Viewer":{"id":4242}}}`)
			case strings.Contains(body.Query, "MediaListCollection"):
				chunk, _ := body.Variables["chunk"].(float64)
				f.note(fmt.Sprintf("anilist list user=%v statuses=%v chunk=%v perChunk=%v %s", body.Variables["user"], body.Variables["statuses"], chunk, body.Variables["perChunk"], auth))
				if int(chunk) < 1 || int(chunk) > len(f.chunks) {
					t.Errorf("chunk %v asked; the list has %d", chunk, len(f.chunks))
					http.Error(w, "no such chunk", http.StatusBadRequest)
					return
				}
				io.WriteString(w, `{"data":{"MediaListCollection":`+f.chunks[int(chunk)-1]+`}}`)
			case strings.Contains(body.Query, "idMal_in"):
				ids, _ := body.Variables["ids"].([]any)
				f.note(fmt.Sprintf("anilist idMal_in %d ids perPage=%v auth=%q", len(ids), body.Variables["perPage"], auth))
				var found []string
				for _, id := range ids {
					if n, ok := id.(float64); ok && f.byMAL[int(n)] != "" {
						found = append(found, f.byMAL[int(n)])
					}
				}
				io.WriteString(w, `{"data":{"Page":{"media":[`+strings.Join(found, ",")+`]}}}`)
			default:
				t.Errorf("unexpected GraphQL query: %s", body.Query)
				http.Error(w, "unexpected query", http.StatusBadRequest)
			}
		case r.Method == http.MethodGet && r.URL.Path == "/v2/users/@me/animelist":
			if got := r.Header.Get("Authorization"); got != "Bearer access-token" {
				t.Errorf("MyAnimeList authorization = %q", got)
			}
			if got := r.Header.Get("X-MAL-CLIENT-ID"); got != "public-client" {
				t.Errorf("client id header = %q", got)
			}
			q := r.URL.Query()
			f.note(fmt.Sprintf("mal list status=%s offset=%s limit=%s nsfw=%s", q.Get("status"), q.Get("offset"), q.Get("limit"), q.Get("nsfw")))
			offset, _ := strconv.Atoi(q.Get("offset"))
			pages := f.malPages[q.Get("status")]
			if page := offset / malListPage; page < len(pages) {
				io.WriteString(w, pages[page])
				return
			}
			io.WriteString(w, `{"data":[],"paging":{}}`)
		default:
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.String())
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(f.server.Close)
	return f
}

func (f *trackerLists) note(line string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.lines = append(f.lines, line)
}

func (f *trackerLists) requests() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.lines...)
}

// accounts connects the providers in tokens with test tokens that only the
// fixture accepts.
func (f *trackerLists) accounts(t *testing.T, tokens map[string]string) *Accounts {
	t.Helper()
	db, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	for provider, token := range tokens {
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

var bothTrackers = map[string]string{"anilist": "ani-token", "mal": "access-token"}

// listEntry is AniList media as the list queries return it.
func listEntry(id, mal int, title string, adult bool) string {
	return fmt.Sprintf(`{"id":%d,"idMal":%d,"title":{"romaji":%q},"synonyms":[],"coverImage":{"large":"https://img.example/%d.jpg"},"episodes":12,"format":"TV","isAdult":%t}`, id, mal, title, id, adult)
}

// malPage is a page of a MyAnimeList list; more says that another follows.
func malPage(more bool, nodes ...string) string {
	paging := `{}`
	if more {
		paging = `{"next":"https://api.myanimelist.net/v2/users/@me/animelist?offset=1000"}`
	}
	return `{"data":[` + strings.Join(nodes, ",") + `],"paging":` + paging + `}`
}

func malNode(id int, title string) string {
	return fmt.Sprintf(`{"node":{"id":%d,"title":%q,"main_picture":{"medium":"https://img.example/m.jpg"}}}`, id, title)
}

func animeKeys(items []domain.Anime) []string {
	keys := make([]string, len(items))
	for i, a := range items {
		keys[i] = a.Key()
	}
	return keys
}

// The AniList list comes in chunks of 500, with a custom list repeating an
// entry of the Watching list and an adult title among them.
func TestReadAnimeListTakesWatchingAndPlanningFromAniList(t *testing.T) {
	f := newTrackerLists(t)
	frieren := listEntry(154587, 52991, "Sousou no Frieren", false)
	f.chunks = []string{
		`{"hasNextChunk":true,"lists":[{"entries":[{"media":` + frieren + `},{"media":` + listEntry(7001, 7002, "Adult title", true) + `}]},{"entries":[{"media":` + frieren + `}]}]}`,
		`{"hasNextChunk":false,"lists":[{"entries":[{"media":` + listEntry(21, 21, "ONE PIECE", false) + `}]}]}`,
	}
	list, err := f.accounts(t, bothTrackers).ReadAnimeList(context.Background(), "anilist", "public-client")
	if err != nil {
		t.Fatal(err)
	}
	sameLines(t, animeKeys(list.Anime), []string{"anilist:154587", "anilist:21"})
	if list.Adult != 1 || len(list.Unmatched) != 0 {
		t.Fatalf("adult = %d, unmatched = %v; want 1 and none", list.Adult, list.Unmatched)
	}
	if a := list.Anime[0]; a.Title != "Sousou no Frieren" || a.AniListID != 154587 || a.MALID != 52991 || a.EpisodeCount != 12 || a.Cover != "https://img.example/154587.jpg" {
		t.Fatalf("Frieren = %+v", a)
	}
	sameLines(t, f.requests(), []string{
		"anilist viewer Bearer ani-token",
		"anilist list user=4242 statuses=[CURRENT PLANNING] chunk=1 perChunk=500 Bearer ani-token",
		"anilist list user=4242 statuses=[CURRENT PLANNING] chunk=2 perChunk=500 Bearer ani-token",
	})
}

// MyAnimeList entries become AniList media through their MyAnimeList IDs,
// 50 per request and in list order. An entry without AniList media is named,
// and an adult one is counted.
func TestReadAnimeListMatchesMyAnimeListThroughAniList(t *testing.T) {
	f := newTrackerLists(t)
	f.malPages["watching"] = []string{
		malPage(true, malNode(52991, "Sousou no Frieren"), malNode(5114, "Fullmetal Alchemist: Brotherhood")),
		malPage(false, malNode(9999001, "Sem AniList")),
	}
	var planning []string
	for i := 1; i <= 60; i++ {
		planning = append(planning, malNode(100000+i, fmt.Sprintf("Plano %d", i)))
		if i != 7 {
			f.byMAL[100000+i] = listEntry(200000+i, 100000+i, fmt.Sprintf("Plano %d", i), i == 8)
		}
	}
	f.malPages["plan_to_watch"] = []string{malPage(false, planning...)}
	f.byMAL[52991] = listEntry(154587, 52991, "Sousou no Frieren", false)
	f.byMAL[5114] = listEntry(5114, 5114, "Hagane no Renkinjutsushi: FULLMETAL ALCHEMIST", false)

	list, err := f.accounts(t, bothTrackers).ReadAnimeList(context.Background(), "mal", "public-client")
	if err != nil {
		t.Fatal(err)
	}
	keys := animeKeys(list.Anime)
	if len(keys) != 60 || keys[0] != "anilist:154587" || keys[1] != "anilist:5114" || keys[2] != "anilist:200001" || keys[59] != "anilist:200060" {
		t.Fatalf("%d anime, keys %v", len(keys), keys)
	}
	for _, key := range keys {
		if key == "anilist:200007" || key == "anilist:200008" {
			t.Fatalf("%s should be out of the list", key)
		}
	}
	sameLines(t, list.Unmatched, []string{"Sem AniList", "Plano 7"})
	if list.Adult != 1 {
		t.Fatalf("adult = %d, want 1", list.Adult)
	}
	sameLines(t, f.requests(), []string{
		"mal list status=watching offset=0 limit=1000 nsfw=true",
		"mal list status=watching offset=1000 limit=1000 nsfw=true",
		"mal list status=plan_to_watch offset=0 limit=1000 nsfw=true",
		`anilist idMal_in 50 ids perPage=50 auth=""`,
		`anilist idMal_in 13 ids perPage=50 auth=""`,
	})
}

func TestReadAnimeListNeedsAConnectedTracker(t *testing.T) {
	f := newTrackerLists(t)
	accounts := f.accounts(t, map[string]string{"anilist": "ani-token"})
	if _, err := accounts.ReadAnimeList(context.Background(), "discord", "public-client"); err == nil || !strings.Contains(err.Error(), "integração desconhecida") {
		t.Fatalf("Discord list: %v", err)
	}
	if _, err := accounts.ReadAnimeList(context.Background(), "mal", "public-client"); err == nil || !strings.Contains(err.Error(), "conta não conectada") {
		t.Fatalf("MyAnimeList without an account: %v", err)
	}
	if got := f.requests(); len(got) != 0 {
		t.Fatalf("requests without an account: %v", got)
	}
}
