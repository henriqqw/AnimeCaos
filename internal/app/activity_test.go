package app

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/henriqqw/animecaos/internal/domain"
	"github.com/henriqqw/animecaos/internal/player"
	"github.com/henriqqw/animecaos/internal/tracking"
)

// newActivityService opens a service that fails the test on any error the
// interface would show. Its accounts use the empty vault of TestMain.
func newActivityService(t *testing.T) *Service {
	t.Helper()
	s, err := New(context.Background(), t.TempDir(), func(name string, v any) {
		if name == "error" {
			t.Errorf("error shown to the user: %v", v)
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

// activityLog reads the whole log, by key.
func activityLog(t *testing.T, s *Service) map[string]domain.ActivityEntry {
	t.Helper()
	records, err := s.db.Records(tracking.ActivityBucket)
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]domain.ActivityEntry{}
	for _, r := range records {
		var e domain.ActivityEntry
		if err := json.Unmarshal(r.Value, &e); err != nil {
			t.Fatal(err)
		}
		out[r.Key] = e
	}
	return out
}

// endSession plays the end of a player session as MPV reports it: playing,
// then stopped at position. Watched follows the player's rule.
func endSession(s *Service, session string, a domain.Anime, ep domain.Episode, local bool, position, duration float64, eof bool) {
	s.current = playback{ID: session, Anime: a, Episodes: []domain.Episode{ep}, Local: local}
	s.onPlayer(player.State{Session: session, Playing: true, Position: position - 1, Duration: duration})
	s.onPlayer(player.State{Session: session, Position: position, Duration: duration, EOF: eof, Watched: eof || position >= duration*0.8})
}

func TestWatchedEpisodeEntersTheLogOncePerDay(t *testing.T) {
	s := newActivityService(t)
	frieren := domain.Anime{ID: "frieren", Provider: "animefire", Title: "Frieren", Cover: "https://img.example/frieren.jpg", AniListID: 154587, MALID: 52991}
	episode := func(n float64) domain.Episode {
		return domain.Episode{ID: fmt.Sprintf("frieren-%v", n), Provider: "animefire", Number: n, Season: 1}
	}
	before := time.Now().Unix()
	endSession(s, "first", frieren, episode(1), false, 1420.4, 1420.4, true)
	log := activityLog(t, s)
	if len(log) != 1 {
		t.Fatalf("log after one episode = %+v", log)
	}
	var first domain.ActivityEntry
	for key, e := range log {
		first = e
		if key != e.Key() {
			t.Fatalf("entry under %q, its key is %q", key, e.Key())
		}
	}
	if first.Kind != "anime" || first.Work != "animefire:frieren" || first.Title != "Frieren" || first.Cover != frieren.Cover || first.AniListID != 154587 || first.MALID != 52991 || first.Season != 1 || first.Episode != 1 || first.Seconds != 1420 {
		t.Fatalf("entry = %+v", first)
	}
	if first.Day != time.Unix(first.At, 0).Format(time.DateOnly) || first.At < before || first.At > time.Now().Unix() {
		t.Fatalf("entry time = %s %d", first.Day, first.At)
	}

	// Closing near the end and resuming it the same day is not a second time.
	endSession(s, "resumed", frieren, episode(1), false, 1420.4, 1420.4, true)
	if log := activityLog(t, s); len(log) != 1 || log[first.Key()] != first {
		t.Fatalf("log after finishing the same episode again = %+v", log)
	}
	// 80% of the duration counts, as in the AniList and MyAnimeList sync.
	endSession(s, "second", frieren, episode(2), false, 1200, 1420, false)
	// Half of an episode does not.
	endSession(s, "third", frieren, episode(3), false, 700, 1420, false)
	log = activityLog(t, s)
	if len(log) != 2 {
		t.Fatalf("log = %+v", log)
	}
	for _, e := range log {
		if e.Episode == 3 {
			t.Fatalf("an episode stopped halfway entered the log: %+v", e)
		}
	}
}

func TestOfflineEpisodeEntersTheLogUnderItsAnime(t *testing.T) {
	s := newActivityService(t)
	downloaded := domain.Anime{ID: "dungeon", Provider: "animefire", Title: "Dungeon Meshi"}
	endSession(s, "offline", downloaded, domain.Episode{ID: "dungeon-4", Provider: "animefire", Number: 4}, true, 1440, 1440, true)
	loose := domain.Anime{ID: `D:\Videos\ep1.mkv`, Provider: "local", Title: "ep1.mkv"}
	endSession(s, "loose", loose, domain.Episode{ID: `D:\Videos\ep1.mkv`, Provider: "local", Number: 1}, true, 1440, 1440, true)
	log := activityLog(t, s)
	if len(log) != 1 {
		t.Fatalf("log = %+v", log)
	}
	for _, e := range log {
		if e.Work != "animefire:dungeon" || e.Episode != 4 {
			t.Fatalf("offline entry = %+v", e)
		}
	}
}

func TestActivityLogKeepsOneEntryPerEpisodePerDay(t *testing.T) {
	s := newActivityService(t)
	entry := domain.ActivityEntry{Kind: "anime", Work: "animefire:frieren", Title: "Frieren", Season: 1, Episode: 5}
	morning := time.Date(2026, 12, 14, 9, 30, 0, 0, time.Local)
	for _, at := range []time.Time{morning, morning.Add(12 * time.Hour), morning.Add(24 * time.Hour)} {
		if _, err := tracking.RecordActivity(s.db, entry, at); err != nil {
			t.Fatal(err)
		}
	}
	log := activityLog(t, s)
	first, next := log["anime|animefire:frieren|1|5|2026-12-14"], log["anime|animefire:frieren|1|5|2026-12-15"]
	if len(log) != 2 || first.At != morning.Unix() || next.At != morning.Add(24*time.Hour).Unix() {
		t.Fatalf("log = %+v", log)
	}
}

func TestLastPageOfAChapterEntersTheLog(t *testing.T) {
	s := newActivityService(t)
	onePiece := domain.Manga{ID: "a1c7c817", Title: "One Piece", Cover: "https://uploads.example/cover.jpg"}
	chapter := domain.Chapter{ID: "ch-1100", Number: "1100", Language: "pt-br", Pages: 17}
	save := func(ch domain.Chapter, page int) {
		t.Helper()
		if err := s.SaveMangaProgress(domain.MangaProgress{Manga: onePiece, Chapter: ch, Page: page}); err != nil {
			t.Fatal(err)
		}
	}
	save(chapter, 0)
	save(chapter, 15)
	if log := activityLog(t, s); len(log) != 0 {
		t.Fatalf("a chapter entered the log before its last page: %+v", log)
	}
	save(chapter, 16)
	save(chapter, 16) // the reader saves again when it closes
	save(domain.Chapter{ID: "ch-unknown", Number: "1101"}, 30)
	log := activityLog(t, s)
	if len(log) != 1 {
		t.Fatalf("log = %+v", log)
	}
	for _, e := range log {
		if e.Kind != "manga" || e.Work != onePiece.ID || e.Title != "One Piece" || e.Cover != onePiece.Cover || e.Chapter != "ch-1100" || e.Number != "1100" || e.Language != "pt-br" || e.Pages != 17 {
			t.Fatalf("entry = %+v", e)
		}
	}
	var progress domain.MangaProgress
	if err := s.db.Get("manga_history", onePiece.ID, &progress); err != nil || progress.Page != 30 {
		t.Fatalf("reading progress = %+v, %v", progress, err)
	}
}

func TestActivityEntryKeepsOnlyWebCovers(t *testing.T) {
	entry, ok := tracking.WatchedEntry(domain.Anime{ID: "x", Provider: "animefire", Cover: "data:image/png;base64,AAAA"}, domain.Episode{Number: 1}, 0)
	if !ok || entry.Cover != "" || entry.Seconds != 0 {
		t.Fatalf("entry = %+v", entry)
	}
	if _, ok := tracking.WatchedEntry(domain.Anime{}, domain.Episode{Number: 1}, 1400); ok {
		t.Fatal("an episode without an anime entered the log")
	}
}

// The end of an episode is not a place to resume from.
func TestEpisodePlayedToTheEndResumesFromTheStart(t *testing.T) {
	s, err := New(context.Background(), t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.Close)
	anime := domain.Anime{ID: "frieren", Provider: "animefire", Title: "Frieren"}
	s.mu.Lock()
	s.current = playback{ID: "session", Anime: anime, Episodes: []domain.Episode{{ID: "ep", Provider: "animefire", Season: 1, Number: 1}}}
	s.mu.Unlock()
	s.onPlayer(player.State{Session: "session", Position: 1420, Duration: 1420, EOF: true, Watched: true})
	history, err := s.History()
	if err != nil || len(history) != 1 || history[0].Position != 0 {
		t.Fatalf("history = %+v, %v", history, err)
	}
}
