package mobile

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/henriqqw/animecaos/internal/domain"
	"github.com/henriqqw/animecaos/internal/providers"
	"github.com/henriqqw/animecaos/mobile/bridge"
	"github.com/henriqqw/animecaos/mobile/credentials"
)

func TestEngineStartAndHealthCall(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "private")
	e := NewEngine()
	if err := e.Start(dir); err != nil {
		t.Fatal(err)
	}
	if err := e.Start(dir); err != nil {
		t.Fatalf("inicialização repetida no mesmo diretório deveria ser idempotente: %v", err)
	}
	if info, err := os.Stat(dir); err != nil || !info.IsDir() {
		t.Fatalf("diretório privado não preparado: info=%v err=%v", info, err)
	}
	var response bridge.Response
	if err := json.Unmarshal([]byte(e.Call(`{"version":1,"id":"health-1","method":"system.health","args":{}}`)), &response); err != nil {
		t.Fatal(err)
	}
	if response.Error != nil || response.ID != "health-1" {
		t.Fatalf("resposta de saúde inesperada: %+v", response)
	}
	var health struct {
		Ready           bool   `json:"ready"`
		GoVersion       string `json:"goVersion"`
		ContractVersion int    `json:"contractVersion"`
	}
	if err := json.Unmarshal(response.Result, &health); err != nil || !health.Ready || health.GoVersion == "" || health.ContractVersion != 1 {
		t.Fatalf("saúde não descreve core Go ativo: %+v err=%v", health, err)
	}
	if err := e.store.Put("test", "persisted", map[string]string{"value": "survives-close"}); err != nil {
		t.Fatal(err)
	}
	e.Close()

	restarted := NewEngine()
	if err := restarted.Start(dir); err != nil {
		t.Fatal(err)
	}
	defer restarted.Close()
	var persisted map[string]string
	if err := restarted.store.Get("test", "persisted", &persisted); err != nil || persisted["value"] != "survives-close" {
		t.Fatalf("store do Engine não persistiu após reinicialização: %+v err=%v", persisted, err)
	}
	restarted.Close()
}

