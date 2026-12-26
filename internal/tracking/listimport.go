package tracking

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/henriqqw/animecaos/internal/domain"
	"github.com/henriqqw/animecaos/internal/integrations"
	"github.com/henriqqw/animecaos/internal/providers"
	"github.com/henriqqw/animecaos/internal/store"
)

// ListImportTimeout bounds an import. AniList takes one request per chunk of
// 500 entries or per 50 MyAnimeList titles, and Metadata spaces its requests
// 2.1 s apart.
const ListImportTimeout = 5 * time.Minute

// ImportList adds to Minha Lista the anime that the connected AniList or
// MyAnimeList account has as watching or planning. It only adds: an anime
// already in the list, as its AniList item or as a source item with the same
// AniList or MyAnimeList ID, counts as existing and stays as it is. A source
// item saved without any ID is compared by title.
func (s *Sync) ImportList(ctx context.Context, provider string) (domain.ListImport, error) {
	list, err := s.Accounts.ReadAnimeList(ctx, provider, integrations.MALClientID)
	if err != nil {
		return domain.ListImport{}, err
	}
	saved, err := store.DecodeList[domain.Anime](s.Store, "watchlist")
	if err != nil {
		return domain.ListImport{}, err
	}
	var withoutID []domain.Anime
	keys, aniList, mal := map[string]bool{}, map[int]bool{}, map[int]bool{}
	note := func(a domain.Anime) {
		keys[a.Key()] = true
		if a.AniListID > 0 {
			aniList[a.AniListID] = true
		}
		if a.MALID > 0 {
			mal[a.MALID] = true
		}
	}
	for _, a := range saved {
		note(a)
		if a.AniListID <= 0 && a.MALID <= 0 {
			withoutID = append(withoutID, a)
		}
	}
	saves := func(a domain.Anime) bool {
		return keys[a.Key()] || aniList[a.AniListID] || (a.MALID > 0 && mal[a.MALID]) ||
			slices.ContainsFunc(withoutID, func(b domain.Anime) bool { return providers.SameTitle(a, b) })
	}
	out := domain.ListImport{Provider: provider, Adult: list.Adult, Unmatched: append([]string{}, list.Unmatched...)}
	for _, a := range list.Anime {
		if saves(a) {
			out.Existing++
			continue
		}
		added, err := s.Store.PutIfAbsent("watchlist", a.Key(), a)
		if err != nil {
			return domain.ListImport{}, fmt.Errorf("Minha Lista: %w", err)
		}
		if added {
			out.Added++
		} else {
			out.Existing++
		}
		note(a)
	}
	return out, nil
}
