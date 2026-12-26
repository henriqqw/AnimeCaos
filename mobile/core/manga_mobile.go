package mobile

import (
	"context"
	"encoding/json"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/henriqqw/animecaos/internal/domain"
	"github.com/henriqqw/animecaos/internal/manga"
	"github.com/henriqqw/animecaos/internal/store"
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

func (c *mangaPageCache) sources(ctx context.Context, service *manga.Service, chapterID string) ([]manga.Page, error) {
	now := time.Now()
	c.mu.Lock()
	if entry, ok := c.entries[chapterID]; ok && now.Before(entry.expires) {
		c.mu.Unlock()
		return entry.pages, nil
	}
	c.mu.Unlock()
	pages, err := service.PageSources(ctx, chapterID)
	if err != nil {
		return nil, err
	}
	c.mu.Lock()
	c.entries[chapterID] = mangaPageCacheEntry{pages: pages, expires: now.Add(5 * time.Minute)}
	if len(c.entries) > 48 {
		for key, entry := range c.entries {
			if now.After(entry.expires) {
				delete(c.entries, key)
			}
		}
	}
	c.mu.Unlock()
	return pages, nil
}

type mangaIDArgs struct {
	MangaID string `json:"mangaId"`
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
}

type mangaPageRef struct {
	Index int    `json:"index"`
	URL   string `json:"url"`
}

type mangaPageSource struct {
	URL     string            `json:"url"`
	Headers map[string]string `json:"headers"`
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

func (e *Engine) mangaService() *manga.Service {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.mangas
}

func (e *Engine) mangaDiscover(ctx context.Context, _ json.RawMessage) (any, *bridge.BridgeError) {
	if err := ctx.Err(); err != nil {
		return nil, bridgeFailure("cancelled", "carregamento do catálogo de mangás cancelado")
	}
	service := e.mangaService()
	if service == nil {
		return nil, bridgeFailure("engine_unavailable", "catálogo de mangás não inicializado")
	}
	e.mu.Lock()
	db := e.store
	e.mu.Unlock()
	const cacheKey = "mobile:manga:discover"
	if db != nil {
		var cached domain.MangaDiscovery
		if ok, stale := db.CacheGet(cacheKey, &cached); ok && !stale {
			return cached, nil
		}
	}
	// Discover builds three catalog shelves plus genre tags in parallel. It can
	// legitimately take longer than a single page request on a mobile network.
	requestCtx, cancel := context.WithTimeout(ctx, 45*time.Second)
	defer cancel()
	result, err := service.Discover(requestCtx)
	if err != nil {
		if ctx.Err() != nil {
			return nil, bridgeFailure("cancelled", "carregamento do catálogo de mangás cancelado")
		}
		return nil, &bridge.BridgeError{Code: "manga_unavailable", Message: "não foi possível carregar o catálogo de mangás agora. Verifique sua conexão e tente novamente.", Retryable: true}
	}
	if result.Popular == nil {
		result.Popular = []domain.Manga{}
	}
	if result.RecentlyUpdated == nil {
		result.RecentlyUpdated = []domain.Manga{}
	}
	if result.Publishing == nil {
		result.Publishing = []domain.Manga{}
	}
	if result.Featured == nil {
		result.Featured = []domain.Manga{}
	}
	if result.Categories == nil {
		result.Categories = []domain.MangaCategory{}
	}
	if db != nil {
		_ = db.CachePut(cacheKey, result, 15*time.Minute, 6*time.Hour)
	}
	return result, nil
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
	if err := ctx.Err(); err != nil {
		return nil, bridgeFailure("cancelled", "busca de mangás cancelada")
	}
	service := e.mangaService()
	if service == nil {
		return nil, bridgeFailure("engine_unavailable", "catálogo de mangás não inicializado")
	}
	requestCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	items, err := service.Search(requestCtx, args.Query)
	if err != nil {
		if ctx.Err() != nil {
			return nil, bridgeFailure("cancelled", "busca de mangás cancelada")
		}
		return nil, &bridge.BridgeError{Code: "manga_search_unavailable", Message: "não foi possível pesquisar mangás agora. Tente novamente.", Retryable: true}
	}
	if items == nil {
		items = []domain.Manga{}
	}
	return items, nil
}

func (e *Engine) mangaCategory(ctx context.Context, raw json.RawMessage) (any, *bridge.BridgeError) {
	var args struct {
		CategoryID string `json:"categoryId"`
	}
	if err := json.Unmarshal(raw, &args); err != nil || !validMangaID(args.CategoryID) {
		return nil, bridgeFailure("invalid_arguments", "categoria de mangá inválida")
	}
	if err := ctx.Err(); err != nil {
		return nil, bridgeFailure("cancelled", "carregamento da categoria cancelado")
	}
	service := e.mangaService()
	if service == nil {
		return nil, bridgeFailure("engine_unavailable", "catálogo de mangás não inicializado")
	}
	requestCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	items, err := service.ByCategory(requestCtx, args.CategoryID)
	if err != nil {
		if ctx.Err() != nil {
			return nil, bridgeFailure("cancelled", "carregamento da categoria cancelado")
		}
		return nil, &bridge.BridgeError{Code: "manga_category_unavailable", Message: "não foi possível carregar esta categoria agora. Tente novamente.", Retryable: true}
	}
	if items == nil {
		items = []domain.Manga{}
	}
	return items, nil
}

func (e *Engine) mangaChapters(ctx context.Context, raw json.RawMessage) (any, *bridge.BridgeError) {
	var args mangaChaptersArgs
	if err := json.Unmarshal(raw, &args); err != nil || !validMangaID(args.MangaID) {
		return nil, bridgeFailure("invalid_arguments", "mangá inválido")
	}
	language := strings.ToLower(strings.TrimSpace(args.Language))
	if language != "" && language != "pt-br" && language != "pt" && language != "en" && language != "es-la" && language != "es" {
		return nil, bridgeFailure("invalid_arguments", "idioma de capítulos inválido")
	}
	if err := ctx.Err(); err != nil {
		return nil, bridgeFailure("cancelled", "carregamento de capítulos cancelado")
	}
	service := e.mangaService()
	if service == nil {
		return nil, bridgeFailure("engine_unavailable", "catálogo de mangás não inicializado")
	}
	e.mu.Lock()
	db := e.store
	e.mu.Unlock()
	cacheKey := "mobile:manga:chapters:" + args.MangaID + ":" + language
	if db != nil {
		var cached []domain.Chapter
		if ok, stale := db.CacheGet(cacheKey, &cached); ok && !stale {
			return cached, nil
		}
	}
	requestCtx, cancel := context.WithTimeout(ctx, 40*time.Second)
	defer cancel()
	var items []domain.Chapter
	var err error
	if language == "" {
		items, err = service.Chapters(requestCtx, args.MangaID)
	} else {
		items, err = service.ChaptersLanguage(requestCtx, args.MangaID, language)
	}
	if err != nil {
		if ctx.Err() != nil {
			return nil, bridgeFailure("cancelled", "carregamento de capítulos cancelado")
		}
		return nil, &bridge.BridgeError{Code: "manga_chapters_unavailable", Message: "não foi possível carregar os capítulos agora. Tente novamente.", Retryable: true}
	}
	if items == nil {
		items = []domain.Chapter{}
	}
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
	if db != nil {
		_ = db.CachePut(cacheKey, items, 10*time.Minute, 2*time.Hour)
	}
	return items, nil
}

func (e *Engine) mangaPagesList(ctx context.Context, raw json.RawMessage) (any, *bridge.BridgeError) {
	var args struct {
		ChapterID string `json:"chapterId"`
	}
	if err := json.Unmarshal(raw, &args); err != nil || !validMangaID(args.ChapterID) {
		return nil, bridgeFailure("invalid_arguments", "capítulo inválido")
	}
	if err := ctx.Err(); err != nil {
		return nil, bridgeFailure("cancelled", "carregamento de páginas cancelado")
	}
	service := e.mangaService()
	if service == nil || e.mangaPages == nil {
		return nil, bridgeFailure("engine_unavailable", "leitor de mangás não inicializado")
	}
	requestCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	pages, err := e.mangaPages.sources(requestCtx, service, strings.TrimSpace(args.ChapterID))
	if err != nil {
		if ctx.Err() != nil {
			return nil, bridgeFailure("cancelled", "carregamento de páginas cancelado")
		}
		return nil, &bridge.BridgeError{Code: "manga_pages_unavailable", Message: "não foi possível carregar as páginas deste capítulo. Tente novamente.", Retryable: true}
	}
	refs := make([]mangaPageRef, 0, len(pages))
	for index := range pages {
		refs = append(refs, mangaPageRef{
			Index: index,
			URL:   mangaAssetOrigin + "/manga/" + url.PathEscape(strings.TrimSpace(args.ChapterID)) + "/" + strconv.Itoa(index),
		})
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
	if err := ctx.Err(); err != nil {
		return nil, bridgeFailure("cancelled", "carregamento da página cancelado")
	}
	service := e.mangaService()
	if service == nil || e.mangaPages == nil {
		return nil, bridgeFailure("engine_unavailable", "leitor de mangás não inicializado")
	}
	requestCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	pages, err := e.mangaPages.sources(requestCtx, service, strings.TrimSpace(args.ChapterID))
	if err != nil {
		return nil, &bridge.BridgeError{Code: "manga_pages_unavailable", Message: "não foi possível carregar esta página agora", Retryable: true}
	}
	if args.Index >= len(pages) {
		return nil, bridgeFailure("invalid_arguments", "página não existe neste capítulo")
	}
	page := pages[args.Index]
	target := strings.TrimSpace(page.URL)
	if target == "" && len(page.Alternatives) > 0 {
		target = strings.TrimSpace(page.Alternatives[0])
	}
	if target == "" {
		return nil, &bridge.BridgeError{Code: "manga_pages_unavailable", Message: "página sem endereço disponível", Retryable: true}
	}
	headers := map[string]string{}
	for name, value := range page.Headers {
		headers[name] = value
	}
	if headers["User-Agent"] == "" {
		headers["User-Agent"] = "AnimeCaos (+https://github.com/henriqqw/AnimeCaos)"
	}
	return mangaPageSource{URL: target, Headers: headers}, nil
}

func (e *Engine) mangaProgressGet(ctx context.Context, _ json.RawMessage) (any, *bridge.BridgeError) {
	items, failure := e.mangaProgressList(ctx)
	if failure != nil {
		return nil, failure
	}
	return items, nil
}

func (e *Engine) mangaProgressList(ctx context.Context) ([]domain.MangaProgress, *bridge.BridgeError) {
	if err := ctx.Err(); err != nil {
		return nil, bridgeFailure("cancelled", "leitura do progresso de mangá cancelada")
	}
	e.mu.Lock()
	db := e.store
	e.mu.Unlock()
	if db == nil {
		return nil, bridgeFailure("engine_unavailable", "banco mobile não inicializado")
	}
	items, err := store.DecodeList[domain.MangaProgress](db, "manga_history")
	if err != nil {
		return nil, &bridge.BridgeError{Code: "manga_progress_unavailable", Message: "não foi possível ler o progresso de leitura", Retryable: true}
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
	if err := ctx.Err(); err != nil {
		return nil, bridgeFailure("cancelled", "gravação do progresso cancelada")
	}
	e.mu.Lock()
	db := e.store
	e.mu.Unlock()
	if db == nil {
		return nil, bridgeFailure("engine_unavailable", "banco mobile não inicializado")
	}
	item := domain.MangaProgress{Manga: *args.Manga, Chapter: *args.Chapter, Page: args.Page, Updated: time.Now().Unix()}
	if err := db.Put("manga_history", args.Manga.ID, item); err != nil {
		return nil, &bridge.BridgeError{Code: "manga_progress_write_failed", Message: "não foi possível salvar o progresso de leitura", Retryable: true}
	}
	items, failure := e.mangaProgressList(ctx)
	if failure != nil {
		return nil, failure
	}
	return items, nil
}
