package app

import (
	"fmt"
	"time"

	"github.com/henriqqw/animecaos/internal/domain"
	"github.com/henriqqw/animecaos/internal/integrations"
)

// listImportTimeout bounds an import. AniList takes one request per chunk of
// 500 entries or per 50 MyAnimeList titles, and Metadata spaces its requests
// 2.1 s apart.
const listImportTimeout = 5 * time.Minute

// ImportList adds to Minha Lista the anime that the connected AniList or
// MyAnimeList account has as watching or planning. It only adds: an anime
// already in the list, as its AniList item or as a source item with the same
// AniList or MyAnimeList ID, counts as existing and stays as it is.
func (s *Service) ImportList(id, provider string) (domain.ListImport, error) {
	ctx, end := s.operation(id, listImportTimeout)
	defer end()
	list, err := s.accounts.ReadAnimeList(ctx, provider, integrations.MALClientID)
	if err != nil {
		return domain.ListImport{}, err
	}
	saved, err := s.Library()
	if err != nil {
		return domain.ListImport{}, err
	}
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
	}
	out := domain.ListImport{Provider: provider, Adult: list.Adult, Unmatched: append([]string{}, list.Unmatched...)}
	for _, a := range list.Anime {
		if keys[a.Key()] || aniList[a.AniListID] || (a.MALID > 0 && mal[a.MALID]) {
			out.Existing++
			continue
		}
		added, err := s.db.PutIfAbsent("watchlist", a.Key(), a)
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
