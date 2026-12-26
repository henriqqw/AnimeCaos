package tracking

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/henriqqw/animecaos/internal/domain"
	"github.com/henriqqw/animecaos/internal/integrations"
	"github.com/henriqqw/animecaos/internal/manga"
	"github.com/henriqqw/animecaos/internal/store"
)

// MangaDex rarely changes the AniList and MyAnimeList IDs of a manga; more
// often it adds them to a manga that had none. The saved IDs are asked
// again after a week, and they still serve for a month when MangaDex fails.
const (
	mangaLinksFresh = 7 * 24 * time.Hour
	mangaLinksKeep  = 30 * 24 * time.Hour
)

// syncTimeout bounds one sync with the connected accounts.
const syncTimeout = 30 * time.Second

// Sync moves the AniList and MyAnimeList lists of the connected accounts to
// what was watched and read. It never moves them back.
type Sync struct {
	Store    *store.Store
	Accounts *integrations.Accounts
	Manga    *manga.Service
}

// Watched moves the lists to the episode ep of a. A season after the first
// needs a mapping of its own, so that its episodes do not count as those of
// the first one. One account failing does not keep the other from syncing.
func (s *Sync) Watched(ctx context.Context, a domain.Anime, ep domain.Episode) error {
	if ep.Season > 1 && a.Season != ep.Season {
		return nil
	}
	ctx, cancel := context.WithTimeout(ctx, syncTimeout)
	defer cancel()
	var failures []error
	for _, provider := range s.connected() {
		if id := trackerID(provider, a.AniListID, a.MALID); id > 0 {
			failures = append(failures, s.Accounts.Sync(ctx, provider, integrations.MALClientID, id, int(ep.Number), a.EpisodeCount))
		}
	}
	return errors.Join(failures...)
}

// Read moves the lists to the chapter p finished. It needs a connected
// account and a chapter number (ChapterNumber); MangaDex is asked for the
// IDs of the manga only when both are there.
func (s *Sync) Read(ctx context.Context, p domain.MangaProgress) error {
	chapter := ChapterNumber(p.Chapter.Number)
	if chapter <= 0 {
		return nil
	}
	providers := s.connected()
	if len(providers) == 0 {
		return nil
	}
	ctx, cancel := context.WithTimeout(ctx, syncTimeout)
	defer cancel()
	links, err := s.mangaLinks(ctx, p.Manga.ID)
	if err != nil {
		return err
	}
	var failures []error
	for _, provider := range providers {
		if id := trackerID(provider, links.AniList, links.MAL); id > 0 {
			failures = append(failures, s.Accounts.SyncManga(ctx, provider, integrations.MALClientID, id, chapter))
		}
	}
	return errors.Join(failures...)
}

// connected lists the connected accounts that keep a list of what was
// watched and read: AniList and MyAnimeList.
func (s *Sync) connected() []string {
	var out []string
	for _, account := range s.Accounts.Profiles() {
		if account.Connected && (account.Provider == "anilist" || account.Provider == "mal") {
			out = append(out, account.Provider)
		}
	}
	return out
}

func trackerID(provider string, aniList, mal int) int {
	if provider == "mal" {
		return mal
	}
	return aniList
}

// mangaLinks is where the MangaDex manga is on AniList and MyAnimeList,
// from the cache or from MangaDex. A manga without links is cached too, so
// that reading it does not ask MangaDex at every chapter.
func (s *Sync) mangaLinks(ctx context.Context, mangaID string) (manga.Links, error) {
	key := "manga:links:v1:" + mangaID
	var cached manga.Links
	hasCached, stale := s.Store.CacheGet(key, &cached)
	if hasCached && !stale {
		return cached, nil
	}
	fresh, err := s.Manga.TrackerLinks(ctx, mangaID)
	if err != nil {
		if hasCached {
			return cached, nil
		}
		return manga.Links{}, fmt.Errorf("MangaDex: leitura dos IDs no AniList e no MyAnimeList: %w", err)
	}
	_ = s.Store.CachePut(key, fresh, mangaLinksFresh, mangaLinksKeep)
	return fresh, nil
}

// ChapterNumber is the chapter count AniList and MyAnimeList get for a
// MangaDex chapter number: its whole part, as the anime sync does with
// episode numbers. 10.5, an extra after chapter 10, counts as 10, and so
// does 10.1, the first half of a chapter split in two. A chapter without a
// number (a oneshot), chapter 0 or text that is not a number gives 0, which
// syncs nothing.
func ChapterNumber(number string) int {
	f, err := strconv.ParseFloat(strings.TrimSpace(number), 64)
	if err != nil || math.IsNaN(f) || f < 1 || f > math.MaxInt32 {
		return 0
	}
	return int(f)
}

// SkipEpisode gives the MyAnimeList ID and the episode number AniSkip knows
// the episode by. As in Watched, a season after the first needs a MyAnimeList
// ID of its own, and an episode number that is not whole has no times.
func SkipEpisode(a domain.Anime, ep domain.Episode) (malID, episode int, ok bool) {
	if a.MALID <= 0 || (ep.Season > 1 && a.Season != ep.Season) {
		return 0, 0, false
	}
	if ep.Number < 1 || ep.Number != math.Trunc(ep.Number) {
		return 0, 0, false
	}
	return a.MALID, int(ep.Number), true
}