func TestEngineRejectsCallsBeforeStartAndAfterClose(t *testing.T) {
	e := NewEngine()
	assertEngineError(t, e.Call(`{"version":1,"id":"early","method":"system.health","args":{}}`), "engine_unavailable")
	if err := e.Start(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	e.Close()
	assertEngineError(t, e.Call(`{"version":1,"id":"late","method":"system.health","args":{}}`), "engine_unavailable")
	if err := e.Start(t.TempDir()); err == nil {
		t.Fatal("engine encerrado não pode ser reiniciado")
	}
}

func TestMobileAccountsHandlersUseSharedServicesAndKeepMALUnconfigured(t *testing.T) {
	e := NewEngine()
	if err := e.Start(filepath.Join(t.TempDir(), "private")); err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	_ = nextEvent(t, e, time.Second)
	stopHost := make(chan struct{})
	defer close(stopHost)
	go func() {
		for {
			select {
			case <-stopHost:
				return
			default:
			}
			encoded := e.NextEvent(50)
			if encoded == "" {
				continue
			}
			var envelope testEventEnvelope
			if json.Unmarshal([]byte(encoded), &envelope) != nil || envelope.Name != "credentials.request" {
				continue
			}
			var request credentials.Request
			if json.Unmarshal(envelope.Data, &request) == nil {
				e.CompleteCredentialRequest(request.ID, "", "not_found")
			}
		}
	}()

	var response bridge.Response
	if err := json.Unmarshal([]byte(e.Call(`{"version":1,"id":"account-profiles","method":"accounts.profiles","args":{}}`)), &response); err != nil {
		t.Fatal(err)
	}
	var profiles []map[string]any
	if err := json.Unmarshal(response.Result, &profiles); err != nil || response.Error != nil || len(profiles) != 3 {
		t.Fatalf("perfis sem sessão inesperados: result=%s error=%+v err=%v", response.Result, response.Error, err)
	}
	assertEngineError(t, e.Call(`{"version":1,"id":"account-login-mal","method":"accounts.login","args":{"provider":"mal"}}`), "external_configuration_required")
	assertEngineError(t, e.Call(`{"version":1,"id":"account-login-invalid","method":"accounts.login","args":{"provider":"other"}}`), "invalid_arguments")
	if responseError(t, e.Call(`{"version":1,"id":"account-logout-mal","method":"accounts.logout","args":{"provider":"mal"}}`)) != "" {
		t.Fatal("logout idempotente de conta desconectada falhou")
	}
}

func TestAndroidOAuthExternalOpenRequiresTrustedCompletion(t *testing.T) {
	e := NewEngine()
	if err := e.Start(filepath.Join(t.TempDir(), "private")); err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	_ = nextEvent(t, e, time.Second)

	result := make(chan error, 1)
	go func() { result <- e.externalOpen.Open("https://anilist.co/api/v2/oauth/authorize?state=fixture") }()
	requestEvent := nextEvent(t, e, time.Second)
	if requestEvent.Name != "system.browser.open" {
		t.Fatalf("evento nativo inesperado: %+v", requestEvent)
	}
	var request struct {
		ID  string `json:"id"`
		URL string `json:"url"`
	}
	if err := json.Unmarshal(requestEvent.Data, &request); err != nil || request.ID == "" || !strings.HasPrefix(request.URL, "https://anilist.co/") {
		t.Fatalf("ação externa inválida: %+v err=%v", request, err)
	}
	if !e.CompleteExternalOpen(request.ID, "") {
		t.Fatal("host nativo não concluiu a abertura correlacionada")
	}
	if err := <-result; err != nil {
		t.Fatalf("handoff deveria encerrar com sucesso: %v", err)
	}
}

func TestAniListLoginTraversesEngineHostCallbackKeystoreAndProfileFixtures(t *testing.T) {
	profileServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != "Bearer fixture-access-token" {
			t.Errorf("profile request token = %q", got)
		}
		json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{"Viewer": map[string]any{
			"id": 42, "name": "Fixture AniList", "avatar": map[string]string{"large": "https://fixture.invalid/avatar.png"},
			"statistics": map[string]any{"anime": map[string]int{"count": 12, "episodesWatched": 34, "minutesWatched": 567}},
		}}})
	}))
	defer profileServer.Close()

	probe, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	listenAddress := probe.Addr().String()
	port := probe.Addr().(*net.TCPAddr).Port
	probe.Close()
	redirect := "http://localhost:" + strconv.Itoa(port)

	e := NewEngine()
	if err := e.Start(filepath.Join(t.TempDir(), "private")); err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	_ = nextEvent(t, e, time.Second)
	e.accounts.AniListListenAddr = listenAddress
	e.metadata.URL = profileServer.URL
	e.metadata.Client.HTTP = profileServer.Client()

	storedCredentials := make(map[string]string)
	stopHost := make(chan struct{})
	defer close(stopHost)
	callbackResult := make(chan error, 1)
	go func() {
		for {
			select {
			case <-stopHost:
				return
			default:
			}
			encoded := e.NextEvent(50)
			if encoded == "" {
				continue
			}
			var event testEventEnvelope
			if json.Unmarshal([]byte(encoded), &event) != nil {
				continue
			}
			if event.Name == "system.browser.open" {
				var request struct {
					ID  string `json:"id"`
					URL string `json:"url"`
				}
				if json.Unmarshal(event.Data, &request) != nil {
					callbackResult <- errors.New("invalid browser event")
					return
				}
				authorize, parseErr := url.Parse(request.URL)
				if parseErr != nil || authorize.Query().Get("client_id") == "" || authorize.Query().Has("redirect_uri") || authorize.Query().Has("state") {
					callbackResult <- fmt.Errorf("URL de autorização AniList fora do contrato: %s", request.URL)
					return
				}
				if !e.CompleteExternalOpen(request.ID, "") {
					callbackResult <- errors.New("external open completion rejected")
					return
				}
				go func() { callbackResult <- completeAniListCallbackFixture(redirect) }()
				continue
			}
			if event.Name != "credentials.request" {
				continue
			}
			var request credentials.Request
			if json.Unmarshal(event.Data, &request) != nil {
				continue
			}
			value, code := "", ""
			switch request.Operation {
			case "get":
				value = storedCredentials[request.Key]
				if value == "" {
					code = "not_found"
				}
			case "set":
				storedCredentials[request.Key] = request.Value
			case "delete":
				delete(storedCredentials, request.Key)
			}
			e.CompleteCredentialRequest(request.ID, value, code)
		}
	}()

	raw := e.Call(`{"version":1,"id":"anilist-login-fixture","method":"accounts.login","args":{"provider":"anilist"}}`)
	var response bridge.Response
	if err := json.Unmarshal([]byte(raw), &response); err != nil || response.Error != nil {
		t.Fatalf("bridge login falhou: response=%+v err=%v raw=%s", response, err, raw)
	}
	select {
	case err := <-callbackResult:
		if err != nil {
			t.Fatalf("browser callback fixture falhou: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("callback fixture não foi concluído")
	}
	var profiles []struct {
		Provider  string `json:"provider"`
		Connected bool   `json:"connected"`
		Name      string `json:"name"`
	}
	if err := json.Unmarshal(response.Result, &profiles); err != nil || len(profiles) != 3 || !profiles[0].Connected || profiles[0].Name != "Fixture AniList" {
		t.Fatalf("perfil AniList fixture não chegou ao bridge: result=%s err=%v", response.Result, err)
	}
	if strings.Contains(string(response.Result), "fixture-access-token") {
		t.Fatal("token OAuth vazou na resposta acessível à UI")
	}
	if storedCredentials["oauth:anilist"] == "" {
		t.Fatal("token não foi persistido pelo broker nativo de fixture")
	}
}

// completeAniListCallbackFixture reproduz o navegador que volta do AniList: lê
// a página do retorno local, que embute o state desta tentativa, e envia o
// POST /token que o script da página faria.
func completeAniListCallbackFixture(callback string) error {
	page, err := http.Get(callback + "/")
	if err != nil {
		return err
	}
	body, err := io.ReadAll(page.Body)
	page.Body.Close()
	if err != nil {
		return err
	}
	_, script, found := strings.Cut(string(body), "const s=")
	encoded, _, terminated := strings.Cut(script, ";")
	var state string
	if !found || !terminated || json.Unmarshal([]byte(encoded), &state) != nil || state == "" {
		return errors.New("página de retorno AniList sem o state da tentativa")
	}
	response, err := http.PostForm(callback+"/token", url.Values{"state": {state}, "access_token": {"fixture-access-token"}})
	if err != nil {
		return err
	}
	io.Copy(io.Discard, response.Body)
	response.Body.Close()
	if response.StatusCode != http.StatusNoContent {
		return fmt.Errorf("AniList callback HTTP status %d", response.StatusCode)
	}
	return nil
}

func TestCatalogDiscoverUsesSharedMetadataAndReturnsMappedAnime(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("metadata method = %s", r.Method)
		}
		json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{
			"trending": map[string]any{"media": []any{map[string]any{
				"id": 701, "idMal": 1701, "title": map[string]string{"romaji": "Fixture Anime", "english": "Fixture Anime", "native": "試験アニメ"},
				"coverImage": map[string]string{"extraLarge": "https://fixture.invalid/cover.jpg"}, "averageScore": 83, "episodes": 12,
				"format": "TV", "startDate": map[string]int{"year": 2026},
			}}},
			"seasonal": map[string]any{"media": []any{}},
		}})
	}))
	defer server.Close()
	e := NewEngine()
	if err := e.Start(filepath.Join(t.TempDir(), "private")); err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	_ = nextEvent(t, e, time.Second)
	e.metadata.URL = server.URL
	e.metadata.Client.HTTP = server.Client()

	var response bridge.Response
	if err := json.Unmarshal([]byte(e.Call(`{"version":1,"id":"discover-fixture","method":"catalog.discover","args":{}}`)), &response); err != nil {
		t.Fatal(err)
	}
	if response.Error != nil {
		t.Fatalf("catalog discovery failed: %+v", response.Error)
	}
	var discovery struct {
		Trending []struct {
			Title        string `json:"title"`
			AniListID    int    `json:"anilistId"`
			MALID        int    `json:"malId"`
			Cover        string `json:"cover"`
			EpisodeCount int    `json:"episodeCount"`
			Year         int    `json:"year"`
		} `json:"trending"`
		Seasonal []any  `json:"seasonal"`
		Warning  string `json:"warning"`
	}
	if err := json.Unmarshal(response.Result, &discovery); err != nil {
		t.Fatal(err)
	}
	if len(discovery.Trending) != 1 || discovery.Trending[0].Title != "Fixture Anime" || discovery.Trending[0].AniListID != 701 || discovery.Trending[0].MALID != 1701 || discovery.Trending[0].EpisodeCount != 12 || discovery.Trending[0].Year != 2026 || len(discovery.Seasonal) != 0 || discovery.Warning != "" {
		t.Fatalf("discovery mapping unexpected: %+v", discovery)
	}
}

