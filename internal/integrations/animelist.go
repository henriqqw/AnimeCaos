package integrations

import (
	"context"
	"fmt"
	"net/url"
	"strconv"

	"github.com/henriqqw/animecaos/internal/domain"
)

// AnimeList is the part of the AniList or MyAnimeList list of a connected
// account that the import brings to Minha Lista: the anime marked as watching
// or planning, as the AniList media that search and discovery show.
type AnimeList struct {
	Anime     []domain.Anime // in list order, each anime once
	Adult     int            // adult titles left out, as search and discovery leave them out
	Unmatched []string       // MyAnimeList titles that have no AniList entry
}

// The import reads the watching and planning lists. Rewatching (REPEATING on
// AniList, completed with is_rewatching on MyAnimeList) stays out.
var (
	aniListImportStatuses = []string{"CURRENT", "PLANNING"}
	malImportStatuses     = []string{"watching", "plan_to_watch"}
)

const (
	aniListChunk = 500  // the most entries AniList returns per chunk of a list
	aniListPage  = 50   // the most media AniList returns per page
	malListPage  = 1000 // the most entries MyAnimeList returns per page of a list
	maxListReads = 20   // chunks or pages read per list before the import gives up
)

// listMediaFields are the media fields of search and discovery plus isAdult,
// which those queries filter on instead of reading.
const listMediaFields = mediaFields + ` isAdult`

type listMedia struct {
	aniMedia
	Adult bool `json:"isAdult"`
}

// ReadAnimeList reads the anime that the connected AniList or MyAnimeList
// account has as watching or planning. Minha Lista keeps AniList items, which
// the details screen opens by searching the catalog for their titles, so a
// MyAnimeList entry becomes the AniList media with its MyAnimeList ID; those
// are read 50 IDs per request.
func (a *Accounts) ReadAnimeList(ctx context.Context, p, clientID string) (AnimeList, error) {
	if p != "anilist" && p != "mal" {
		return AnimeList{}, fmt.Errorf("integração desconhecida")
	}
	t, err := a.token(ctx, p, clientID)
	if err != nil {
		return AnimeList{}, err
	}
	if p == "anilist" {
		return a.readAniList(ctx, t.Access)
	}
	return a.readMALList(ctx, t.Access, clientID)
}

func (a *Accounts) readAniList(ctx context.Context, token string) (AnimeList, error) {
	var viewer struct {
		Viewer struct {
			ID int `json:"id"`
		} `json:"Viewer"`
	}
	if err := a.Meta.Query(ctx, `query{Viewer{id}}`, nil, token, &viewer); err != nil {
		return AnimeList{}, fmt.Errorf("AniList: leitura da conta: %w", err)
	}
	if viewer.Viewer.ID <= 0 {
		return AnimeList{}, fmt.Errorf("AniList não informou o usuário da conta")
	}
	query := `query($user:Int,$statuses:[MediaListStatus],$chunk:Int,$perChunk:Int){MediaListCollection(userId:$user,type:ANIME,status_in:$statuses,chunk:$chunk,perChunk:$perChunk){hasNextChunk lists{entries{media{` + listMediaFields + `}}}}}`
	var list AnimeList
	seen := map[int]bool{}
	for chunk := 1; chunk <= maxListReads; chunk++ {
		var r struct {
			Collection struct {
				HasNextChunk bool `json:"hasNextChunk"`
				Lists        []struct {
					Entries []struct {
						Media listMedia `json:"media"`
					} `json:"entries"`
				} `json:"lists"`
			} `json:"MediaListCollection"`
		}
		vars := map[string]any{"user": viewer.Viewer.ID, "statuses": aniListImportStatuses, "chunk": chunk, "perChunk": aniListChunk}
		if err := a.Meta.Query(ctx, query, vars, token, &r); err != nil {
			return AnimeList{}, fmt.Errorf("AniList: leitura da lista: %w", err)
		}
		// A custom list repeats entries of the status lists; seen keeps one.
		for _, group := range r.Collection.Lists {
			for _, entry := range group.Entries {
				list.add(entry.Media, seen)
			}
		}
		if !r.Collection.HasNextChunk {
			return list, nil
		}
	}
	return AnimeList{}, fmt.Errorf("AniList: a lista passa de %d títulos", maxListReads*aniListChunk)
}

