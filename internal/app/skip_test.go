package app

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/henriqqw/animecaos/internal/domain"
	"github.com/henriqqw/animecaos/internal/player"
)

// frierenSkipTimes is what AniSkip answered on 14/12/2026 for Frieren (MAL
// 52991) episode 1 near 1470 seconds. The mixed opening overlaps the plain
// one and is left out.
const frierenSkipTimes = `{"found":true,"results":[` +
	`{"interval":{"startTime":43.87,"endTime":133.87},"skipType":"op","skipId":"a","episodeLength":1469.9},` +
	`{"interval":{"startTime":1378.647,"endTime":1470},"skipType":"ed","skipId":"b","episodeLength":1470.1013},` +
	`{"interval":{"startTime":58.713,"endTime":148.713},"skipType":"mixed-op","skipId":"c","episodeLength":1470}` +
	`],"message":"Successfully found skip times","statusCode":200}`

var (
	skipAnime    = domain.Anime{ID: "frieren", Provider: "animefire", Title: "Sousou no Frieren", MALID: 52991, AniListID: 154587, Season: 1}
	skipEpisode1 = domain.Episode{ID: "frieren-1", Provider: "animefire", AnimeID: "frieren", Number: 1, Season: 1}
)

// skipRecorder stands in for MPV and writes down what skipping asks of it.
type skipRecorder struct {
	mu    sync.Mutex
	calls []string
	bound chan string
}

func (r *skipRecorder) add(call string) {
	r.mu.Lock()
	r.calls = append(r.calls, call)
	r.mu.Unlock()
}

func (r *skipRecorder) BindKey(session, key, message string) error {
	r.add(fmt.Sprintf("bind %s %s %s", session, key, message))
	r.bound <- session
	return nil
}

func (r *skipRecorder) ShowText(session, text string, d time.Duration) error {
	r.add(fmt.Sprintf("text %s %q %v", session, text, d))
	return nil
}

func (r *skipRecorder) SeekTo(session string, position float64) error {
	r.add(fmt.Sprintf("seek %s %v", session, position))
	return nil
}

// take returns the calls since the last take.
func (r *skipRecorder) take() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	calls := r.calls
	r.calls = nil
	return calls
}

// answer is an AniSkip that always gives body.
func answer(body string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, body)
	}
}

// skipService is a service in mode whose AniSkip is handler and whose MPV is
// a recorder, with the count of requests to AniSkip.
func skipService(t *testing.T, mode string, handler http.HandlerFunc) (*Service, *skipRecorder, *atomic.Int32) {
	t.Helper()
	s := newActivityService(t)
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		handler(w, r)
	}))
	t.Cleanup(server.Close)
	s.aniskip.URL = server.URL
	recorder := &skipRecorder{bound: make(chan string, 8)}
	s.skipPlayer = recorder
	setSkipMode(t, s, mode)
	return s, recorder, &requests
}

func setSkipMode(t *testing.T, s *Service, mode string) {
	t.Helper()
	v := s.Settings()
	v.SkipMode = mode
	if err := s.storeSettings(v); err != nil {
		t.Fatal(err)
	}
}

// playing makes session the episode open in MPV.
func playing(s *Service, session string, a domain.Anime, ep domain.Episode) {
	s.mu.Lock()
	s.current = playback{ID: session, Anime: a, Episodes: []domain.Episode{ep}}
	s.mu.Unlock()
}

// at is MPV reporting position in a file of 1470 seconds.
func at(s *Service, session string, position float64) {
	s.onPlayer(player.State{Session: session, Playing: true, Position: position, Duration: 1470})
}

func waitBound(t *testing.T, r *skipRecorder) string {
	t.Helper()
	select {
	case session := <-r.bound:
		return session
	case <-time.After(5 * time.Second):
		t.Fatal("the skip key was not bound")
	}
	return ""
}

// waitLookup waits until the lookup of session ends.
func waitLookup(t *testing.T, s *Service, session string) {
	t.Helper()
	for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); time.Sleep(10 * time.Millisecond) {
		s.skipMu.Lock()
		done := s.skip.session == session && s.skip.ready
		s.skipMu.Unlock()
		if done {
			return
		}
	}
	t.Fatal("the lookup did not end")
}