func TestCatalogSearchRejectsInvalidArguments(t *testing.T) {
	e := NewEngine()
	if err := e.Start(filepath.Join(t.TempDir(), "private")); err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	_ = nextEvent(t, e, time.Second)
	assertEngineError(t, e.Call(`{"version":1,"id":"search-invalid","method":"catalog.search","args":{"query":"  ","page":1}}`), "invalid_arguments")
}

type mobileSearchFixtureProvider struct {
	query  string
	page   int
	detail domain.Detail
}

func (p *mobileSearchFixtureProvider) Name() string { return "fixture" }
func (p *mobileSearchFixtureProvider) Search(_ context.Context, query string, page int) (domain.SearchResult, error) {
	p.query, p.page = query, page
	return domain.SearchResult{Items: []domain.Anime{{ID: "fixture-1", Provider: p.Name(), Title: "Fixture Anime"}}, Page: page, HasNext: true}, nil
}
func (p *mobileSearchFixtureProvider) Details(_ context.Context, anime domain.Anime) (domain.Detail, error) {
	if p.detail.Anime.ID == "" {
		return domain.Detail{}, errors.New("fixture details are empty")
	}
	return p.detail, nil
}
func (*mobileSearchFixtureProvider) Resolve(context.Context, domain.Episode) ([]domain.Stream, error) {
	return nil, errors.New("not used by search fixture")
}

