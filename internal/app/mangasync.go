package app

import (
	"context"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/henriqqw/animecaos/internal/domain"
	"github.com/henriqqw/animecaos/internal/integrations"
	"github.com/henriqqw/animecaos/internal/manga"
)

// MangaDex rarely changes the AniList and MyAnimeList IDs of a manga; more
// often it adds them to a manga that had none. The saved IDs are asked
// again after a week, and they still serve for a month when MangaDex fails.
const (
	mangaLinksFresh = 7 * 24 * time.Hour
	mangaLinksKeep  = 30 * 24 * time.Hour
)

// syncRead moves the AniList and MyAnimeList progress of the manga in p to
// the chapter p finished, in the background. It needs a connected account
// and a chapter number (chapterNumber); MangaDex is asked for the IDs of
// the manga only when both are there.
func (s *Service) syncRead(p domain.MangaProgress) {
	chapter := chapterNumber(p.Chapter.Number)
	if chapter <= 0 {
		return
	}
	providers := s.trackerAccounts()
	if len(providers) == 0 {
		return
	}
	s.goSync(func() {
		ctx, cancel := context.WithTimeout(s.ctx, 30*time.Second)
		defer cancel()
		links, err := s.mangaLinks(ctx, p.Manga.ID)
		if err != nil {
			s.syncFailed(err)
			return
		}
		for _, provider := range providers {
			id := links.AniList
			if provider == "mal" {
				id = links.MAL
			}
			if id <= 0 {
				continue
			}
			if e := s.accounts.SyncManga(ctx, provider, integrations.MALClientID, id, chapter); e != nil {
				s.syncFailed(e)
			}
		}
	})
}

// trackerAccounts lists the connected accounts that keep a list of what was
// watched and read: AniList and MyAnimeList.
func (s *Service) trackerAccounts() []string {
	var out []string
	for _, account := range s.accounts.Profiles() {
		if account.Connected && (account.Provider == "anilist" || account.Provider == "mal") {
			out = append(out, account.Provider)
		}
	}
	return out
}

// mangaLinks is where the MangaDex manga is on AniList and MyAnimeList,
// from the cache or from MangaDex. A manga without links is cached too, so
// that reading it does not ask MangaDex at every chapter.
func (s *Service) mangaLinks(ctx context.Context, mangaID string) (manga.Links, error) {
	key := "manga:links:v1:" + mangaID
	var cached manga.Links
	hasCached, stale := s.db.CacheGet(key, &cached)
	if hasCached && !stale {
		return cached, nil
	}
	fresh, err := s.manga.TrackerLinks(ctx, mangaID)
	if err != nil {
		if hasCached {
			return cached, nil
		}
		return manga.Links{}, fmt.Errorf("MangaDex: leitura dos IDs no AniList e no MyAnimeList: %w", err)
	}
	_ = s.db.CachePut(key, fresh, mangaLinksFresh, mangaLinksKeep)
	return fresh, nil
}

// chapterNumber is the chapter count AniList and MyAnimeList get for a
// MangaDex chapter number: its whole part, as the anime sync does with
// episode numbers. 10.5, an extra after chapter 10, counts as 10, and so
// does 10.1, the first half of a chapter split in two. A chapter without a
// number (a oneshot), chapter 0 or text that is not a number gives 0, which
// syncs nothing.
func chapterNumber(number string) int {
	f, err := strconv.ParseFloat(strings.TrimSpace(number), 64)
	if err != nil || math.IsNaN(f) || f < 1 || f > math.MaxInt32 {
		return 0
	}
	return int(f)
}
