package mobile

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/henriqqw/animecaos/internal/domain"
	"github.com/henriqqw/animecaos/mobile/bridge"
)

// The mobile catalog tab browses the full AniList anime index page by page.
// It shares the AniList client (and its request gate) with the metadata
// service, but keeps its own thin media mapping because the desktop metadata
// types are unexported. Availability in the video providers is not checked
// here: opening an item resolves details through providers.Catalog.Details.
const (
	catalogBrowsePerPage = 30
	// AniList rejects pages beyond 5000 entries ("Page depth exceeds maximum
	// allowed for API requests (5000 entries)"). With 30 items per page that is
	// page 166 (4980 entries); broader coverage requires narrowing the filters.
	catalogBrowseMaxPage = 5000 / catalogBrowsePerPage
	catalogBrowseMaxTerm = 160
)

var catalogBrowseSorts = map[string]string{
	"az":        "TITLE_ROMAJI",
	"relevance": "SEARCH_MATCH",
	"popular":   "POPULARITY_DESC",
	"score":     "SCORE_DESC",
	"newest":    "START_DATE_DESC",
	"trending":  "TRENDING_DESC",
}

var catalogBrowseFormats = map[string]bool{
	"TV":       true,
	"TV_SHORT": true,
	"MOVIE":    true,
	"OVA":      true,
	"ONA":      true,
	"SPECIAL":  true,
	"MUSIC":    true,
}

var catalogBrowseStatuses = map[string]string{
	"FINISHED":         "Concluído",
	"RELEASING":        "Em exibição",
	"NOT_YET_RELEASED": "Em breve",
	"CANCELLED":        "Cancelado",
	"HIATUS":           "Em hiato",
}

var catalogBrowseGenres = map[string]bool{
	"Action":        true,
	"Adventure":     true,
	"Comedy":        true,
	"Drama":         true,
	"Ecchi":         true,
	"Fantasy":       true,
	"Horror":        true,
	"Mahou Shoujo":  true,
	"Mecha":         true,
	"Music":         true,
	"Mystery":       true,
	"Psychological": true,
	"Romance":       true,
	"Sci-Fi":        true,
	"Slice of Life": true,
	"Sports":        true,
	"Supernatural":  true,
	"Thriller":      true,
}

type catalogBrowseArgs struct {
	Query  string `json:"query"`
	Page   int    `json:"page"`
	Sort   string `json:"sort"`
	Format string `json:"format"`
	Status string `json:"status"`
	Year   int    `json:"year"`
	Genre  string `json:"genre"`
}

type catalogBrowseResult struct {
	Items    []domain.Anime `json:"items"`
	Page     int            `json:"page"`
	PerPage  int            `json:"perPage"`
	Total    int            `json:"total"`
	HasNext  bool           `json:"hasNext"`
	LastPage int            `json:"lastPage"`
	Sort     string         `json:"sort"`
}

type catalogBrowseMedia struct {
	ID    int `json:"id"`
	MAL   int `json:"idMal"`
	Title struct {
		Romaji  string `json:"romaji"`
		English string `json:"english"`
		Native  string `json:"native"`
	} `json:"title"`
	Synonyms    []string `json:"synonyms"`
	Description string   `json:"description"`
	Cover       struct {
		Extra string `json:"extraLarge"`
		Large string `json:"large"`
	} `json:"coverImage"`
	Banner    string  `json:"bannerImage"`
	Score     float64 `json:"averageScore"`
	Episodes  int     `json:"episodes"`
	Format    string  `json:"format"`
	Status    string  `json:"status"`
	StartDate struct {
		Year int `json:"year"`
	} `json:"startDate"`
}

var catalogHTMLTags = regexp.MustCompile(`<[^>]*>`)