func TestCatalogSearchReusesSharedIdentityRulesAndReturnsPage(t *testing.T) {
	metadataServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("metadata method = %s", r.Method)
		}
		json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{"r0": map[string]any{"media": []any{}}}})
	}))
	defer metadataServer.Close()
	e := NewEngine()
	if err := e.Start(filepath.Join(t.TempDir(), "private")); err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	_ = nextEvent(t, e, time.Second)
	e.metadata.URL = metadataServer.URL
	e.metadata.Client.HTTP = metadataServer.Client()
	e.metadata.Gate.Interval = 0
	fixtureProvider := &mobileSearchFixtureProvider{}
	e.catalog = &providers.Catalog{Providers: []domain.AnimeProvider{fixtureProvider}, Store: e.store}

	var response bridge.Response
	if err := json.Unmarshal([]byte(e.Call(`{"version":1,"id":"search-fixture","method":"catalog.search","args":{"query":"Fixture Anime","page":2}}`)), &response); err != nil {
		t.Fatal(err)
	}
	if response.Error != nil {
		t.Fatalf("catalog search failed: %+v", response.Error)
	}
	var result domain.SearchResult
	if err := json.Unmarshal(response.Result, &result); err != nil {
		t.Fatal(err)
	}
	if fixtureProvider.query != "Fixture Anime" || fixtureProvider.page != 2 || result.Page != 2 || !result.HasNext || len(result.Items) != 1 || result.Items[0].ID != "fixture-1" {
		t.Fatalf("search result did not preserve query/page: provider=%+v result=%+v", fixtureProvider, result)
	}
	if !containsWarning(result.Warnings, "A disponibilidade dos episódios não foi validada no Android.") {
		t.Fatalf("unverified E1 availability must be explicit: %+v", result.Warnings)
	}
}

func TestCatalogDetailsPreservesProviderAndEpisodeSeason(t *testing.T) {
	e := NewEngine()
	if err := e.Start(filepath.Join(t.TempDir(), "private")); err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	_ = nextEvent(t, e, time.Second)
	provider := &mobileSearchFixtureProvider{detail: domain.Detail{
		Anime: domain.Anime{ID: "fixture-1", Provider: "fixture", Title: "Fixture Anime"},
		Episodes: []domain.Episode{
			{ID: "e1", AnimeID: "fixture-1", Provider: "fixture", Title: "First", Number: 1, Season: 1},
			{ID: "e2", AnimeID: "fixture-1", Provider: "fixture", Title: "Second", Number: 2, Season: 2},
		},
	}}
	e.catalog = &providers.Catalog{Providers: []domain.AnimeProvider{provider}, Store: e.store}
	var response bridge.Response
	if err := json.Unmarshal([]byte(e.Call(`{"version":1,"id":"details-fixture","method":"catalog.details","args":{"anime":{"id":"fixture-1","provider":"fixture","title":"Fixture Anime"}}}`)), &response); err != nil {
		t.Fatal(err)
	}
	if response.Error != nil {
		t.Fatalf("catalog details failed: %+v", response.Error)
	}
	var result domain.Detail
	if err := json.Unmarshal(response.Result, &result); err != nil {
		t.Fatal(err)
	}
	if result.Anime.ID != "fixture-1" || result.Anime.Provider != "fixture" || len(result.Episodes) != 2 || result.Episodes[0].Season != 1 || result.Episodes[1].Season != 2 {
		t.Fatalf("details lost provider or season data: %+v", result)
	}
}

