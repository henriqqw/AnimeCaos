package app

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/henriqqw/animecaos/internal/domain"
	"github.com/henriqqw/animecaos/internal/integrations"
)

// listMedia is AniList media as the list import reads it.
func listMedia(id, mal int, title string, adult bool) string {
	b, _ := json.Marshal(map[string]any{"id": id, "idMal": mal, "title": map[string]string{"romaji": title}, "episodes": 12, "isAdult": adult})
	return string(b)
}

// Minha Lista already has Frieren as an AniList item, Fullmetal Alchemist:
// Brotherhood as a source item with its AniList ID and One Piece as a source
// item with only its MyAnimeList ID, and Death Note as a source item without
// any ID, known by its title. The AniList list has those four, an
// adult title and Dandadan: only Dandadan goes in, once.
func TestImportListAddsOnlyWhatIsMissing(t *testing.T) {
	var entries []string
	for _, m := range []string{
		listMedia(154587, 52991, "Sousou no Frieren", false),
		listMedia(5114, 5114, "Hagane no Renkinjutsushi: FULLMETAL ALCHEMIST", false),
		listMedia(21, 21, "ONE PIECE", false),
		listMedia(7001, 7002, "Adult title", true),
		listMedia(171018, 57334, "Dandadan", false),
		listMedia(1535, 1535, "DEATH NOTE", false),
	} {
		entries = append(entries, `{"media":`+m+`}`)
	}
	anilist := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Query string `json:"query"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("decode GraphQL request: %v", err)
		}
		switch {
		case strings.Contains(body.Query, "Viewer"):
			io.WriteString(w, `{"data":{"Viewer":{"id":4242}}}`)
		case strings.Contains(body.Query, "MediaListCollection"):
			io.WriteString(w, `{"data":{"MediaListCollection":{"hasNextChunk":false,"lists":[{"entries":[`+strings.Join(entries, ",")+`]}]}}}`)
		default:
			t.Errorf("unexpected AniList query: %s", body.Query)
			http.Error(w, "unexpected query", http.StatusBadRequest)
		}
	}))
	t.Cleanup(anilist.Close)
	s, err := New(context.Background(), t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.Close)
	s.metadata.URL = anilist.URL
	s.metadata.Gate.Interval = 0
	s.accounts = integrations.NewAccountsWithCredentials(s.db, s.metadata, tokenVault{"oauth:anilist": `{"accessToken":"ani-token"}`})
	s.tracker.Accounts = s.accounts
	for _, a := range []domain.Anime{
		{ID: "154587", Provider: "anilist", Title: "Sousou no Frieren", AniListID: 154587, MALID: 52991},
		{ID: "fmab", Provider: "animefire", Title: "Fullmetal Alchemist: Brotherhood", AniListID: 5114},
		{ID: "one-piece", Provider: "animesonlinecc", Title: "One Piece", MALID: 21},
		{ID: "death-note", Provider: "animefire", Title: "Death Note"},
	} {
		if err := s.Favorite(a, true); err != nil {
			t.Fatal(err)
		}
	}

	if _, err := s.ImportList("import", "mal"); err == nil || !strings.Contains(err.Error(), "conta não conectada") {
		t.Fatalf("import without a MyAnimeList account: %v", err)
	}
	first, err := s.ImportList("import", "anilist")
	if err != nil {
		t.Fatal(err)
	}
	if first.Provider != "anilist" || first.Added != 1 || first.Existing != 4 || first.Adult != 1 || first.Unmatched == nil || len(first.Unmatched) != 0 {
		t.Fatalf("first import = %+v, want 1 added, 4 existing, 1 adult and an empty unmatched list", first)
	}
	library, err := s.Library()
	if err != nil {
		t.Fatal(err)
	}
	var dandadan *domain.Anime
	for i := range library {
		if library[i].Key() == "anilist:171018" {
			dandadan = &library[i]
		}
	}
	if len(library) != 5 || dandadan == nil || dandadan.Title != "Dandadan" || dandadan.AniListID != 171018 || dandadan.MALID != 57334 {
		t.Fatalf("Minha Lista after the import: %+v", library)
	}

	second, err := s.ImportList("import", "anilist")
	if err != nil {
		t.Fatal(err)
	}
	if second.Added != 0 || second.Existing != 5 {
		t.Fatalf("second import = %+v, want nothing added and 5 existing", second)
	}
	if library, _ = s.Library(); len(library) != 5 {
		t.Fatalf("Minha Lista after the second import has %d anime", len(library))
	}
}
