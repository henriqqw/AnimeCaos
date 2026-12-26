package mobile

import (
	"context"
	"encoding/json"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/henriqqw/animecaos/internal/domain"
	"github.com/henriqqw/animecaos/internal/manga"
	"github.com/henriqqw/animecaos/internal/store"
	"github.com/henriqqw/animecaos/internal/tracking"
	"github.com/henriqqw/animecaos/mobile/bridge"
)

const mangaAssetOrigin = "https://appassets.androidplatform.net"

type mangaPageCacheEntry struct {
	pages   []manga.Page
	expires time.Time
}

type mangaPageCache struct {
	mu      sync.Mutex
	entries map[string]mangaPageCacheEntry
}

func newMangaPageCache() *mangaPageCache {
	return &mangaPageCache{entries: make(map[string]mangaPageCacheEntry)}
}

// maxCachedChapters bounds the page lists kept in memory. Each one holds signed
// addresses that MangaDex gives for a short time.
const maxCachedChapters = 48

func (c *mangaPageCache) sources(ctx context.Context, service *manga.Service, chapterID string, refresh bool) ([]manga.Page, error) {
	now := time.Now()
	c.mu.Lock()
	entry, ok := c.entries[chapterID]
	c.mu.Unlock()
	if ok && !refresh && now.Before(entry.expires) {
		return entry.pages, nil
	}
	pages, err := service.PageSources(ctx, chapterID)
	if err != nil {
		return nil, err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.entries) >= maxCachedChapters {
		oldest := ""
		for key, entry := range c.entries {
			if oldest == "" || entry.expires.Before(c.entries[oldest].expires) {
				oldest = key
			}
		}
		delete(c.entries, oldest)
	}
	c.entries[chapterID] = mangaPageCacheEntry{pages: pages, expires: now.Add(5 * time.Minute)}
	return pages, nil
}

type mangaSearchArgs struct {
	Query string `json:"query"`
}

type mangaChaptersArgs struct {
	MangaID  string `json:"mangaId"`
	Language string `json:"language"`
}

type mangaPageArgs struct {
	ChapterID string `json:"chapterId"`
	Index     int    `json:"index"`
	// Refresh asks MangaDex for new addresses after the ones in use failed.
	Refresh bool `json:"refresh"`
}

type mangaPageRef struct {
	Index int    `json:"index"`
	URL   string `json:"url"`
}

// mangaPageSource says where the host reads a page: from a downloaded chapter
// (File and Entry) or from the addresses to try in order.
type mangaPageSource struct {
	File    string            `json:"file,omitempty"`
	Entry   string            `json:"entry,omitempty"`
	URLs    []string          `json:"urls,omitempty"`
	Headers map[string]string `json:"headers,omitempty"`
}

type mangaProgressArgs struct {
	Manga   *domain.Manga   `json:"manga"`
	Chapter *domain.Chapter `json:"chapter"`
	Page    int             `json:"page"`
}

func validMangaID(value string) bool {
	value = strings.TrimSpace(value)
	return value != "" && len(value) <= 160 && !strings.ContainsAny(value, "\r\n\x00")
}

func (e *Engine) mangaDiscover(ctx context.Context, _ json.RawMessage) (any, *bridge.BridgeError) {
	// Discover builds three catalog shelves plus genre tags in parallel. It can
	// legitimately take longer than a single page request on a mobile network.
	result, err := cachedManga(e, ctx, "mobile:manga:discover", 45*time.Second, 6*time.Hour, func(ctx context.Context) (domain.MangaDiscovery, time.Duration, error) {
		found, err := e.mangas.Discover(ctx)
		if found.Warning != "" {
			// A shelf is missing: ask again soon.
			return found, time.Minute, err
		}
		return found, 15 * time.Minute, err
	})
	if err != nil {
		if ctx.Err() != nil {
			return nil, bridgeFailure("cancelled", "carregamento do catálogo de mangás cancelado")
		}
		return nil, retryable("manga_unavailable", "não foi possível carregar o catálogo de mangás agora. Verifique sua conexão e tente novamente.")
	}
	result.Popular = orEmpty(result.Popular)
	result.RecentlyUpdated = orEmpty(result.RecentlyUpdated)
	result.Publishing = orEmpty(result.Publishing)
	result.Featured = orEmpty(result.Featured)
	result.Categories = orEmpty(result.Categories)
	return result, nil
}

// orEmpty makes an empty list reach the interface as [] and not as null.
func orEmpty[T any](items []T) []T {
	if items == nil {
		return []T{}
	}
	return items
}

// cachedManga answers from the cache while it is fresh, and with the last
// answer when MangaDex does not respond. fetch says how long its answer is
// fresh.
func cachedManga[T any](e *Engine, ctx context.Context, key string, timeout, keep time.Duration, fetch func(context.Context) (T, time.Duration, error)) (T, error) {
	var cached T
	found, stale := e.store.CacheGet(key, &cached)
	if found && !stale {
		return cached, nil
	}
	requestCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	value, fresh, err := fetch(requestCtx)
	if err != nil {
		if found && ctx.Err() == nil {
			return cached, nil
		}
		return value, err
	}
	_ = e.store.CachePut(key, value, fresh, max(fresh, keep))
	return value, nil
}