func TestSkipShowsThePromptAndTabSkips(t *testing.T) {
	s, recorder, _ := skipService(t, "ask", answer(frierenSkipTimes))
	playing(s, "s1", skipAnime, skipEpisode1)
	at(s, "s1", 1) // MPV knows the length: the lookup starts
	waitBound(t, recorder)
	at(s, "s1", 10)
	at(s, "s1", 44) // the opening starts
	at(s, "s1", 50) // still in it: no second prompt
	s.onPlayerMessage("s2", []string{skipMessage})
	s.onPlayerMessage("s1", []string{"other"})
	s.onPlayerMessage("s1", []string{skipMessage})
	want := []string{
		"bind s1 TAB animecaos-skip",
		`text s1 "Pular abertura (Tab)" 8s`,
		"seek s1 133.87",
	}
	if got := recorder.take(); !reflect.DeepEqual(got, want) {
		t.Fatalf("calls %q; want %q", got, want)
	}
	// Near the end of a stretch, the prompt lasts what is left of it.
	at(s, "s1", 1465)
	if got, want := recorder.take(), []string{`text s1 "Pular encerramento (Tab)" 5s`}; !reflect.DeepEqual(got, want) {
		t.Fatalf("calls %q; want %q", got, want)
	}
	// Turned off while the episode plays, the key does nothing.
	setSkipMode(t, s, "off")
	at(s, "s1", 1466)
	s.onPlayerMessage("s1", []string{skipMessage})
	if got := recorder.take(); got != nil {
		t.Fatalf("calls %q with skipping off", got)
	}
}

func TestSkipOnItsOwnSkipsAStretchOnce(t *testing.T) {
	s, recorder, _ := skipService(t, "auto", answer(frierenSkipTimes))
	playing(s, "s1", skipAnime, skipEpisode1)
	at(s, "s1", 1)
	waitBound(t, recorder)
	at(s, "s1", 44)   // skipped
	at(s, "s1", 134)  // after the jump
	at(s, "s1", 60)   // back in the opening: only the prompt
	at(s, "s1", 1380) // the ending, skipped to the end of the file
	want := []string{
		"bind s1 TAB animecaos-skip",
		"seek s1 133.87", `text s1 "Abertura pulada" 3s`,
		`text s1 "Pular abertura (Tab)" 8s`,
		"seek s1 1470", `text s1 "Encerramento pulado" 3s`,
	}
	if got := recorder.take(); !reflect.DeepEqual(got, want) {
		t.Fatalf("calls %q; want %q", got, want)
	}
}

func TestSkipOnItsOwnLeavesMixedOpeningsToTheViewer(t *testing.T) {
	mixed := `{"found":true,"results":[{"interval":{"startTime":58.713,"endTime":148.713},"skipType":"mixed-op","skipId":"c","episodeLength":1470}]}`
	s, recorder, _ := skipService(t, "auto", answer(mixed))
	playing(s, "s1", skipAnime, skipEpisode1)
	at(s, "s1", 1)
	waitBound(t, recorder)
	at(s, "s1", 60)
	want := []string{"bind s1 TAB animecaos-skip", `text s1 "Pular abertura (Tab)" 8s`}
	if got := recorder.take(); !reflect.DeepEqual(got, want) {
		t.Fatalf("calls %q; want %q", got, want)
	}
}