func TestCatalogDetailsResolvesAniListMetadataCardToProvider(t *testing.T) {
	e := NewEngine()
	if err := e.Start(filepath.Join(t.TempDir(), "private")); err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	_ = nextEvent(t, e, time.Second)
	provider := &mobileSearchFixtureProvider{detail: domain.Detail{
		Anime:    domain.Anime{ID: "fixture-1", Provider: "fixture", Title: "Fixture Anime"},
		Episodes: []domain.Episode{{ID: "e1", AnimeID: "fixture-1", Provider: "fixture", Title: "First", Number: 1, Season: 1}},
	}}
	e.catalog = &providers.Catalog{Providers: []domain.AnimeProvider{provider}, Store: e.store}
	var response bridge.Response
	if err := json.Unmarshal([]byte(e.Call(`{"version":1,"id":"details-anilist","method":"catalog.details","args":{"anime":{"id":"701","provider":"anilist","title":"Fixture Anime","anilistId":701}}}`)), &response); err != nil {
		t.Fatal(err)
	}
	if response.Error != nil {
		t.Fatalf("AniList metadata card should resolve through catalog: %+v", response.Error)
	}
	var result domain.Detail
	if err := json.Unmarshal(response.Result, &result); err != nil {
		t.Fatal(err)
	}
	if result.Anime.Provider != "fixture" || result.Anime.AniListID != 701 || len(result.Episodes) != 1 {
		t.Fatalf("provider details were not annotated with metadata identity: %+v", result)
	}
}

func TestCatalogDetailsRejectsMissingIdentity(t *testing.T) {
	e := NewEngine()
	if err := e.Start(filepath.Join(t.TempDir(), "private")); err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	_ = nextEvent(t, e, time.Second)
	assertEngineError(t, e.Call(`{"version":1,"id":"details-invalid","method":"catalog.details","args":{"anime":{"title":"No ID"}}}`), "invalid_arguments")
}

func TestLibraryFavoriteRoundTripUsesCanonicalKeyAndDropsAvailability(t *testing.T) {
	e := NewEngine()
	dataDir := filepath.Join(t.TempDir(), "private")
	if err := e.Start(dataDir); err != nil {
		t.Fatal(err)
	}
	_ = nextEvent(t, e, time.Second)
	defer func() { e.Close() }()
	e.catalog = &providers.Catalog{Providers: []domain.AnimeProvider{&mobileSearchFixtureProvider{}}, Store: e.store}
	var response bridge.Response
	if err := json.Unmarshal([]byte(e.Call(`{"version":1,"id":"library-empty","method":"library.get","args":{}}`)), &response); err != nil || response.Error != nil {
		t.Fatalf("library.get failed: response=%+v error=%+v err=%v", response, response.Error, err)
	}
	anime := domain.Anime{ID: "fixture-1", Provider: "fixture", Title: "Fixture Anime", Availability: &domain.PlaybackAvailability{MaxHeight: 1080, SampleEpisode: "E1"}}
	payload, _ := json.Marshal(map[string]any{"version": 1, "id": "library-add", "method": "library.favorite", "args": map[string]any{"anime": anime, "enabled": true}})
	if err := json.Unmarshal([]byte(e.Call(string(payload))), &response); err != nil || response.Error != nil {
		t.Fatalf("library.favorite add failed: response=%+v err=%v", response, err)
	}
	var saved []domain.Anime
	if err := json.Unmarshal(response.Result, &saved); err != nil || len(saved) != 1 || saved[0].Key() != "fixture:fixture-1" || saved[0].Availability != nil {
		t.Fatalf("saved list contains wrong key or temporary preflight data: %+v err=%v", saved, err)
	}
	e.Close()
	e = NewEngine()
	if err := e.Start(dataDir); err != nil {
		t.Fatal(err)
	}
	_ = nextEvent(t, e, time.Second)
	e.catalog = &providers.Catalog{Providers: []domain.AnimeProvider{&mobileSearchFixtureProvider{}}, Store: e.store}
	if err := json.Unmarshal([]byte(e.Call(`{"version":1,"id":"library-reopened","method":"library.get","args":{}}`)), &response); err != nil || response.Error != nil {
		t.Fatalf("library.get after restart failed: response=%+v err=%v", response, err)
	}
	if err := json.Unmarshal(response.Result, &saved); err != nil || len(saved) != 1 || saved[0].Title != "Fixture Anime" {
		t.Fatalf("favorite did not persist after restart: %+v err=%v", saved, err)
	}
	payload, _ = json.Marshal(map[string]any{"version": 1, "id": "library-remove", "method": "library.favorite", "args": map[string]any{"anime": anime, "enabled": false}})
	if err := json.Unmarshal([]byte(e.Call(string(payload))), &response); err != nil || response.Error != nil {
		t.Fatalf("library.favorite remove failed: response=%+v err=%v", response, err)
	}
	if err := json.Unmarshal(response.Result, &saved); err != nil || len(saved) != 0 {
		t.Fatalf("removed favorite remains in list: %+v err=%v", saved, err)
	}
}