func (e *Engine) mangaSearch(ctx context.Context, raw json.RawMessage) (any, *bridge.BridgeError) {
	var args mangaSearchArgs
	if err := json.Unmarshal(raw, &args); err != nil {
		return nil, bridgeFailure("invalid_arguments", "consulta de mangá inválida")
	}
	args.Query = strings.TrimSpace(args.Query)
	if len([]rune(args.Query)) < 1 || len([]rune(args.Query)) > 160 {
		return nil, bridgeFailure("invalid_arguments", "digite um título de mangá válido")
	}
	service := e.mangas
	requestCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	items, err := service.Search(requestCtx, args.Query)
	if err != nil {
		if ctx.Err() != nil {
			return nil, bridgeFailure("cancelled", "busca de mangás cancelada")
		}
		return nil, retryable("manga_search_unavailable", "não foi possível pesquisar mangás agora. Tente novamente.")
	}
	return orEmpty(items), nil
}

func (e *Engine) mangaCategory(ctx context.Context, raw json.RawMessage) (any, *bridge.BridgeError) {
	var args struct {
		CategoryID string `json:"categoryId"`
	}
	if err := json.Unmarshal(raw, &args); err != nil || !validMangaID(args.CategoryID) {
		return nil, bridgeFailure("invalid_arguments", "categoria de mangá inválida")
	}
	service := e.mangas
	requestCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	items, err := service.ByCategory(requestCtx, args.CategoryID)
	if err != nil {
		if ctx.Err() != nil {
			return nil, bridgeFailure("cancelled", "carregamento da categoria cancelado")
		}
		return nil, retryable("manga_category_unavailable", "não foi possível carregar esta categoria agora. Tente novamente.")
	}
	return orEmpty(items), nil
}

func (e *Engine) mangaChapters(ctx context.Context, raw json.RawMessage) (any, *bridge.BridgeError) {
	var args mangaChaptersArgs
	if err := json.Unmarshal(raw, &args); err != nil || !validMangaID(args.MangaID) {
		return nil, bridgeFailure("invalid_arguments", "mangá inválido")
	}
	language := strings.ToLower(strings.TrimSpace(args.Language))
	if language != "" && !chapterLanguage.MatchString(language) {
		return nil, bridgeFailure("invalid_arguments", "idioma de capítulos inválido")
	}
	items, err := cachedManga(e, ctx, "mobile:manga:chapters:"+args.MangaID+":"+language, 40*time.Second, 7*24*time.Hour, func(ctx context.Context) ([]domain.Chapter, time.Duration, error) {
		if language == "" {
			found, err := e.mangas.Chapters(ctx, args.MangaID)
			return found, 10 * time.Minute, err
		}
		found, err := e.mangas.ChaptersLanguage(ctx, args.MangaID, language)
		return found, 10 * time.Minute, err
	})
	if err != nil {
		if ctx.Err() != nil {
			return nil, bridgeFailure("cancelled", "carregamento de capítulos cancelado")
		}
		return nil, retryable("manga_chapters_unavailable", "não foi possível carregar os capítulos agora. Tente novamente.")
	}
	sortChapters(items)
	return orEmpty(items), nil
}

// chapterLanguage is the shape of the language codes MangaDex uses, such as
// pt-br, en and zh-hk.
var chapterLanguage = regexp.MustCompile(`^[a-z]{2,3}(-[a-z]{2,4})?$`)

// sortChapters orders by number; chapters without one go to the end.
func sortChapters(items []domain.Chapter) {
	sort.SliceStable(items, func(i, j int) bool {
		left, leftErr := strconv.ParseFloat(items[i].Number, 64)
		right, rightErr := strconv.ParseFloat(items[j].Number, 64)
		if leftErr == nil && rightErr == nil && left != right {
			return left < right
		}
		if (leftErr == nil) != (rightErr == nil) {
			return leftErr == nil
		}
		return items[i].Number < items[j].Number
	})
}

func (e *Engine) mangaPagesList(ctx context.Context, raw json.RawMessage) (any, *bridge.BridgeError) {
	var args struct {
		ChapterID string `json:"chapterId"`
	}
	if err := json.Unmarshal(raw, &args); err != nil || !validMangaID(args.ChapterID) {
		return nil, bridgeFailure("invalid_arguments", "capítulo inválido")
	}
	chapterID := strings.TrimSpace(args.ChapterID)
	count := 0
	if _, pages, ok := e.offlineChapter(chapterID); ok {
		count = len(pages)
	} else {
		requestCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
		defer cancel()
		pages, err := e.mangaPages.sources(requestCtx, e.mangas, chapterID, false)
		if err != nil {
			if ctx.Err() != nil {
				return nil, bridgeFailure("cancelled", "carregamento de páginas cancelado")
			}
			return nil, retryable("manga_pages_unavailable", "não foi possível carregar as páginas deste capítulo. Tente novamente.")
		}
		count = len(pages)
	}
	refs := make([]mangaPageRef, count)
	for index := range refs {
		refs[index] = mangaPageRef{Index: index, URL: mangaAssetOrigin + "/manga/" + url.PathEscape(chapterID) + "/" + strconv.Itoa(index)}
	}
	return refs, nil
}