func (m catalogBrowseMedia) model() domain.Anime {
	title := strings.TrimSpace(m.Title.Romaji)
	if title == "" {
		title = strings.TrimSpace(m.Title.English)
	}
	if title == "" {
		title = strings.TrimSpace(m.Title.Native)
	}
	cover := m.Cover.Extra
	if cover == "" {
		cover = m.Cover.Large
	}
	titles := make([]string, 0, 4+len(m.Synonyms))
	seen := map[string]bool{}
	for _, value := range append([]string{m.Title.Romaji, m.Title.English, m.Title.Native}, m.Synonyms...) {
		value = strings.TrimSpace(value)
		key := strings.ToLower(value)
		if value == "" || seen[key] {
			continue
		}
		seen[key] = true
		titles = append(titles, value)
	}
	status := catalogBrowseStatuses[m.Status]
	if status == "" {
		status = m.Status
	}
	return domain.Anime{
		ID:           strconv.Itoa(m.ID),
		Provider:     "anilist",
		Title:        title,
		Titles:       titles,
		Cover:        cover,
		Banner:       m.Banner,
		Description:  html.UnescapeString(catalogHTMLTags.ReplaceAllString(m.Description, "")),
		Score:        m.Score / 10,
		Year:         m.StartDate.Year,
		Format:       m.Format,
		Status:       status,
		EpisodeCount: m.Episodes,
		AniListID:    m.ID,
		MALID:        m.MAL,
		URL:          "https://anilist.co/anime/" + strconv.Itoa(m.ID),
	}
}

const catalogBrowseQuery = `query($page:Int!,$perPage:Int!,$sort:[MediaSort],$search:String,$format:MediaFormat,$status:MediaStatus,$seasonYear:Int,$genres:[String]){Page(page:$page,perPage:$perPage){pageInfo{currentPage lastPage hasNextPage total perPage} media(type:ANIME,isAdult:false,sort:$sort,search:$search,format:$format,status:$status,seasonYear:$seasonYear,genre_in:$genres){id idMal title{romaji english native} synonyms description coverImage{extraLarge large} bannerImage averageScore episodes format status startDate{year}}}}`

