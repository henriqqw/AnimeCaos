// Package tracking records what was watched and read, and keeps the AniList
// and MyAnimeList lists in step with it. The desktop app and the Android app
// share it.
package tracking

import (
	"errors"
	"math"
	"strings"
	"time"

	"github.com/henriqqw/animecaos/internal/domain"
	"github.com/henriqqw/animecaos/internal/store"
)

// ActivityBucket holds the activity log: each episode watched to the end and
// each manga chapter read to its last page, once per day. It is the data of
// the stats screen; docs/specs/activity-log.md describes it.
const ActivityBucket = "activity_log"

// RecordActivity adds e to the log under the local day of at and reports
// whether it did. When the log already has that episode or chapter on that
// day, the entry there stays: resuming the end of an episode, or the reader
// saving the last page again, is not a second time.
func RecordActivity(db *store.Store, e domain.ActivityEntry, at time.Time) (bool, error) {
	e.Day, e.At = at.Format(time.DateOnly), at.Unix()
	return db.PutIfAbsent(ActivityBucket, e.Key(), e)
}

// WatchedEntry is the log entry of an episode the player reports as watched,
// by the rule the AniList and MyAnimeList sync uses: played to the end or to
// 80% of its duration. A local file that is not tied to an anime has none:
// its identity is a path of this computer.
func WatchedEntry(a domain.Anime, ep domain.Episode, duration float64) (domain.ActivityEntry, bool) {
	if a.Provider == "" || a.ID == "" || a.Provider == "local" {
		return domain.ActivityEntry{}, false
	}
	seconds := 0
	if duration > 0 && !math.IsInf(duration, 0) {
		seconds = int(math.Round(duration))
	}
	return domain.ActivityEntry{Kind: "anime", Work: a.Key(), Title: a.Title, Cover: webURL(a.Cover), AniListID: a.AniListID, MALID: a.MALID, Season: ep.Season, Episode: ep.Number, Seconds: seconds}, true
}

// ReadEntry is the log entry of a chapter whose last page the reader shows.
// The page count is the one MangaDex gives for the chapter.
func ReadEntry(p domain.MangaProgress) (domain.ActivityEntry, bool) {
	if p.Manga.ID == "" || p.Chapter.ID == "" || p.Chapter.Pages <= 0 || p.Page < p.Chapter.Pages-1 {
		return domain.ActivityEntry{}, false
	}
	return domain.ActivityEntry{Kind: "manga", Work: p.Manga.ID, Title: p.Manga.Title, Cover: webURL(p.Manga.Cover), Chapter: p.Chapter.ID, Number: p.Chapter.Number, Language: p.Chapter.Language, Pages: p.Chapter.Pages}, true
}

// CheckActivity is the check a log entry passes on its way out of and back
// into a backup. It returns the key the entry belongs under.
func CheckActivity(e *domain.ActivityEntry) (string, error) {
	if _, err := time.Parse(time.DateOnly, e.Day); err != nil {
		return "", errors.New("registro de atividade sem data")
	}
	switch {
	case e.Kind == "anime" && e.Work != "" && !strings.HasPrefix(e.Work, "local:"):
	case e.Kind == "manga" && e.Work != "" && e.Chapter != "":
	default:
		return "", errors.New("registro de atividade inválido")
	}
	e.Cover = webURL(e.Cover)
	return e.Key(), nil
}

// webURL keeps a cover that is a web address. A data URL or a path would
// make each entry heavy, or point at this computer.
func webURL(s string) string {
	if strings.HasPrefix(s, "https://") || strings.HasPrefix(s, "http://") {
		return s
	}
	return ""
}