func TestHistoryGetAndRemoveDoesNotCreateProgress(t *testing.T) {
	e := NewEngine()
	if err := e.Start(filepath.Join(t.TempDir(), "private")); err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	_ = nextEvent(t, e, time.Second)
	entry := domain.History{Anime: domain.Anime{ID: "fixture-1", Provider: "fixture", Title: "Fixture Anime"}, Episode: domain.Episode{ID: "episode-1", Provider: "fixture", Number: 1}, Position: 123, Updated: 1}
	if err := e.store.Put("history", entry.Anime.Key(), entry); err != nil {
		t.Fatal(err)
	}
	var response bridge.Response
	if err := json.Unmarshal([]byte(e.Call(`{"version":1,"id":"history-get","method":"history.get","args":{}}`)), &response); err != nil || response.Error != nil {
		t.Fatalf("history.get failed: response=%+v error=%+v err=%v", response, response.Error, err)
	}
	var history []struct {
		Key string `json:"key"`
		domain.History
	}
	if err := json.Unmarshal(response.Result, &history); err != nil || len(history) != 1 || history[0].Key != "fixture:fixture-1" || history[0].Position != 123 {
		t.Fatalf("history changed or disappeared: %+v err=%v", history, err)
	}
	if err := json.Unmarshal([]byte(e.Call(`{"version":1,"id":"history-remove","method":"history.remove","args":{"key":"fixture:fixture-1"}}`)), &response); err != nil || response.Error != nil {
		t.Fatalf("history.remove failed: response=%+v err=%v", response, err)
	}
	if err := json.Unmarshal(response.Result, &history); err != nil || len(history) != 0 {
		t.Fatalf("history item was not removed: %+v err=%v", history, err)
	}
}

func TestCredentialStoreRoundTripUsesNativeHostRequestsNotWebMethods(t *testing.T) {
	e := NewEngine()
	if err := e.Start(filepath.Join(t.TempDir(), "private")); err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	_ = e.NextEvent(10)

	writeResult := make(chan error, 1)
	go func() { writeResult <- e.CredentialSet("anilist", "fixture-token") }()
	request := receiveCredentialRequest(t, e)
	if request.Operation != "set" || request.Key != "anilist" || request.Value != "fixture-token" {
		t.Fatalf("unexpected Go-to-host credential request: %+v", request)
	}
	if !e.CompleteCredentialRequest(request.ID, "", "") {
		t.Fatal("trusted host could not complete credential operation")
	}
	if err := <-writeResult; err != nil {
		t.Fatalf("credential set failed: %v", err)
	}

	readResult := make(chan struct {
		value string
		err   error
	}, 1)
	go func() {
		value, err := e.CredentialGet("anilist")
		readResult <- struct {
			value string
			err   error
		}{value, err}
	}()
	request = receiveCredentialRequest(t, e)
	if request.Operation != "get" || request.Value != "" {
		t.Fatalf("unexpected Go-to-host get request: %+v", request)
	}
	if !e.CompleteCredentialRequest(request.ID, "fixture-token", "") {
		t.Fatal("trusted host could not complete credential read")
	}
	if result := <-readResult; result.err != nil || result.value != "fixture-token" {
		t.Fatalf("credential read failed: %+v", result)
	}

	assertEngineError(t, e.Call(`{"version":1,"id":"vault-not-web","method":"credentials.get","args":{"key":"anilist"}}`), "method_not_allowed")
}

func receiveCredentialRequest(t *testing.T, e *Engine) credentials.Request {
	t.Helper()
	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		event := e.NextEvent(100)
		if event == "" {
			continue
		}
		var envelope struct {
			Name string              `json:"name"`
			Data credentials.Request `json:"data"`
		}
		if err := json.Unmarshal([]byte(event), &envelope); err != nil {
			t.Fatal(err)
		}
		if envelope.Name == "credentials.request" {
			return envelope.Data
		}
	}
	t.Fatal("timed out waiting for native credential request")
	return credentials.Request{}
}

func TestEngineCancelPropagatesToOperation(t *testing.T) {
	e := NewEngine()
	if err := e.Start(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	started := make(chan struct{})
	if err := e.dispatcher.Register("test.wait", func(ctx context.Context, _ json.RawMessage) (any, *bridge.BridgeError) {
		close(started)
		<-ctx.Done()
		return nil, &bridge.BridgeError{Code: "cancelled", Message: "cancelled"}
	}); err != nil {
		t.Fatal(err)
	}
	done := make(chan string, 1)
	go func() { done <- e.Call(`{"version":1,"id":"wait-1","method":"test.wait","args":{}}`) }()
	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("operação não começou")
	}
	e.Cancel("wait-1")
	select {
	case raw := <-done:
		assertEngineError(t, raw, "cancelled")
	case <-time.After(time.Second):
		t.Fatal("cancelamento não concluiu a operação")
	}
	e.Close()
}

