package providers

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/henriqqw/animecaos/internal/domain"
	"github.com/henriqqw/animecaos/internal/netx"
)

func fhdFixture(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", "animesfhd", name+".json"))
	if err != nil {
		t.Fatal(err)
	}
	if !json.Valid(b) {
		t.Fatalf("invalid JSON or BOM in fixture %s", name)
	}
	return b
}

func fhdServer(t *testing.T, handler http.HandlerFunc) string {
	t.Helper()
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.Header.Get("Referer") != "https://animesfhd.net/" || !strings.Contains(r.Header.Get("User-Agent"), "AnimeCaos/") {
			t.Errorf("missing GET, Referer or app User-Agent: %s %v", r.Method, r.Header)
		}
		handler(w, r)
	}))
	t.Cleanup(s.Close)
	return s.URL
}

func TestAnimesFHDSearchOneRequest(t *testing.T) {
	for _, tc := range []struct {
		name, query, fixture string
		page, count          int
		hasNext              bool
	}{
		{"query", "  ação & frieren  ", "busca-frieren", 0, 1, false},
		{"popular", "  ", "populares", 2, 5, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fixture := fhdFixture(t, tc.fixture)
			var calls atomic.Int32
			base := fhdServer(t, func(w http.ResponseWriter, r *http.Request) {
				calls.Add(1)
				q := r.URL.Query()
				if r.URL.Path != "/api/series" || q.Get("pagination") != "1" || q.Get("per_page") != "24" || q.Get("page") != fmt.Sprint(max(1, tc.page)) || q.Get("q") != strings.TrimSpace(tc.query) {
					t.Errorf("unexpected search request %s", r.URL)
				}
				if strings.TrimSpace(tc.query) == "" && q.Get("sort") != "popular" {
					t.Error("empty search must request popular titles")
				}
				w.Write(fixture)
			})
			p := NewAnimesFHD(netx.New())
			p.Base = base
			result, err := p.Search(context.Background(), tc.query, tc.page)
			if err != nil || len(result.Items) != tc.count || result.HasNext != tc.hasNext || result.Page != max(1, tc.page) || calls.Load() != 1 {
				t.Fatalf("search: %+v, calls=%d, error=%v", result, calls.Load(), err)
			}
			if p.Name() != "animesfhd" || result.Items[0].Provider != p.Name() {
				t.Fatal("unstable provider identity")
			}
			if tc.name == "query" {
				a := result.Items[0]
				if a.ID != "2751618645542326" || a.Title != "Sousou no Frieren" || len(a.Titles) != 3 || a.Year != 2023 || a.EpisodeCount != 38 || a.URL != base+"/serie/"+a.ID || a.Cover == "" || a.Banner == "" || !strings.Contains(a.Audio, "dublado") || !strings.Contains(a.Audio, "legendado") {
					t.Fatalf("metadata lost: %+v", a)
				}
			}
		})
	}
}