func (e *Engine) catalogBrowse(ctx context.Context, raw json.RawMessage) (any, *bridge.BridgeError) {
	var args catalogBrowseArgs
	if err := json.Unmarshal(raw, &args); err != nil {
		return nil, bridgeFailure("invalid_arguments", "filtros do catálogo inválidos")
	}
	query := strings.TrimSpace(args.Query)
	sortKey := strings.TrimSpace(args.Sort)
	if sortKey == "" {
		sortKey = "az"
	}
	format := strings.TrimSpace(args.Format)
	status := strings.TrimSpace(args.Status)
	genre := strings.TrimSpace(args.Genre)
	if args.Page < 1 || args.Page > catalogBrowseMaxPage {
		return nil, bridgeFailure("invalid_arguments", "página do catálogo inválida")
	}
	if len([]rune(query)) > catalogBrowseMaxTerm {
		return nil, bridgeFailure("invalid_arguments", "termo de busca do catálogo muito longo")
	}
	sortField, sortOK := catalogBrowseSorts[sortKey]
	if !sortOK {
		return nil, bridgeFailure("invalid_arguments", "ordenação do catálogo inválida")
	}
	// AniList ignores the text search when sort is TITLE_ROMAJI in practice
	// (it returned unrelated titles in live probes), so a search without an
	// explicit ranking is always ordered by match relevance.
	if query != "" && sortKey == "az" {
		sortKey, sortField = "relevance", catalogBrowseSorts["relevance"]
	}
	if query == "" && sortKey == "relevance" {
		sortKey, sortField = "az", catalogBrowseSorts["az"]
	}
	if format != "" && !catalogBrowseFormats[format] {
		return nil, bridgeFailure("invalid_arguments", "formato do catálogo inválido")
	}
	if status != "" {
		if _, ok := catalogBrowseStatuses[status]; !ok {
			return nil, bridgeFailure("invalid_arguments", "status do catálogo inválido")
		}
	}
	if args.Year != 0 && (args.Year < 1917 || args.Year > time.Now().Year()+2) {
		return nil, bridgeFailure("invalid_arguments", "ano do catálogo inválido")
	}
	if genre != "" && !catalogBrowseGenres[genre] {
		return nil, bridgeFailure("invalid_arguments", "gênero do catálogo inválido")
	}
	if err := ctx.Err(); err != nil {
		return nil, bridgeFailure("cancelled", "consulta do catálogo cancelada")
	}

	e.mu.Lock()
	metadata, db := e.metadata, e.store
	e.mu.Unlock()
	if metadata == nil {
		return nil, bridgeFailure("engine_unavailable", "catálogo ainda não foi inicializado")
	}

	cacheKey := fmt.Sprintf("catalog:browse:v1:%s:%d:%s:%s:%d:%s:%s", sortKey, args.Page, format, status, args.Year, genre, strings.ToLower(query))
	var cached catalogBrowseResult
	if db != nil {
		if ok, stale := db.CacheGet(cacheKey, &cached); ok && !stale {
			if cached.Items == nil {
				cached.Items = []domain.Anime{}
			}
			return cached, nil
		}
	}

	variables := map[string]any{
		"page":    args.Page,
		"perPage": catalogBrowsePerPage,
		"sort":    []string{sortField},
	}
	if query != "" {
		variables["search"] = query
	}
	if format != "" {
		variables["format"] = format
	}
	if status != "" {
		variables["status"] = status
	}
	if args.Year != 0 {
		variables["seasonYear"] = args.Year
	}
	if genre != "" {
		variables["genres"] = []string{genre}
	}

	queryCtx, cancel := context.WithTimeout(ctx, 35*time.Second)
	defer cancel()
	var data struct {
		Page struct {
			PageInfo struct {
				CurrentPage int  `json:"currentPage"`
				LastPage    int  `json:"lastPage"`
				HasNextPage bool `json:"hasNextPage"`
				Total       int  `json:"total"`
				PerPage     int  `json:"perPage"`
			} `json:"pageInfo"`
			Media []catalogBrowseMedia `json:"media"`
		} `json:"Page"`
	}
	if err := metadata.Query(queryCtx, catalogBrowseQuery, variables, "", &data); err != nil {
		if errors.Is(queryCtx.Err(), context.Canceled) || errors.Is(err, context.Canceled) || ctx.Err() != nil {
			return nil, bridgeFailure("cancelled", "consulta do catálogo cancelada")
		}
		if errors.Is(queryCtx.Err(), context.DeadlineExceeded) || errors.Is(err, context.DeadlineExceeded) {
			return nil, &bridge.BridgeError{Code: "catalog_timeout", Message: "a consulta ao catálogo excedeu o limite de tempo", Retryable: true}
		}
		return nil, &bridge.BridgeError{Code: "catalog_unavailable", Message: err.Error(), Retryable: true}
	}

	items := make([]domain.Anime, 0, len(data.Page.Media))
	for _, media := range data.Page.Media {
		if media.ID <= 0 {
			continue
		}
		items = append(items, media.model())
	}
	result := catalogBrowseResult{
		Items:    items,
		Page:     args.Page,
		PerPage:  catalogBrowsePerPage,
		Total:    data.Page.PageInfo.Total,
		HasNext:  data.Page.PageInfo.HasNextPage,
		LastPage: data.Page.PageInfo.LastPage,
		Sort:     sortKey,
	}
	if result.Total == 0 && len(items) > 0 {
		result.Total = args.Page*catalogBrowsePerPage + len(items)
	}
	if len(items) == 0 || args.Page >= catalogBrowseMaxPage {
		// AniList keeps hasNextPage=true on its last reachable page (166) even
		// though the following request is rejected; stop the client here.
		result.HasNext = false
	}
	if db != nil {
		_ = db.CachePut(cacheKey, result, 30*time.Minute, 7*24*time.Hour)
	}
	return result, nil
}