func TestEngineCancelIsAvailableThroughBridgeMethod(t *testing.T) {
	e := NewEngine()
	if err := e.Start(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	started := make(chan struct{})
	if err := e.dispatcher.Register("test.wait", func(ctx context.Context, _ json.RawMessage) (any, *bridge.BridgeError) {
		close(started)
		<-ctx.Done()
		return nil, &bridge.BridgeError{Code: "cancelled", Message: "cancelled"}
	}); err != nil {
		t.Fatal(err)
	}
	targetDone := make(chan string, 1)
	go func() { targetDone <- e.Call(`{"version":1,"id":"target-1","method":"test.wait","args":{}}`) }()
	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("operação alvo não começou")
	}
	var cancelResponse bridge.Response
	if err := json.Unmarshal([]byte(e.Call(`{"version":1,"id":"cancel-1","method":"system.cancel","args":{"id":"target-1"}}`)), &cancelResponse); err != nil {
		t.Fatal(err)
	}
	if cancelResponse.Error != nil {
		t.Fatalf("método cancel retornou erro: %+v", cancelResponse.Error)
	}
	var result struct {
		Cancelled bool `json:"cancelled"`
	}
	if err := json.Unmarshal(cancelResponse.Result, &result); err != nil || !result.Cancelled {
		t.Fatalf("cancelamento não confirmado: %+v err=%v", result, err)
	}
	select {
	case raw := <-targetDone:
		assertEngineError(t, raw, "cancelled")
	case <-time.After(time.Second):
		t.Fatal("operação alvo não recebeu cancelamento")
	}
	e.Close()
}

func TestMobileSettingsUsePrivateDownloadsAndPersistValidatedValues(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "mobile-private")
	e := NewEngine()
	if err := e.Start(dir); err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	var readResponse bridge.Response
	if err := json.Unmarshal([]byte(e.Call(`{"version":1,"id":"settings-read","method":"settings.get","args":{}}`)), &readResponse); err != nil {
		t.Fatal(err)
	}
	if readResponse.Error != nil {
		t.Fatalf("settings.get falhou: %+v", readResponse.Error)
	}
	var settings struct {
		Theme        string `json:"theme"`
		DownloadsDir string `json:"downloadsDir"`
		PlayerMode   string `json:"playerMode"`
		PlayerPath   string `json:"playerPath"`
	}
	if err := json.Unmarshal(readResponse.Result, &settings); err != nil {
		t.Fatal(err)
	}
	wantDownloads := filepath.Join(dir, "downloads")
	if settings.Theme != "system" || settings.PlayerMode != "mpv" || settings.DownloadsDir != wantDownloads {
		t.Fatalf("defaults mobile inesperados: %+v; downloads esperados %q", settings, wantDownloads)
	}

	input := `{"uiScale":1.25,"theme":"dark","playerMode":"mpv","playerPath":"C:/player.exe","downloadsDir":"C:/Users/caos/Downloads","concurrent":3,"autoClose":true,"autoCloseMs":2000,"autoplay":false,"audio":"dublado","discord":false,"width":0,"height":0,"x":0,"y":0}`
	if response := e.Call(`{"version":1,"id":"settings-save","method":"settings.save","args":` + input + `}`); responseError(t, response) != "" {
		t.Fatalf("settings.save falhou: %s", response)
	}
	if event := nextEvent(t, e, time.Second); event.Name != "system.ready" {
		t.Fatalf("primeiro evento inesperado: %+v", event)
	}
	if event := nextEvent(t, e, time.Second); event.Name != "settings.updated" {
		t.Fatalf("evento de persistência não foi emitido: %+v", event)
	}
	e.Close()

	restarted := NewEngine()
	if err := restarted.Start(dir); err != nil {
		t.Fatal(err)
	}
	var savedResponse bridge.Response
	if err := json.Unmarshal([]byte(restarted.Call(`{"version":1,"id":"settings-read-again","method":"settings.get","args":{}}`)), &savedResponse); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(savedResponse.Result, &settings); err != nil {
		t.Fatal(err)
	}
	if settings.Theme != "dark" || settings.DownloadsDir != wantDownloads || settings.PlayerPath != "" {
		t.Fatalf("preferências não persistidas ou caminho externo aceito: %+v", settings)
	}
	assertEngineError(t, restarted.Call(`{"version":1,"id":"bad-settings","method":"settings.save","args":{"theme":"ultraviolet"}}`), "invalid_arguments")
	assertEngineError(t, restarted.Call(`{"version":1,"id":"custom-player","method":"settings.save","args":{"theme":"dark","uiScale":1,"playerMode":"custom","concurrent":2,"autoCloseMs":0,"audio":"legendado"}}`), "unsupported_capability")
	restarted.Close()
}

