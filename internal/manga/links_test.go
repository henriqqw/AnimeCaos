package manga

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/henriqqw/animecaos/internal/netx"
)

// The links of real manga on 14/12/2026 held the IDs as strings, an empty
// object when MangaDex had no link, and links to other sites only.
func TestTrackerLinksReadsAniListAndMyAnimeListIDs(t *testing.T) {
	links := map[string]string{
		"one-piece":  `{"al":"30013","ap":"one-piece","kt":"8","mu":"pnmi1ok","mal":"13"}`,
		"doujinshi":  `{}`,
		"other-site": `{"mu":"u3sj99g"}`,
		"no-links":   `null`,
		"not-ids":    `{"al":"abc","mal":"-4"}`,
		"al-only":    `{"al":" 105398 "}`,
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("User-Agent"); got != userAgent {
			t.Errorf("User-Agent = %q", got)
		}
		value, ok := links[strings.TrimPrefix(r.URL.Path, "/manga/")]
		if !ok || r.Method != http.MethodGet {
			http.NotFound(w, r)
			return
		}
		io.WriteString(w, `{"result":"ok","response":"entity","data":{"id":"x","type":"manga","attributes":{"links":`+value+`}}}`)
	}))
	defer server.Close()
	s := New(netx.New())
	s.Base = server.URL
	s.Gate.Interval = 0

	for id, want := range map[string]Links{
		"one-piece":  {AniList: 30013, MAL: 13},
		"doujinshi":  {},
		"other-site": {},
		"no-links":   {},
		"not-ids":    {},
		"al-only":    {AniList: 105398},
	} {
		got, err := s.TrackerLinks(context.Background(), id)
		if err != nil {
			t.Fatalf("%s: %v", id, err)
		}
		if got != want {
			t.Errorf("%s: got %+v, want %+v", id, got, want)
		}
	}
	if _, err := s.TrackerLinks(context.Background(), "missing"); err == nil {
		t.Fatal("a manga that MangaDex does not have gave no error")
	}
}