func TestAnimesFHDRealDetailsAndSources(t *testing.T) {
	for _, tc := range []struct {
		series, episode, details, sources, format, route string
		count                                            int
	}{
		{"1709160706373932", "22882", "serie-1709160706373932", "episodio-22882", "TV", "/api/v/s6?source=2016384480747057&playlist=.m3u8", 6},
		{"2110072639862535", "1049086484300956", "serie-filme-2110072639862535", "episodio-filme-1049086484300956", "MOVIE", "/api/v/s4?source=2591675809550102&playlist=.m3u8", 1},
	} {
		t.Run(tc.format, func(t *testing.T) {
			details, sources := fhdFixture(t, tc.details), fhdFixture(t, tc.sources)
			base := fhdServer(t, func(w http.ResponseWriter, r *http.Request) {
				switch r.URL.Path {
				case "/api/series/" + tc.series:
					if r.URL.Query().Get("page") != "1" || r.URL.Query().Get("per_page") != "200" {
						t.Errorf("episode pagination: %s", r.URL)
					}
					w.Write(details)
				case "/api/episodes/" + tc.episode:
					w.Write(sources)
				case "/api/v/s4":
					if r.URL.Query().Get("subtitle") != "1" {
						t.Errorf("stream probed instead of subtitle: %s", r.URL)
					}
					w.WriteHeader(http.StatusNotFound)
					fmt.Fprint(w, `{"error":"Legenda indisponível para esta fonte."}`)
				default:
					t.Errorf("unexpected request %s", r.URL)
					http.NotFound(w, r)
				}
			})
			p := NewAnimesFHD(netx.New())
			p.Base = base
			d, err := p.Details(context.Background(), domain.Anime{ID: tc.series})
			if err != nil || len(d.Episodes) != tc.count || d.Anime.EpisodeCount != tc.count || d.Anime.Format != tc.format || d.Anime.MALID != 0 {
				t.Fatalf("details: %+v %v", d, err)
			}
			ep := d.Episodes[0]
			if ep.ID != tc.episode || ep.Number != 1 || ep.Season != 1 || ep.Audio != "legendado" || ep.AnimeID != tc.series || ep.URL != base+"/episod/"+tc.episode {
				t.Fatalf("episode identity: %+v", ep)
			}
			streams, err := p.Resolve(context.Background(), ep)
			if err != nil || len(streams) != 1 || streams[0].Kind != "hls" || streams[0].URL != base+tc.route || streams[0].Audio != "legendado" || streams[0].Headers["Referer"] != "https://animesfhd.net/" || streams[0].Headers["User-Agent"] != "" {
				t.Fatalf("streams: %+v %v", streams, err)
			}
		})
	}
}

func TestAnimesFHDVersionsAndPagination(t *testing.T) {
	var calls atomic.Int32
	base := fhdServer(t, func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		switch r.URL.Path + "?page=" + r.URL.Query().Get("page") {
		case "/api/series/10?page=1":
			fmt.Fprint(w, `{"series":{"id":10,"title":"Obra","category":"legendado"},"seo":{"season":1},"versions":[{"series_id":10,"season":1,"audio":"legendado"},{"series_id":20,"series_ids":[20,21],"season":2,"audio":"dublado"},{"series_id":20,"season":2,"audio":"dublado"}],"episodes":[{"id":102,"episode_number":2}],"has_more":true,"related":[{"id":999}]}`)
		case "/api/series/10?page=2":
			fmt.Fprint(w, `{"series":{"id":10,"title":"Obra"},"episodes":[{"id":101,"episode_number":1},{"id":102,"episode_number":2}],"has_more":false}`)
		case "/api/series/20?page=1":
			fmt.Fprint(w, `{"series":{"id":20,"title":"Obra T2"},"episodes":[{"id":201,"episode_number":1},{"id":202,"episode_number":1.5},{"id":203,"episode_number":2}],"versions":[{"series_id":999,"season":9}]}`)
		case "/api/episodes/201?page=":
			fmt.Fprint(w, `{"episode":{"id":201,"series_id":21,"episode_number":1},"versions":[{"series_id":21,"series_ids":[20,21],"season":2,"audio":"dublado"}],"sources":[{"url":"/api/v/s6?source=1&playlist=.m3u8","native_video":true,"audio":"dublado"}]}`)
		default:
			t.Errorf("unexpected version request %s", r.URL)
			http.NotFound(w, r)
		}
	})
	p := NewAnimesFHD(netx.New())
	p.Base = base
	d, err := p.Details(context.Background(), domain.Anime{ID: "10"})
	if err != nil || len(d.Episodes) != 5 || calls.Load() != 3 {
		t.Fatalf("versions: %+v calls=%d error=%v", d, calls.Load(), err)
	}
	for i, id := range []string{"101", "102", "201", "202", "203"} {
		if d.Episodes[i].ID != id {
			t.Fatalf("order or identity lost: %+v", d.Episodes)
		}
	}
	if d.Episodes[2].AnimeID != "20" || d.Episodes[2].Season != 2 || d.Episodes[2].Audio != "dublado" || d.Episodes[3].Number != 1.5 || d.Episodes[4].AnimeID != "20" {
		t.Fatalf("season/audio/number lost: %+v", d.Episodes)
	}
	streams, err := p.Resolve(context.Background(), d.Episodes[2])
	if err != nil || len(streams) != 1 || calls.Load() != 4 {
		t.Fatalf("episode owned by a confirmed copy: %+v %v", streams, err)
	}
}

