package mobile

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/henriqqw/animecaos/mobile/bridge"
)

func startBrowseEngine(t *testing.T) *Engine {
	t.Helper()
	e := NewEngine()
	if err := e.Start(filepath.Join(t.TempDir(), "private")); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(e.Close)
	_ = nextEvent(t, e, time.Second)
	return e
}

func TestCatalogBrowseRejectsInvalidArguments(t *testing.T) {
	e := startBrowseEngine(t)
	longQuery := strings.Repeat("a", 161)
	cases := []string{
		`{"page":0}`,
		`{"page":1001}`,
		`{"page":1,"sort":"aleatorio"}`,
		`{"page":1,"format":"CARTOON"}`,
		`{"page":1,"status":"SUSPENSO"}`,
		`{"page":1,"year":1900}`,
		`{"page":1,"year":3000}`,
		`{"page":1,"genre":"Inexistente"}`,
		`{"page":"x"}`,
		`{"query":"` + longQuery + `","page":1}`,
	}
	for i, args := range cases {
		payload := hostPayload(t, "browse-invalid-"+string(rune('a'+i)), "catalog.browse", json.RawMessage(args))
		assertEngineError(t, e.Call(payload), "invalid_arguments")
	}
}

func TestCatalogBrowseMapsCatalogFiltersForwardAndCachesPages(t *testing.T) {
	var mu sync.Mutex
	var requests []map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("método do catálogo = %s", r.Method)
		}
		var body struct {
			Query     string         `json:"query"`
			Variables map[string]any `json:"variables"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("corpo GraphQL inválido: %v", err)
		}
		mu.Lock()
		requests = append(requests, body.Variables)
		mu.Unlock()
		if !strings.Contains(body.Query, "pageInfo") || !strings.Contains(body.Query, "isAdult:false") {
			t.Errorf("consulta GraphQL sem campos esperados: %s", body.Query)
		}
		if page, _ := body.Variables["page"].(float64); page == 2 {
			_ = json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{"Page": map[string]any{
				"pageInfo": map[string]any{"currentPage": 2, "lastPage": 2, "hasNextPage": false, "total": 31, "perPage": 30},
				"media":    []any{},
			}}})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{"Page": map[string]any{
			"pageInfo": map[string]any{"currentPage": 1, "lastPage": 3, "hasNextPage": true, "total": 75, "perPage": 30},
			"media": []any{
				map[string]any{
					"id": 991, "idMal": 1991, "title": map[string]string{"romaji": "Fixture Completo", "english": "Fixture Full", "native": "試験"},
					"synonyms": []string{"Fixture Full", "Apelido"}, "description": "<p>Sinopse &amp; teste<br>linha</p>",
					"coverImage":  map[string]string{"extraLarge": "https://img.invalid/cover.jpg", "large": "https://img.invalid/large.jpg"},
					"bannerImage": "https://img.invalid/banner.jpg", "averageScore": 83, "episodes": 24, "format": "TV",
					"status": "RELEASING", "startDate": map[string]int{"year": 2026},
				},
				map[string]any{
					"id": 992, "title": map[string]string{"english": "Only English"},
					"coverImage": map[string]string{"large": "https://img.invalid/large2.jpg"},
					"status":     "FINISHED", "startDate": map[string]int{"year": 2001},
				},
			},
		}}})
	}))
	defer server.Close()
	e := startBrowseEngine(t)
	e.metadata.URL = server.URL
	e.metadata.Client.HTTP = server.Client()
	e.metadata.Gate.Interval = 0

	var first bridge.Response
	if err := json.Unmarshal([]byte(e.Call(hostPayload(t, "browse-page-1", "catalog.browse", map[string]any{"page": 1, "sort": "az"}))), &first); err != nil || first.Error != nil {
		t.Fatalf("catalog.browse falhou: %+v err=%v", first, err)
	}
	var result catalogBrowseResult
	if err := json.Unmarshal(first.Result, &result); err != nil {
		t.Fatal(err)
	}
	if len(result.Items) != 2 || result.Page != 1 || result.Total != 75 || !result.HasNext || result.LastPage != 3 || result.Sort != "az" || result.PerPage != catalogBrowsePerPage {
		t.Fatalf("página do catálogo inesperada: %+v", result)
	}
	item := result.Items[0]
	if item.ID != "991" || item.Provider != "anilist" || item.Title != "Fixture Completo" || item.AniListID != 991 || item.MALID != 1991 ||
		item.Cover != "https://img.invalid/cover.jpg" || item.Banner != "https://img.invalid/banner.jpg" || item.Score != 8.3 ||
		item.Year != 2026 || item.Format != "TV" || item.Status != "Em exibição" || item.EpisodeCount != 24 ||
		item.URL != "https://anilist.co/anime/991" || strings.Contains(item.Description, "<p>") || strings.Contains(item.Description, "&amp;") ||
		!strings.Contains(item.Description, "Sinopse & teste") {
		t.Fatalf("mapeamento do primeiro item inesperado: %+v", item)
	}
	if strings.Join(item.Titles, "|") != "Fixture Completo|Fixture Full|試験|Apelido" {
		t.Fatalf("títulos do item inesperado: %v", item.Titles)
	}
	second := result.Items[1]
	if second.Title != "Only English" || second.Cover != "https://img.invalid/large2.jpg" || second.Status != "Concluído" || second.Year != 2001 || second.Score != 0 {
		t.Fatalf("mapeamento do segundo item inesperado: %+v", second)
	}
	mu.Lock()
	if len(requests) != 1 {
		t.Fatalf("requisições após a primeira página = %d", len(requests))
	}
	firstVars := requests[0]
	mu.Unlock()
	if got := firstVars["sort"]; len(got.([]any)) != 1 || got.([]any)[0] != "TITLE_ROMAJI" {
		t.Fatalf("sort enviado = %v", got)
	}
	for _, absent := range []string{"search", "format", "status", "seasonYear", "genres"} {
		if _, exists := firstVars[absent]; exists {
			t.Fatalf("variável %s não deveria ser enviada sem filtro: %v", absent, firstVars)
		}
	}

	// Same page and filters come from the private cache without touching AniList.
	var replay bridge.Response
	if err := json.Unmarshal([]byte(e.Call(hostPayload(t, "browse-cache", "catalog.browse", map[string]any{"page": 1, "sort": "az"}))), &replay); err != nil || replay.Error != nil {
		t.Fatalf("replay em cache falhou: %+v err=%v", replay, err)
	}
	var replayed catalogBrowseResult
	if err := json.Unmarshal(replay.Result, &replayed); err != nil || len(replayed.Items) != 2 || replayed.Items[0].ID != "991" {
		t.Fatalf("resultado em cache inesperado: %+v err=%v", replayed, err)
	}

	// "relevance" without a query falls back to A-Z and shares the same cache entry.
	var fallback bridge.Response
	if err := json.Unmarshal([]byte(e.Call(hostPayload(t, "browse-relevance-fallback", "catalog.browse", map[string]any{"page": 1, "sort": "relevance"}))), &fallback); err != nil || fallback.Error != nil {
		t.Fatalf("fallback de ordenação falhou: %+v err=%v", fallback, err)
	}
	var fallbackResult catalogBrowseResult
	if err := json.Unmarshal(fallback.Result, &fallbackResult); err != nil || fallbackResult.Sort != "az" || len(fallbackResult.Items) != 2 {
		t.Fatalf("fallback de ordenação inesperado: %+v err=%v", fallbackResult, err)
	}

	// Search plus every filter is forwarded with validated names.
	var filtered bridge.Response
	filteredPayload := hostPayload(t, "browse-filtered", "catalog.browse", map[string]any{
		"page": 2, "sort": "relevance", "query": "  naruto  ", "format": "TV", "status": "RELEASING", "year": 2026, "genre": "Action",
	})
	if err := json.Unmarshal([]byte(e.Call(filteredPayload)), &filtered); err != nil || filtered.Error != nil {
		t.Fatalf("catálogo filtrado falhou: %+v err=%v", filtered, err)
	}
	var filteredResult catalogBrowseResult
	if err := json.Unmarshal(filtered.Result, &filteredResult); err != nil {
		t.Fatal(err)
	}
	if len(filteredResult.Items) != 0 || filteredResult.Items == nil || filteredResult.Page != 2 || filteredResult.Total != 31 || filteredResult.HasNext || filteredResult.Sort != "relevance" {
		t.Fatalf("página filtrada inesperada: %+v", filteredResult)
	}
	mu.Lock()
	if len(requests) != 2 {
		t.Fatalf("requisições após página filtrada = %d", len(requests))
	}
	filteredVars := requests[1]
	mu.Unlock()
	if filteredVars["search"] != "naruto" || filteredVars["format"] != "TV" || filteredVars["status"] != "RELEASING" || filteredVars["seasonYear"] != float64(2026) {
		t.Fatalf("variáveis filtradas inesperadas: %v", filteredVars)
	}
	if genres, _ := filteredVars["genres"].([]any); len(genres) != 1 || genres[0] != "Action" {
		t.Fatalf("gênero enviado inesperado: %v", filteredVars["genres"])
	}
	if sort, _ := filteredVars["sort"].([]any); len(sort) != 1 || sort[0] != "SEARCH_MATCH" {
		t.Fatalf("ordenação de relevância inesperada: %v", filteredVars["sort"])
	}
	if page, _ := filteredVars["page"].(float64); page != 2 {
		t.Fatalf("página enviada = %v", filteredVars["page"])
	}

	// A text search with the A-Z sort is promoted to relevance on the wire.
	var searchBridge bridge.Response
	if err := json.Unmarshal([]byte(e.Call(hostPayload(t, "browse-search-az", "catalog.browse", map[string]any{
		"page": 1, "sort": "az", "query": "naruto",
	}))), &searchBridge); err != nil || searchBridge.Error != nil {
		t.Fatalf("busca no catálogo falhou: %+v err=%v", searchBridge, err)
	}
	var searchResult catalogBrowseResult
	if err := json.Unmarshal(searchBridge.Result, &searchResult); err != nil || searchResult.Sort != "relevance" || searchResult.Items[0].ID != "991" {
		t.Fatalf("busca no catálogo inesperada: %+v err=%v", searchResult, err)
	}
	mu.Lock()
	if len(requests) != 3 {
		t.Fatalf("requisições após busca = %d", len(requests))
	}
	searchVars := requests[2]
	mu.Unlock()
	if searchVars["search"] != "naruto" {
		t.Fatalf("search enviado = %v", searchVars["search"])
	}
	if sort, _ := searchVars["sort"].([]any); len(sort) != 1 || sort[0] != "SEARCH_MATCH" {
		t.Fatalf("ordenação de busca inesperada: %v", searchVars["sort"])
	}

	// End of AniList's 5000-entry page depth must stop pagination even when
	// the upstream flags another page.
	e.metadata.Gate.Interval = 0
	var lastBridge bridge.Response
	if err := json.Unmarshal([]byte(e.Call(hostPayload(t, "browse-last-page", "catalog.browse", map[string]any{
		"page": catalogBrowseMaxPage, "sort": "popular",
	}))), &lastBridge); err != nil || lastBridge.Error != nil {
		t.Fatalf("última página do catálogo falhou: %+v err=%v", lastBridge, err)
	}
	var lastResult catalogBrowseResult
	if err := json.Unmarshal(lastBridge.Result, &lastResult); err != nil || lastResult.HasNext || lastResult.Page != catalogBrowseMaxPage || lastResult.Sort != "popular" {
		t.Fatalf("última página do catálogo inesperada: %+v err=%v", lastResult, err)
	}
}

func TestCatalogBrowseMapsUpstreamFailureToRetryableError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "upstream indisponível", http.StatusBadGateway)
	}))
	defer server.Close()
	e := startBrowseEngine(t)
	e.metadata.URL = server.URL
	e.metadata.Client.HTTP = server.Client()
	e.metadata.Gate.Interval = 0

	var response bridge.Response
	raw := e.Call(hostPayload(t, "browse-upstream", "catalog.browse", map[string]any{"page": 1}))
	if err := json.Unmarshal([]byte(raw), &response); err != nil {
		t.Fatal(err)
	}
	if response.Error == nil || response.Error.Code != "catalog_unavailable" || !response.Error.Retryable || response.Error.Message == "" {
		t.Fatalf("erro de upstream inesperado: %s", raw)
	}
}