func TestCancelledMobileSettingsSaveWaitingForSerialLockDoesNotWrite(t *testing.T) {
	e := NewEngine()
	if err := e.Start(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	e.settingsMu.Lock()
	done := make(chan string, 1)
	go func() {
		done <- e.Call(`{"version":1,"id":"settings-wait","method":"settings.save","args":{"theme":"dark","uiScale":1,"playerMode":"mpv","concurrent":2,"autoCloseMs":0,"audio":"legendado"}}`)
	}()
	deadline := time.Now().Add(time.Second)
	for {
		e.mu.Lock()
		_, registered := e.operations["settings-wait"]
		e.mu.Unlock()
		if registered {
			break
		}
		if time.Now().After(deadline) {
			e.settingsMu.Unlock()
			t.Fatal("gravação cancelável não foi registrada")
		}
		time.Sleep(time.Millisecond)
	}
	e.Cancel("settings-wait")
	e.settingsMu.Unlock()
	select {
	case raw := <-done:
		assertEngineError(t, raw, "cancelled")
	case <-time.After(time.Second):
		t.Fatal("gravação não respeitou cancelamento")
	}
	var saved map[string]any
	if err := e.store.Get("settings", "app", &saved); err == nil {
		t.Fatalf("gravação cancelada alterou as configurações: %+v", saved)
	}
}

func responseError(t *testing.T, raw string) string {
	t.Helper()
	var response bridge.Response
	if err := json.Unmarshal([]byte(raw), &response); err != nil {
		t.Fatal(err)
	}
	if response.Error == nil {
		return ""
	}
	return response.Error.Code + ": " + response.Error.Message
}

func TestEngineDeliversGoEventsAfterStartAndHealthCall(t *testing.T) {
	e := NewEngine()
	if err := e.Start(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	ready := nextEvent(t, e, time.Second)
	if ready.Name != "system.ready" || ready.Sequence != 1 {
		t.Fatalf("evento inicial inesperado: %+v", ready)
	}
	assertEngineErrorAbsent(t, e.Call(`{"version":1,"id":"event-health","method":"system.health","args":{}}`))
	checked := nextEvent(t, e, time.Second)
	if checked.Name != "system.health.checked" || checked.Sequence != 2 {
		t.Fatalf("evento de saúde inesperado: %+v", checked)
	}
	e.Close()
}

func TestNextEventReturnsAfterTimeoutOrEngineClose(t *testing.T) {
	e := NewEngine()
	if err := e.Start(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	_ = nextEvent(t, e, time.Second)
	if got := e.NextEvent(10); got != "" {
		t.Fatalf("sem evento, esperava string vazia; recebeu %q", got)
	}
	done := make(chan string, 1)
	go func() { done <- e.NextEvent(30000) }()
	time.Sleep(10 * time.Millisecond)
	e.Close()
	select {
	case got := <-done:
		if got != "" {
			t.Fatalf("engine encerrado retornou evento inesperado: %q", got)
		}
	case <-time.After(time.Second):
		t.Fatal("encerrar engine não liberou a espera de evento")
	}
}

type testEventEnvelope struct {
	Version  int             `json:"version"`
	Sequence uint64          `json:"sequence"`
	Name     string          `json:"name"`
	Data     json.RawMessage `json:"data"`
}

func nextEvent(t *testing.T, e *Engine, timeout time.Duration) testEventEnvelope {
	t.Helper()
	done := make(chan string, 1)
	go func() { done <- e.NextEvent(timeout.Milliseconds()) }()
	select {
	case raw := <-done:
		var event testEventEnvelope
		if err := json.Unmarshal([]byte(raw), &event); err != nil {
			t.Fatalf("evento JSON inválido %q: %v", raw, err)
		}
		return event
	case <-time.After(timeout):
		t.Fatal("evento Go não chegou no prazo")
		return testEventEnvelope{}
	}
}

func assertEngineErrorAbsent(t *testing.T, raw string) {
	t.Helper()
	var response bridge.Response
	if err := json.Unmarshal([]byte(raw), &response); err != nil {
		t.Fatal(err)
	}
	if response.Error != nil {
		t.Fatalf("chamada de saúde falhou: %+v", response.Error)
	}
}

func assertEngineError(t *testing.T, raw, want string) {
	t.Helper()
	var response bridge.Response
	if err := json.Unmarshal([]byte(raw), &response); err != nil {
		t.Fatal(err)
	}
	if response.Error == nil || response.Error.Code != want {
		t.Fatalf("erro esperado %q, resposta: %+v", want, response)
	}
}