func TestAnimesFHDAudioVariantsDoNotRepeatEpisodes(t *testing.T) {
	base := fhdServer(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/series/10":
			fmt.Fprint(w, `{"series":{"id":10,"title":"Obra"},"versions":[{"series_id":10,"season":1,"audio":"legendado"},{"series_id":20,"season":1,"audio":"dublado"}],"episodes":[{"id":101,"episode_number":1},{"id":102,"episode_number":2}]}`)
		case "/api/series/20":
			fmt.Fprint(w, `{"series":{"id":20,"title":"Obra Dublado"},"episodes":[{"id":201,"episode_number":1}]}`)
		case "/api/episodes/101":
			fmt.Fprint(w, `{"episode":{"id":101,"series_id":10,"episode_number":1},"versions":[{"series_id":10,"season":1,"part":0,"audio":"legendado","episode_id":101},{"series_id":20,"season":1,"part":0,"audio":"dublado","episode_id":201},{"series_id":30,"season":2,"audio":"dublado","episode_id":301},{"series_id":40,"season":1,"part":2,"audio":"dublado","episode_id":401}],"sources":[{"url":"/leg.m3u8","native_video":true,"audio":"legendado"}]}`)
		case "/api/episodes/201":
			fmt.Fprint(w, `{"episode":{"id":201,"series_id":20,"episode_number":1},"sources":[{"url":"/dub.m3u8","native_video":true,"audio":"dublado"}]}`)
		default:
			t.Errorf("unrelated season/part requested: %s", r.URL)
			http.NotFound(w, r)
		}
	})
	p := NewAnimesFHD(netx.New())
	p.Base = base
	d, err := p.Details(context.Background(), domain.Anime{ID: "10"})
	if err != nil || len(d.Episodes) != 2 || d.Anime.EpisodeCount != 2 || d.Episodes[0].ID != "101" || d.Episodes[1].ID != "102" {
		t.Fatalf("autoplay would repeat an audio variant: %+v %v", d, err)
	}
	streams, err := p.Resolve(context.Background(), d.Episodes[0])
	if err != nil || len(streams) != 2 || streams[0].Audio != "legendado" || streams[1].Audio != "dublado" {
		t.Fatalf("audio options lost: %+v %v", streams, err)
	}
}