func TestSkipAsksAniSkipOnlyForEpisodesItKnows(t *testing.T) {
	s, recorder, requests := skipService(t, "ask", answer(frierenSkipTimes))
	noMAL := skipAnime
	noMAL.MALID = 0
	half := skipEpisode1
	half.Number = 12.5
	season2 := skipEpisode1
	season2.Season = 2
	for _, c := range []struct {
		name string
		a    domain.Anime
		ep   domain.Episode
	}{{"no MyAnimeList ID", noMAL, skipEpisode1}, {"episode 12.5", skipAnime, half}, {"a season without its own ID", skipAnime, season2}} {
		playing(s, c.name, c.a, c.ep)
		at(s, c.name, 1)
	}
	playing(s, "no length yet", skipAnime, skipEpisode1)
	s.onPlayer(player.State{Session: "no length yet", Playing: true, Position: 1})
	setSkipMode(t, s, "off")
	playing(s, "off", skipAnime, skipEpisode1)
	at(s, "off", 1)
	s.skipMu.Lock()
	started := s.skip.session
	s.skipMu.Unlock()
	if started != "" || requests.Load() != 0 || recorder.take() != nil {
		t.Fatalf("lookup %q, %d requests", started, requests.Load())
	}
}

func TestSkipBindsNothingWithoutTimesThatFit(t *testing.T) {
	for _, c := range []struct {
		name    string
		handler http.HandlerFunc
	}{
		{"no times", func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusNotFound)
			io.WriteString(w, `{"found":false,"results":[],"message":"No skip times found","statusCode":404}`)
		}},
		// Times marked on files of 1426 seconds, for a file of 1470.
		{"another encode", answer(`{"found":true,"results":[{"interval":{"startTime":34.54,"endTime":124.54},"skipType":"op","skipId":"a","episodeLength":1426.06}]}`)},
		{"AniSkip down", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusBadRequest) }},
	} {
		t.Run(c.name, func(t *testing.T) {
			s, recorder, _ := skipService(t, "ask", c.handler)
			playing(s, "s1", skipAnime, skipEpisode1)
			at(s, "s1", 1)
			waitLookup(t, s, "s1")
			at(s, "s1", 44)
			s.onPlayerMessage("s1", []string{skipMessage})
			if got := recorder.take(); got != nil {
				t.Fatalf("calls %q", got)
			}
		})
	}
}

func TestSkipIgnoresTheLookupOfAnEpisodeNoLongerOpen(t *testing.T) {
	release := make(chan struct{})
	s, recorder, requests := skipService(t, "ask", func(w http.ResponseWriter, r *http.Request) {
		<-release
		answer(frierenSkipTimes)(w, r)
	})
	waitRequests := func(n int32) {
		for deadline := time.Now().Add(5 * time.Second); requests.Load() < n; time.Sleep(10 * time.Millisecond) {
			if time.Now().After(deadline) {
				t.Fatalf("%d requests; want %d", requests.Load(), n)
			}
		}
	}
	playing(s, "s1", skipAnime, skipEpisode1)
	at(s, "s1", 1)
	waitRequests(1)
	// The same episode opens again, from another source, before the answer.
	playing(s, "s2", skipAnime, skipEpisode1)
	at(s, "s2", 1)
	waitRequests(2)
	close(release)
	if got := waitBound(t, recorder); got != "s2" {
		t.Fatalf("bound for %s; want s2", got)
	}
	time.Sleep(200 * time.Millisecond) // the lookup of s1 ends too
	if got, want := recorder.take(), []string{"bind s2 TAB animecaos-skip"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("calls %q; want %q", got, want)
	}
}

func TestSkipModeIsASetting(t *testing.T) {
	s := newActivityService(t)
	if got := s.Settings().SkipMode; got != "ask" {
		t.Fatalf("default %q; want ask", got)
	}
	v := s.Settings()
	v.DownloadsDir = t.TempDir()
	v.SkipMode = "sometimes"
	if err := s.SaveSettings(v); err == nil {
		t.Fatal("an unknown option was saved")
	}
	v.SkipMode = "auto"
	if err := s.SaveSettings(v); err != nil {
		t.Fatal(err)
	}
	// Settings saved before the option existed, or with a value it does not
	// know, load with the prompt.
	for _, stored := range []map[string]any{{"theme": "dark"}, {"theme": "dark", "skipMode": "sometimes"}} {
		if err := s.db.Put("settings", "app", stored); err != nil {
			t.Fatal(err)
		}
		if got := s.db.Defaults().SkipMode; got != "ask" {
			t.Fatalf("%v loads with %q; want ask", stored, got)
		}
	}
}
