// Package catalogsearch contains the catalog identity and alias orchestration
// shared by desktop and mobile search entrypoints.
package catalogsearch

import (
	"context"
	"strings"

	"github.com/henriqqw/animecaos/internal/domain"
	"github.com/henriqqw/animecaos/internal/integrations"
	"github.com/henriqqw/animecaos/internal/providers"
)

// Candidates resolves metadata aliases and searches the provider catalog. It
// assigns canonical identities only through the existing exact-match rules.
func Candidates(ctx context.Context, catalog *providers.Catalog, metadata *integrations.Metadata, query string, page int, preferred *domain.Anime) (domain.SearchResult, error) {
	var matches []domain.Anime
	if preferred != nil && preferred.AniListID > 0 {
		matches, _ = metadata.TitleMatches(ctx, query, preferred.AniListID)
	} else if strings.TrimSpace(query) != "" {
		matches, _ = metadata.TitleMatches(ctx, query, 0)
	}
	if len(matches) > 0 {
		result, err := catalog.SearchExpanded(ctx, query, page, matches)
		if err != nil {
			return result, err
		}
		return ResolveDuplicateSearchIdentities(ctx, catalog, metadata, result), nil
	}
	// Some regional titles are used by a provider but are absent from AniList's
	// search index. Search the provider title first, then resolve its other
	// published names through AniList and retry the expanded catalog query.
	initial, err := catalog.SearchExpanded(ctx, query, page, nil)
	if err != nil || len(initial.Items) == 0 {
		return initial, err
	}
	seen := map[string]bool{}
	for _, item := range initial.Items[:min(3, len(initial.Items))] {
		// A metadata lookup on an unrelated first-page result can otherwise
		// assign its AniList identity to the user's query (for example, Onigiri
		// appearing for Demon Slayer when a provider search endpoint is noisy).
		if item.MatchScore < 0.72 {
			continue
		}
		for _, title := range append([]string{item.Title}, item.Titles...) {
			title = strings.TrimSpace(title)
			key := strings.ToLower(title)
			if title == "" || seen[key] {
				continue
			}
			seen[key] = true
			candidates, lookupErr := metadata.TitleMatches(ctx, title, 0)
			if lookupErr != nil {
				continue
			}
			for _, candidate := range candidates {
				if providers.SameTitle(item, candidate) {
					matches = append(matches, candidate)
				}
			}
			if len(matches) > 0 {
				result, searchErr := catalog.SearchExpanded(ctx, query, page, matches)
				if searchErr != nil {
					return result, searchErr
				}
				return ResolveDuplicateSearchIdentities(ctx, catalog, metadata, result), nil
			}
		}
	}
	if ctx.Err() != nil {
		return initial, ctx.Err()
	}
	return ResolveDuplicateSearchIdentities(ctx, catalog, metadata, initial), nil
}

// ResolveDuplicateSearchIdentities attaches metadata only to confirmed
// duplicate title groups and keeps unrelated remakes or seasons separate.
func ResolveDuplicateSearchIdentities(ctx context.Context, catalog *providers.Catalog, metadata *integrations.Metadata, result domain.SearchResult) domain.SearchResult {
	duplicateTitles := []string{}
	queries := []string{}
	querySeen := map[string]bool{}
	for i := range result.Items {
		for j := i + 1; j < len(result.Items); j++ {
			left, right := result.Items[i], result.Items[j]
			if !providers.SameTitle(domain.Anime{Title: left.Title, Titles: left.Titles}, domain.Anime{Title: right.Title, Titles: right.Titles}) &&
				!providers.SameSearchTitlePrefix(left.Title, right.Title) {
				continue
			}
			duplicateTitles = append(duplicateTitles, left.Title, right.Title)
			if (left.AniListID > 0 || left.SearchGroupID > 0) && (right.AniListID > 0 || right.SearchGroupID > 0) {
				continue
			}
			for _, item := range []domain.Anime{left, right} {
				for _, title := range append([]string{item.Title}, item.Titles...) {
					query := leadingTitleWords(title, 5)
					key := strings.ToLower(strings.TrimSpace(query))
					if query != "" && !querySeen[key] && len(queries) < 16 {
						querySeen[key] = true
						queries = append(queries, query)
					}
				}
			}
		}
	}
	if len(queries) == 0 || ctx.Err() != nil {
		return result
	}
	lookups, err := metadata.TitleMatchesBatch(ctx, queries)
	if err != nil {
		return result
	}
	resolved := []domain.Anime{}
	seenIDs := map[int]bool{}
	for _, matches := range lookups {
		for _, match := range matches {
			if match.AniListID > 0 && !seenIDs[match.AniListID] {
				seenIDs[match.AniListID] = true
				resolved = append(resolved, match)
			}
		}
	}
	if len(resolved) == 0 {
		return result
	}
	return catalog.CanonicalizeDuplicateTitles(result, resolved, duplicateTitles)
}

func leadingTitleWords(title string, count int) string {
	words := strings.Fields(strings.TrimSpace(title))
	if len(words) > count {
		words = words[:count]
	}
	return strings.Join(words, " ")
}