func TestAnimesFHDDoesNotInferEpisodeIdentity(t *testing.T) {
	base := fhdServer(t, func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"series":{"id":10,"title":"Obra"},"episodes":[{"id":1,"title":"Final"},{"id":2,"episode_number":0}]}`)
	})
	p := NewAnimesFHD(netx.New())
	p.Base = base
	d, err := p.Details(context.Background(), domain.Anime{ID: "10"})
	if err != nil || len(d.Episodes) != 2 {
		t.Fatalf("details: %+v %v", d, err)
	}
	for _, ep := range d.Episodes {
		if ep.Number != 0 || ep.Season != 0 || ep.Audio != "" {
			t.Fatalf("invented episode metadata: %+v", ep)
		}
	}
}

func TestAnimesFHDSkipsOverlappingPart(t *testing.T) {
	base := fhdServer(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/series/10":
			fmt.Fprint(w, `{"series":{"id":10,"title":"Obra"},"versions":[{"series_id":10,"season":1,"part":1},{"series_id":20,"season":1,"part":2},{"series_id":30,"season":2}],"episodes":[{"id":101,"episode_number":1}]}`)
		case "/api/series/20":
			fmt.Fprint(w, `{"series":{"id":20,"title":"Obra Parte 2"},"episodes":[{"id":201,"episode_number":1},{"id":202,"episode_number":2}]}`)
		default:
			fmt.Fprint(w, `{"series":{"id":30,"title":"Obra T2"},"episodes":[{"id":301,"episode_number":1}]}`)
		}
	})
	p := NewAnimesFHD(netx.New())
	p.Base = base
	d, err := p.Details(context.Background(), domain.Anime{ID: "10"})
	if err != nil || len(d.Episodes) != 2 || d.Episodes[0].ID != "101" || d.Episodes[1].ID != "301" {
		t.Fatalf("an overlapping part must be dropped as a whole without hiding other versions: %+v %v", d.Episodes, err)
	}
}

func TestAnimesFHDSkipsAmbiguousVersion(t *testing.T) {
	base := fhdServer(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/series/10":
			fmt.Fprint(w, `{"series":{"id":10,"title":"Obra","category":"legendado"},"seo":{"season":3},"versions":[{"series_id":10,"season":1,"audio":"legendado"},{"series_id":10,"season":2,"audio":"legendado"},{"series_id":20,"season":2,"audio":"dublado"},{"series_id":20,"season":3,"audio":"dublado"},{"series_id":30,"season":4,"audio":"legendado"}],"episodes":[{"id":101,"episode_number":1}]}`)
		case "/api/series/30":
			fmt.Fprint(w, `{"series":{"id":30,"title":"Obra T4"},"episodes":[{"id":301,"episode_number":1}]}`)
		default:
			t.Errorf("ambiguous version requested: %s", r.URL)
			http.NotFound(w, r)
		}
	})
	p := NewAnimesFHD(netx.New())
	p.Base = base
	d, err := p.Details(context.Background(), domain.Anime{ID: "10"})
	if err != nil || len(d.Episodes) != 2 {
		t.Fatalf("ambiguous versions must not hide the work: %+v %v", d, err)
	}
	selected, other := d.Episodes[0], d.Episodes[1]
	if d.Anime.Season != 3 || selected.ID != "101" || selected.Season != 3 || selected.Audio != "legendado" || other.ID != "301" || other.Season != 4 {
		t.Fatalf("selected work must fall back to its SEO season and category: %+v", d.Episodes)
	}
}

func TestAnimesFHDFetchesVersionsConcurrently(t *testing.T) {
	var mu sync.Mutex
	inFlight, peak := 0, 0
	overlap := make(chan struct{})
	var once sync.Once
	versions := []string{}
	for season := 2; season <= 7; season++ {
		versions = append(versions, fmt.Sprintf(`{"series_id":%d,"season":%d,"audio":"legendado"}`, season*10, season))
	}
	base := fhdServer(t, func(w http.ResponseWriter, r *http.Request) {
		id := strings.TrimPrefix(r.URL.Path, "/api/series/")
		if id == "10" {
			fmt.Fprintf(w, `{"series":{"id":10,"title":"Obra"},"versions":[{"series_id":10,"season":1,"audio":"legendado"},%s],"episodes":[{"id":101,"episode_number":1}]}`, strings.Join(versions, ","))
			return
		}
		mu.Lock()
		inFlight++
		peak = max(peak, inFlight)
		current := inFlight
		mu.Unlock()
		defer func() {
			mu.Lock()
			inFlight--
			mu.Unlock()
		}()
		if current >= 2 {
			once.Do(func() { close(overlap) })
		}
		select {
		case <-overlap:
		case <-time.After(2 * time.Second):
		}
		fmt.Fprintf(w, `{"series":{"id":%s,"title":"Obra %s"},"episodes":[{"id":%s1,"episode_number":1}]}`, id, id, id)
	})
	p := NewAnimesFHD(netx.New())
	p.Base = base
	d, err := p.Details(context.Background(), domain.Anime{ID: "10"})
	if err != nil || len(d.Episodes) != 7 {
		t.Fatalf("versions: %+v %v", d.Episodes, err)
	}
	for i, ep := range d.Episodes {
		if ep.Season != i+1 {
			t.Fatalf("version order lost: %+v", d.Episodes)
		}
	}
	mu.Lock()
	defer mu.Unlock()
	if peak < 2 || peak > fhdVersionWorkers {
		t.Fatalf("concurrent version requests = %d, want 2..%d", peak, fhdVersionWorkers)
	}
}

func TestAnimesFHDVersionFailureStopsSiblings(t *testing.T) {
	base := fhdServer(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/series/10":
			fmt.Fprint(w, `{"series":{"id":10,"title":"Obra"},"versions":[{"series_id":20,"season":2},{"series_id":30,"season":3}],"episodes":[{"id":101,"episode_number":1}]}`)
		case "/api/series/20":
			select {
			case <-r.Context().Done():
			case <-time.After(5 * time.Second):
			}
		case "/api/series/30":
			// Another work behind the declared ID is fatal, unlike a removed version.
			fmt.Fprint(w, `{"series":{"id":31,"title":"Outra obra"},"episodes":[{"id":311,"episode_number":1}]}`)
		default:
			http.NotFound(w, r)
		}
	})
	p := NewAnimesFHD(netx.New())
	p.Base = base
	started := time.Now()
	_, err := p.Details(context.Background(), domain.Anime{ID: "10"})
	if err == nil || !strings.Contains(err.Error(), "identidade da obra não confirmada") {
		t.Fatalf("root cause hidden by sibling cancellation: %v", err)
	}
	if elapsed := time.Since(started); elapsed > 2*time.Second {
		t.Fatalf("pending version request was not cancelled: %s", elapsed)
	}
}

func TestAnimesFHDDropsRemovedSecondaryVersion(t *testing.T) {
	base := fhdServer(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/series/10":
			fmt.Fprint(w, `{"series":{"id":10,"title":"Obra"},"versions":[{"series_id":10,"season":1,"audio":"legendado"},{"series_id":20,"season":1,"audio":"dublado"},{"series_id":30,"season":2,"audio":"legendado"}],"episodes":[{"id":101,"episode_number":1}]}`)
		case "/api/series/30":
			fmt.Fprint(w, `{"series":{"id":30,"title":"Obra T2"},"episodes":[{"id":301,"episode_number":1}]}`)
		default:
			http.NotFound(w, r)
		}
	})
	p := NewAnimesFHD(netx.New())
	p.Base = base
	d, err := p.Details(context.Background(), domain.Anime{ID: "10"})
	if err != nil || len(d.Episodes) != 2 {
		t.Fatalf("a removed dub version must not hide the work: %+v %v", d.Episodes, err)
	}
	if d.Episodes[0].ID != "101" || d.Episodes[0].Season != 1 || d.Episodes[0].Audio != "legendado" || d.Episodes[1].ID != "301" || d.Episodes[1].Season != 2 {
		t.Fatalf("remaining versions changed: %+v", d.Episodes)
	}
}

func TestAnimesFHDVersionWithoutSeasonKeepsPageSeason(t *testing.T) {
	base := fhdServer(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/series/10":
			fmt.Fprint(w, `{"series":{"id":10,"title":"Obra"},"seo":{"season":2},"versions":[{"series_id":10,"season":null,"audio":"legendado"},{"series_id":20,"season":null,"audio":"dublado"}],"episodes":[{"id":101,"episode_number":1}]}`)
		case "/api/series/20":
			fmt.Fprint(w, `{"series":{"id":20,"title":"Obra dublada"},"seo":{"season":2},"episodes":[{"id":201,"episode_number":1}]}`)
		default:
			http.NotFound(w, r)
		}
	})
	p := NewAnimesFHD(netx.New())
	p.Base = base
	d, err := p.Details(context.Background(), domain.Anime{ID: "10"})
	if err != nil || len(d.Episodes) != 1 {
		t.Fatalf("audio versions without season must still merge: %+v %v", d.Episodes, err)
	}
	if ep := d.Episodes[0]; ep.Season != 2 || ep.Audio != "legendado & dublado" || d.Anime.Season != 2 {
		t.Fatalf("a null version season replaced the page season: %+v (anime season %d)", ep, d.Anime.Season)
	}
}

func TestAnimesFHDFormatUsesAniListConvention(t *testing.T) {
	p := NewAnimesFHD(netx.New())
	if movie := p.model(fhdSeries{ID: "1", Title: "Filme", Category: "filme"}); movie.Format != "MOVIE" {
		t.Fatalf("movie format = %q", movie.Format)
	}
	if series := p.model(fhdSeries{ID: "2", Title: "Série", Category: "legendado"}); series.Format != "" {
		t.Fatalf("series format = %q", series.Format)
	}
}

func TestAnimesFHDAlternateAudioFailureKeepsPrimary(t *testing.T) {
	for _, alternate := range []string{
		`{"episode":{"id":201,"series_id":20,"episode_number":2},"sources":[{"url":"/wrong.m3u8","native_video":true}]}`,
		`{"episode":{"id":201,"series_id":99,"episode_number":1},"sources":[{"url":"/wrong.m3u8","native_video":true}]}`,
		`{"episode":{"id":999,"series_id":20,"episode_number":1},"sources":[{"url":"/wrong.m3u8","native_video":true}]}`,
		`unavailable`,
	} {
		t.Run(alternate, func(t *testing.T) {
			base := fhdServer(t, func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/api/episodes/101" {
					fmt.Fprint(w, `{"episode":{"id":101,"series_id":10,"episode_number":1},"versions":[{"series_id":10,"season":1,"audio":"legendado","episode_id":101},{"series_id":20,"season":1,"audio":"dublado","episode_id":201}],"sources":[{"url":"/leg.m3u8","native_video":true}]}`)
				} else if alternate == "unavailable" {
					http.NotFound(w, r)
				} else {
					fmt.Fprint(w, alternate)
				}
			})
			p := NewAnimesFHD(netx.New())
			p.Base = base
			streams, err := p.Resolve(context.Background(), domain.Episode{ID: "101", AnimeID: "10", Number: 1})
			if err != nil || len(streams) != 1 || streams[0].Audio != "legendado" || streams[0].URL != base+"/leg.m3u8" {
				t.Fatalf("wrong alternate accepted or primary hidden: %+v %v", streams, err)
			}
		})
	}
}

func TestAnimesFHDResolveIgnoresAudioFromAnotherSeason(t *testing.T) {
	for name, versions := range map[string]string{
		"owner declared in two seasons": `{"series_id":10,"season":1,"audio":"legendado","episode_id":101},{"series_id":10,"season":2,"audio":"legendado","episode_id":101},{"series_id":30,"season":2,"audio":"dublado","episode_id":301}`,
		"owner in another season":       `{"series_id":10,"season":2,"audio":"legendado","episode_id":101},{"series_id":30,"season":2,"audio":"dublado","episode_id":301}`,
	} {
		t.Run(name, func(t *testing.T) {
			base := fhdServer(t, func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/api/episodes/101" {
					fmt.Fprint(w, `{"episode":{"id":101,"series_id":10,"episode_number":1},"versions":[`+versions+`],"sources":[{"url":"/s1e1.m3u8","native_video":true}]}`)
					return
				}
				t.Errorf("audio from another season requested: %s", r.URL)
				http.NotFound(w, r)
			})
			p := NewAnimesFHD(netx.New())
			p.Base = base
			streams, err := p.Resolve(context.Background(), domain.Episode{ID: "101", AnimeID: "10", Number: 1, Season: 1, Audio: "legendado"})
			if err != nil || len(streams) != 1 || streams[0].URL != base+"/s1e1.m3u8" || streams[0].Audio != "legendado" {
				t.Fatalf("Resolve offered another season or mislabeled the source: %+v %v", streams, err)
			}
		})
	}
}

func TestAnimesFHDSkipsSourceWhenSubtitleCheckFails(t *testing.T) {
	base := fhdServer(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/episodes/1":
			fmt.Fprint(w, `{"episode":{"id":1,"series_id":10},"sources":[`+
				`{"url":"/unknown.m3u8","native_video":true,"audio":"legendado","subtitle_url":"/sub/forbidden"},`+
				`{"url":"/hard.m3u8","native_video":true,"audio":"legendado","subtitle_url":"/sub/missing"}]}`)
		case "/api/episodes/2":
			fmt.Fprint(w, `{"episode":{"id":2,"series_id":10},"sources":[{"url":"/unknown.m3u8","native_video":true,"audio":"legendado","subtitle_url":"/sub/forbidden"}]}`)
		case "/sub/forbidden":
			w.WriteHeader(http.StatusForbidden)
		case "/sub/missing":
			http.NotFound(w, r)
		default:
			t.Errorf("unexpected request %s", r.URL)
			http.NotFound(w, r)
		}
	})
	p := NewAnimesFHD(netx.New())
	p.Base = base
	streams, err := p.Resolve(context.Background(), domain.Episode{ID: "1", AnimeID: "10"})
	if err != nil || len(streams) != 1 || streams[0].URL != base+"/hard.m3u8" {
		t.Fatalf("a source whose subtitle could not be checked must not be offered: %+v %v", streams, err)
	}
	_, err = p.Resolve(context.Background(), domain.Episode{ID: "2", AnimeID: "10"})
	if err == nil || !strings.Contains(err.Error(), "conferir a legenda") {
		t.Fatalf("an episode left only with unchecked sources must say why: %v", err)
	}
}

func TestAnimesFHDNativeFilteringAndRedirects(t *testing.T) {
	base := fhdServer(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/episodes/1":
			fmt.Fprint(w, `{"episode":{"id":1,"series_id":10},"sources":[{"url":"/embed","kind":"embed","native_video":true},{"url":"/not-native","kind":"file"},{"url":"javascript:alert(1)","native_video":true},{"url":"/hls","media_kind":"s6","native_video":true,"audio":"legendado"},{"url":"/hls","media_kind":"s6","native_video":true,"audio":"legendado"},{"url":"/api/v/s5?source=1","native_video":true,"audio":"dublado"},{"url":"/api/v/s5?source=2","native_video":true,"audio":"legendado"},{"url":"/dead","native_video":true}]}`)
		case "/api/v/s5":
			http.Redirect(w, r, "/media/"+r.URL.Query().Get("source"), http.StatusTemporaryRedirect)
		case "/media/1":
			if r.Header.Get("Range") == "" {
				t.Error("media probe must use Range")
			}
			w.Header().Set("Content-Type", "video/mp4")
			fmt.Fprint(w, "\x00\x00\x00\x18ftypisom")
		case "/media/2":
			w.Header().Set("Content-Type", "application/octet-stream")
			fmt.Fprint(w, "#EXTM3U\n#EXTINF:10,\nsegment.ts\n")
		case "/dead":
			http.NotFound(w, r)
		default:
			t.Errorf("embed, known HLS or invalid URL fetched: %s", r.URL)
			http.NotFound(w, r)
		}
	})
	p := NewAnimesFHD(netx.New())
	p.Base = base
	streams, err := p.Resolve(context.Background(), domain.Episode{ID: "1", AnimeID: "10"})
	if err != nil || len(streams) != 3 || streams[0].Kind != "hls" || streams[1].Kind != "file" || streams[2].Kind != "hls" || streams[1].Audio != "dublado" || streams[1].URL != base+"/api/v/s5?source=1" {
		t.Fatalf("native streams/redirects: %+v %v", streams, err)
	}
}

func TestAnimesFHDSkipsSourcesNeedingExternalSubtitles(t *testing.T) {
	base := fhdServer(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/episodes/1":
			fmt.Fprint(w, `{"episode":{"id":1,"series_id":10},"sources":[`+
				`{"url":"/vtt.m3u8","native_video":true,"audio":"legendado","subtitle_url":"/sub/vtt"},`+
				`{"url":"/ass.m3u8","native_video":true,"audio":"legendado","subtitle_url":"/sub/ass"},`+
				`{"url":"/srt.m3u8","native_video":true,"audio":"legendado","subtitle_url":"/sub/srt"},`+
				`{"url":"/hard.m3u8","native_video":true,"audio":"legendado","subtitle_url":"/sub/missing"},`+
				`{"url":"/dub.m3u8","native_video":true,"audio":"dublado","subtitle_url":"/sub/dub"}]}`)
		case "/api/episodes/2":
			fmt.Fprint(w, `{"episode":{"id":2,"series_id":10},"sources":[{"url":"/vtt.m3u8","native_video":true,"audio":"legendado","subtitle_url":"/sub/vtt"}]}`)
		case "/sub/vtt":
			fmt.Fprint(w, "WEBVTT\n\n00:00.000 --> 00:01.000\nOi\n")
		case "/sub/ass":
			fmt.Fprint(w, string(rune(0xFEFF))+"[Script Info]\nTitle: teste\n")
		case "/sub/srt":
			fmt.Fprint(w, "1\r\n00:00:01,000 --> 00:00:02,000\r\nOi\r\n")
		case "/sub/missing":
			w.WriteHeader(http.StatusNotFound)
			fmt.Fprint(w, `{"error":"Legenda indisponível para esta fonte."}`)
		default:
			t.Errorf("unexpected request %s", r.URL)
			http.NotFound(w, r)
		}
	})
	p := NewAnimesFHD(netx.New())
	p.Base = base
	streams, err := p.Resolve(context.Background(), domain.Episode{ID: "1", AnimeID: "10"})
	if err != nil || len(streams) != 2 || streams[0].URL != base+"/hard.m3u8" || streams[1].URL != base+"/dub.m3u8" {
		t.Fatalf("subbed sources served with an external subtitle file must be skipped: %+v %v", streams, err)
	}
	_, err = p.Resolve(context.Background(), domain.Episode{ID: "2", AnimeID: "10"})
	if err == nil || !strings.Contains(err.Error(), "legenda externa") {
		t.Fatalf("an episode left only with external-subtitle sources must say why: %v", err)
	}
}

func TestAnimesFHDFailures(t *testing.T) {
	for _, tc := range []struct {
		name, operation, body string
		status                int
	}{
		{"http search", "search", `{}`, 403},
		{"invalid JSON", "search", `<html>error</html>`, 200},
		{"missing search envelope", "search", `{}`, 200},
		{"missing series", "details", `{}`, 200},
		{"wrong series", "details", `{"series":{"id":11,"title":"Outra"}}`, 200},
		{"stalled pagination", "details", `{"series":{"id":10,"title":"Obra"},"episodes":[{"id":1,"episode_number":1}],"has_more":true}`, 200},
		{"wrong episode", "resolve", `{"episode":{"id":2},"sources":[]}`, 200},
		{"wrong parent", "resolve", `{"episode":{"id":1,"series_id":11},"sources":[]}`, 200},
		{"missing owner", "resolve", `{"episode":{"id":1},"versions":[{"series_ids":[10]}],"sources":[{"url":"/video.m3u8","native_video":true}]}`, 200},
		{"unavailable", "resolve", `{"episode":{"id":1,"series_id":10},"sources":[{"kind":"embed","url":"/embed","native_video":true}]}`, 200},
	} {
		t.Run(tc.name, func(t *testing.T) {
			base := fhdServer(t, func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tc.status)
				fmt.Fprint(w, tc.body)
			})
			p := NewAnimesFHD(netx.New())
			p.Base = base
			var err error
			switch tc.operation {
			case "search":
				_, err = p.Search(context.Background(), "test", 1)
			case "details":
				_, err = p.Details(context.Background(), domain.Anime{ID: "10"})
			case "resolve":
				_, err = p.Resolve(context.Background(), domain.Episode{ID: "1", AnimeID: "10"})
			}
			if err == nil {
				t.Fatal("expected source error")
			}
		})
	}
}

func TestAnimesFHDCancellationAndRecovery(t *testing.T) {
	base := fhdServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("q") == "fast" {
			fmt.Fprint(w, `{"series":[],"has_more":false}`)
			return
		}
		<-r.Context().Done()
	})
	p := NewAnimesFHD(netx.New())
	p.Base = base
	for _, operation := range []string{"search", "details", "resolve"} {
		t.Run(operation, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
			defer cancel()
			var err error
			switch operation {
			case "search":
				_, err = p.Search(ctx, "slow", 1)
			case "details":
				_, err = p.Details(ctx, domain.Anime{ID: "10"})
			case "resolve":
				_, err = p.Resolve(ctx, domain.Episode{ID: "1"})
			}
			if !errors.Is(err, context.DeadlineExceeded) {
				t.Fatalf("cancellation not propagated: %v", err)
			}
		})
	}
	r, err := p.Search(context.Background(), "fast", 1)
	if err != nil || len(r.Items) != 0 || r.HasNext {
		t.Fatalf("recovery: %+v %v", r, err)
	}
}

func TestLiveAnimesFHD(t *testing.T) {
	if os.Getenv("ANIMECAOS_LIVE") != "1" {
		t.Skip("set ANIMECAOS_LIVE=1 for real source checks")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	p := NewAnimesFHD(netx.New())
	r, err := p.Search(ctx, "frieren", 1)
	if err != nil || len(r.Items) == 0 {
		t.Fatalf("search: %v", err)
	}
	d, err := p.Details(ctx, r.Items[0])
	if err != nil || len(d.Episodes) == 0 {
		t.Fatalf("details: %v", err)
	}
	streams, err := p.Resolve(ctx, d.Episodes[0])
	if err != nil || len(streams) == 0 {
		t.Fatalf("resolve: %v", err)
	}
	t.Logf("%d episodes, %d native streams; playback requires separate validation", len(d.Episodes), len(streams))
}