// mangaPageSource is called by the trusted Android host when the isolated
// /manga/ asset handler needs the signed URL and headers for one page. The
// WebView receives only opaque app-origin image URLs.
func (e *Engine) mangaPageSource(ctx context.Context, raw json.RawMessage) (any, *bridge.BridgeError) {
	var args mangaPageArgs
	if err := json.Unmarshal(raw, &args); err != nil || !validMangaID(args.ChapterID) || args.Index < 0 || args.Index > 10000 {
		return nil, bridgeFailure("invalid_arguments", "página de mangá inválida")
	}
	chapterID := strings.TrimSpace(args.ChapterID)
	if path, entries, ok := e.offlineChapter(chapterID); ok {
		if args.Index >= len(entries) {
			return nil, bridgeFailure("invalid_arguments", "página não existe neste capítulo")
		}
		return mangaPageSource{File: path, Entry: entries[args.Index]}, nil
	}
	requestCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	pages, err := e.mangaPages.sources(requestCtx, e.mangas, chapterID, args.Refresh)
	if err != nil {
		return nil, retryable("manga_pages_unavailable", "não foi possível carregar esta página agora")
	}
	if args.Index >= len(pages) {
		return nil, bridgeFailure("invalid_arguments", "página não existe neste capítulo")
	}
	page := pages[args.Index]
	return mangaPageSource{URLs: append([]string{page.URL}, page.Alternatives...), Headers: page.Headers}, nil
}

func (e *Engine) mangaProgressGet(ctx context.Context, _ json.RawMessage) (any, *bridge.BridgeError) {
	items, failure := e.mangaProgressList(ctx)
	if failure != nil {
		return nil, failure
	}
	return items, nil
}

func (e *Engine) mangaProgressList(ctx context.Context) ([]domain.MangaProgress, *bridge.BridgeError) {
	db := e.store
	items, err := store.DecodeList[domain.MangaProgress](db, "manga_history")
	if err != nil {
		return nil, retryable("manga_progress_unavailable", "não foi possível ler o progresso de leitura")
	}
	if items == nil {
		items = []domain.MangaProgress{}
	}
	sort.SliceStable(items, func(i, j int) bool { return items[i].Updated > items[j].Updated })
	return items, nil
}

func (e *Engine) mangaProgressSave(ctx context.Context, raw json.RawMessage) (any, *bridge.BridgeError) {
	var args mangaProgressArgs
	if err := json.Unmarshal(raw, &args); err != nil || args.Manga == nil || args.Chapter == nil ||
		!validMangaID(args.Manga.ID) || !validMangaID(args.Chapter.ID) || strings.TrimSpace(args.Manga.Title) == "" {
		return nil, bridgeFailure("invalid_arguments", "mangá, capítulo e página são obrigatórios")
	}
	if args.Page < 0 || args.Page > 10000 {
		return nil, bridgeFailure("invalid_arguments", "página de leitura inválida")
	}
	db := e.store
	item := domain.MangaProgress{Manga: *args.Manga, Chapter: *args.Chapter, Page: args.Page, Updated: time.Now().Unix()}
	if err := db.Put("manga_history", args.Manga.ID, item); err != nil {
		return nil, retryable("manga_progress_write_failed", "não foi possível salvar o progresso de leitura")
	}
	e.recordRead(item)
	items, failure := e.mangaProgressList(ctx)
	if failure != nil {
		return nil, failure
	}
	return items, nil
}

// recordRead puts a chapter read to its last page in the activity log and, the
// first time on that day, moves the manga in the connected accounts.
func (e *Engine) recordRead(progress domain.MangaProgress) {
	entry, ok := tracking.ReadEntry(progress)
	if !ok {
		return
	}
	if added, err := tracking.RecordActivity(e.store, entry, time.Now()); err != nil || !added {
		return
	}
	e.background(workSync, "sync.failed", func(ctx context.Context) error {
		return e.tracker.Read(ctx, progress)
	})
}

func (e *Engine) mangaProgressRemove(ctx context.Context, raw json.RawMessage) (any, *bridge.BridgeError) {
	var args struct {
		MangaID string `json:"mangaId"`
	}
	if json.Unmarshal(raw, &args) != nil || !validMangaID(args.MangaID) {
		return nil, bridgeFailure("invalid_arguments", "mangá inválido")
	}
	if err := e.store.Delete("manga_history", args.MangaID); err != nil {
		return nil, retryable("manga_progress_write_failed", "não foi possível remover a leitura")
	}
	return e.mangaProgressGet(ctx, nil)
}