func (a *Accounts) readMALList(ctx context.Context, token, clientID string) (AnimeList, error) {
	type malEntry struct {
		id    int
		title string
	}
	var entries []malEntry
	seen := map[int]bool{}
	headers := map[string]string{"Authorization": "Bearer " + token, "X-MAL-CLIENT-ID": clientID}
	for _, status := range malImportStatuses {
		for page := 0; ; page++ {
			if page == maxListReads {
				return AnimeList{}, fmt.Errorf("MyAnimeList: a lista passa de %d títulos", maxListReads*malListPage)
			}
			if err := a.MALGate.Wait(ctx); err != nil {
				return AnimeList{}, err
			}
			// nsfw=true returns the whole list. Adult titles leave by the
			// AniList flag below, as they do for an AniList account.
			query := url.Values{"status": {status}, "limit": {strconv.Itoa(malListPage)}, "offset": {strconv.Itoa(page * malListPage)}, "nsfw": {"true"}}
			var r struct {
				Data []struct {
					Node struct {
						ID    int    `json:"id"`
						Title string `json:"title"`
					} `json:"node"`
				} `json:"data"`
				Paging struct {
					Next string `json:"next"`
				} `json:"paging"`
			}
			if err := a.Client.JSON(ctx, "GET", a.malAPIBase()+"/users/@me/animelist?"+query.Encode(), nil, headers, &r); err != nil {
				return AnimeList{}, fmt.Errorf("MyAnimeList: leitura da lista: %w", err)
			}
			for _, item := range r.Data {
				if item.Node.ID <= 0 || seen[item.Node.ID] {
					continue
				}
				seen[item.Node.ID] = true
				title := item.Node.Title
				if title == "" {
					title = fmt.Sprintf("ID %d no MyAnimeList", item.Node.ID)
				}
				entries = append(entries, malEntry{item.Node.ID, title})
			}
			if r.Paging.Next == "" || len(r.Data) == 0 {
				break
			}
		}
	}
	var list AnimeList
	added := map[int]bool{}
	query := `query($ids:[Int],$perPage:Int){Page(page:1,perPage:$perPage){media(idMal_in:$ids,type:ANIME){` + listMediaFields + `}}}`
	for start := 0; start < len(entries); start += aniListPage {
		batch := entries[start:min(start+aniListPage, len(entries))]
		ids := make([]int, len(batch))
		for i, entry := range batch {
			ids[i] = entry.id
		}
		var r struct {
			Page struct {
				Media []listMedia `json:"media"`
			} `json:"Page"`
		}
		if err := a.Meta.Query(ctx, query, map[string]any{"ids": ids, "perPage": aniListPage}, "", &r); err != nil {
			return AnimeList{}, fmt.Errorf("AniList: correspondência dos títulos do MyAnimeList: %w", err)
		}
		byMAL := make(map[int]listMedia, len(r.Page.Media))
		for _, m := range r.Page.Media {
			if _, ok := byMAL[m.MAL]; !ok {
				byMAL[m.MAL] = m
			}
		}
		for _, entry := range batch {
			if m, ok := byMAL[entry.id]; ok {
				list.add(m, added)
			} else {
				list.Unmatched = append(list.Unmatched, entry.title)
			}
		}
	}
	return list, nil
}

// add appends m unless seen has it already. An adult title is counted
// instead of kept.
func (l *AnimeList) add(m listMedia, seen map[int]bool) {
	if m.ID <= 0 || seen[m.ID] {
		return
	}
	seen[m.ID] = true
	if m.Adult {
		l.Adult++
		return
	}
	l.Anime = append(l.Anime, m.model())
}
