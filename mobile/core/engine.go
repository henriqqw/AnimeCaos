package mobile

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/henriqqw/animecaos/internal/catalogsearch"
	"github.com/henriqqw/animecaos/internal/domain"
	"github.com/henriqqw/animecaos/internal/integrations"
	"github.com/henriqqw/animecaos/internal/netx"
	"github.com/henriqqw/animecaos/internal/providers"
	"github.com/henriqqw/animecaos/internal/store"
	"github.com/henriqqw/animecaos/mobile/bridge"
	"github.com/henriqqw/animecaos/mobile/credentials"
	"github.com/henriqqw/animecaos/mobile/nativeactions"
)

// Engine is the narrow Java-bindable entrypoint. It deliberately contains no
// Wails or desktop process integrations.
type Engine struct {
	mu           sync.Mutex
	dispatcher   *bridge.Dispatcher
	credentials  *credentials.Broker
	externalOpen *nativeactions.ExternalOpener
	accounts     *integrations.Accounts
	metadata     *integrations.Metadata
	catalog      *providers.Catalog
	root         context.Context
	cancelRoot   context.CancelFunc
	operations   map[string]context.CancelFunc
	operationsWG sync.WaitGroup
	events       chan string
	sequence     uint64
	dataDir      string
	store        *store.Store
	settingsMu   sync.Mutex
	started      bool
	closed       bool
}

func NewEngine() *Engine {
	engine := &Engine{
		dispatcher: bridge.NewDispatcher(64 * 1024),
		operations: make(map[string]context.CancelFunc),
		events:     make(chan string, 64),
	}
	_ = engine.dispatcher.Register("system.health", engine.health)
	_ = engine.dispatcher.Register("system.cancel", engine.cancelOperation)
	_ = engine.dispatcher.Register("settings.get", engine.getMobileSettings)
	_ = engine.dispatcher.Register("settings.save", engine.saveMobileSettings)
	engine.credentials = credentials.NewBroker(func(request credentials.Request) error {
		if !engine.emitEvent("credentials.request", request) {
			return errors.New("host nativo não está aceitando credenciais")
		}
		return nil
	}, 30*time.Second)
	engine.externalOpen = nativeactions.NewExternalOpener(func(request nativeactions.ExternalOpenRequest) error {
		if !engine.emitEvent("system.browser.open", request) {
			return errors.New("host nativo não está aceitando abertura do navegador")
		}
		return nil
	}, 30*time.Second)
	_ = engine.dispatcher.Register("accounts.profiles", engine.accountProfiles)
	_ = engine.dispatcher.Register("accounts.login", engine.accountLogin)
	_ = engine.dispatcher.Register("accounts.logout", engine.accountLogout)
	_ = engine.dispatcher.Register("accounts.profile", engine.accountProfile)
	_ = engine.dispatcher.Register("catalog.discover", engine.catalogDiscover)
	_ = engine.dispatcher.Register("catalog.search", engine.catalogSearch)
	_ = engine.dispatcher.Register("catalog.details", engine.catalogDetails)
	_ = engine.dispatcher.Register("library.get", engine.libraryGet)
	_ = engine.dispatcher.Register("library.favorite", engine.libraryFavorite)
	_ = engine.dispatcher.Register("history.get", engine.historyGet)
	_ = engine.dispatcher.Register("history.remove", engine.historyRemove)
	return engine
}

func (e *Engine) Start(dataDir string) error {
	if dataDir == "" {
		return errors.New("diretório privado do aplicativo é obrigatório")
	}
	e.mu.Lock()
	if e.closed {
		e.mu.Unlock()
		return errors.New("engine encerrado")
	}
	if e.started {
		e.mu.Unlock()
		if e.dataDir == dataDir {
			return nil
		}
		return errors.New("engine já iniciado em outro diretório")
	}
	dataStore, err := store.OpenMobile(dataDir)
	if err != nil {
		e.mu.Unlock()
		return fmt.Errorf("abrir dados privados mobile: %w", err)
	}
	client := netx.New()
	metadata := integrations.NewMetadata(client, dataStore)
	catalog := &providers.Catalog{Providers: []domain.AnimeProvider{
		providers.NewAnimeFire(client),
		providers.NewSushiAnimes(client),
		providers.NewOnlineCC(client),
		providers.NewOtakulogia(client),
	}, Store: dataStore}
	accounts := integrations.NewAccountsWithCredentialsAndOpen(dataStore, metadata, e.credentials, e.externalOpen.Open)
	accounts.ReturnToAppURL = "animecaos://oauth/complete"
	e.root, e.cancelRoot = context.WithCancel(context.Background())
	e.dataDir = dataDir
	e.store = dataStore
	e.metadata = metadata
	e.catalog = catalog
	e.accounts = accounts
	e.started = true
	e.mu.Unlock()
	e.emitEvent("system.ready", map[string]bool{"ready": true})
	return nil
}

// Call accepts one versioned JSON request and returns one correlated JSON
// response. Kotlin must call it on an I/O executor, not the UI thread.
func (e *Engine) Call(payload string) string {
	var request bridge.Request
	_ = json.Unmarshal([]byte(payload), &request)
	e.mu.Lock()
	if e.closed || !e.started {
		e.mu.Unlock()
		return string(bridge.ErrorResponse(request.ID, "engine_unavailable", "engine mobile não iniciado"))
	}
	if request.ID != "" {
		if _, exists := e.operations[request.ID]; exists {
			e.mu.Unlock()
			return string(bridge.ErrorResponse(request.ID, "duplicate_operation", "id de operação já está em uso"))
		}
	}
	ctx, cancel := context.WithCancel(e.root)
	if request.ID != "" {
		e.operations[request.ID] = cancel
	}
	e.operationsWG.Add(1)
	e.mu.Unlock()
	defer func() {
		cancel()
		e.mu.Lock()
		delete(e.operations, request.ID)
		e.mu.Unlock()
		e.operationsWG.Done()
	}()
	return string(e.dispatcher.Dispatch(ctx, []byte(payload)))
}

func (e *Engine) Cancel(id string) {
	e.mu.Lock()
	cancel := e.operations[id]
	e.mu.Unlock()
	if cancel != nil {
		cancel()
	}
}

// CompleteCredentialRequest is called only by the trusted Android host after
// encrypting/decrypting an item with Android Keystore. It is not a bridge
// method and is never exposed to the WebView.
func (e *Engine) CompleteCredentialRequest(id, value, code string) bool {
	if len(id) > 128 || len(value) > 48*1024 || len(code) > 32 {
		return false
	}
	return e.credentials.Complete(id, value, code)
}

// CompleteExternalOpen is called only by the trusted Android host after it
// dispatches an allowed OAuth URL through Custom Tabs.
func (e *Engine) CompleteExternalOpen(id, code string) bool {
	if len(id) > 128 || len(code) > 32 {
		return false
	}
	return e.externalOpen.Complete(id, code)
}

// CredentialGet, CredentialSet, and CredentialDelete are host-side accessors
// for native integration and instrumentation. Product services should use
// the injected securestore.Store directly. These methods are not dispatcher
// allowlist operations, so the React bridge cannot invoke them.
func (e *Engine) CredentialGet(key string) (string, error) {
	return e.credentials.Get(key)
}

func (e *Engine) CredentialSet(key, value string) error {
	return e.credentials.Set(key, value)
}

func (e *Engine) CredentialDelete(key string) error {
	return e.credentials.Delete(key)
}

// NextEvent blocks for a bounded time waiting for one Go-to-host event. An
// empty string means timeout or shutdown; callers can safely poll again.
func (e *Engine) NextEvent(timeoutMillis int64) string {
	e.mu.Lock()
	if !e.started || e.closed || e.root == nil {
		e.mu.Unlock()
		return ""
	}
	root, events := e.root, e.events
	e.mu.Unlock()
	if timeoutMillis < 0 {
		timeoutMillis = 0
	}
	if timeoutMillis > 60000 {
		timeoutMillis = 60000
	}
	if timeoutMillis == 0 {
		select {
		case event := <-events:
			return event
		default:
			return ""
		}
	}
	timer := time.NewTimer(time.Duration(timeoutMillis) * time.Millisecond)
	defer timer.Stop()
	select {
	case event := <-events:
		return event
	case <-root.Done():
		return ""
	case <-timer.C:
		return ""
	}
}

func (e *Engine) Close() {
	e.mu.Lock()
	if e.closed {
		e.mu.Unlock()
		return
	}
	e.closed = true
	if e.cancelRoot != nil {
		e.cancelRoot()
	}
	e.credentials.Close()
	e.externalOpen.Close()
	for _, cancel := range e.operations {
		cancel()
	}
	e.operations = make(map[string]context.CancelFunc)
	dataStore := e.store
	metadata := e.metadata
	e.mu.Unlock()
	e.operationsWG.Wait()
	if metadata != nil {
		metadata.Close()
	}
	if dataStore != nil {
		_ = dataStore.Close()
	}
}

func (e *Engine) accountProfiles(ctx context.Context, _ json.RawMessage) (any, *bridge.BridgeError) {
	if err := ctx.Err(); err != nil {
		return nil, bridgeFailure("cancelled", "operação cancelada")
	}
	e.mu.Lock()
	accounts := e.accounts
	e.mu.Unlock()
	if accounts == nil {
		return nil, bridgeFailure("engine_unavailable", "integrações de contas não inicializadas")
	}
	return accounts.Profiles(), nil
}

func (e *Engine) accountLogin(ctx context.Context, raw json.RawMessage) (any, *bridge.BridgeError) {
	var args struct {
		Provider string `json:"provider"`
	}
	if json.Unmarshal(raw, &args) != nil || !validAccountProvider(args.Provider) {
		return nil, bridgeFailure("invalid_arguments", "provedor de conta inválido")
	}
	e.mu.Lock()
	accounts := e.accounts
	e.mu.Unlock()
	if accounts == nil {
		return nil, bridgeFailure("engine_unavailable", "integrações de contas não inicializadas")
	}
	if args.Provider == "mal" {
		return nil, bridgeFailure("external_configuration_required", "MAL exige Client ID e Client Secret configurados pelo usuário; o app Android não inclui Client Secret")
	}
	if err := accounts.Login(ctx, args.Provider, integrations.MALClientID); err != nil {
		if ctx.Err() != nil {
			return nil, bridgeFailure("cancelled", "login cancelado")
		}
		return nil, bridgeFailure("account_login_failed", err.Error())
	}
	return accounts.Profiles(), nil
}

func (e *Engine) accountLogout(ctx context.Context, raw json.RawMessage) (any, *bridge.BridgeError) {
	var args struct {
		Provider string `json:"provider"`
	}
	if json.Unmarshal(raw, &args) != nil || !validAccountProvider(args.Provider) {
		return nil, bridgeFailure("invalid_arguments", "provedor de conta inválido")
	}
	e.mu.Lock()
	accounts := e.accounts
	e.mu.Unlock()
	if accounts == nil {
		return nil, bridgeFailure("engine_unavailable", "integrações de contas não inicializadas")
	}
	if err := accounts.Logout(args.Provider); err != nil {
		return nil, bridgeFailure("account_logout_failed", err.Error())
	}
	return accounts.Profiles(), nil
}

func (e *Engine) accountProfile(ctx context.Context, raw json.RawMessage) (any, *bridge.BridgeError) {
	var args struct {
		Provider string `json:"provider"`
	}
	if json.Unmarshal(raw, &args) != nil || !validAccountProvider(args.Provider) {
		return nil, bridgeFailure("invalid_arguments", "provedor de conta inválido")
	}
	e.mu.Lock()
	accounts := e.accounts
	e.mu.Unlock()
	if accounts == nil {
		return nil, bridgeFailure("engine_unavailable", "integrações de contas não inicializadas")
	}
	profile, err := accounts.Profile(ctx, args.Provider, integrations.MALClientID)
	if err != nil {
		return nil, bridgeFailure("account_profile_failed", err.Error())
	}
	return profile, nil
}

func validAccountProvider(provider string) bool {
	return provider == "anilist" || provider == "mal" || provider == "discord"
}

func (e *Engine) catalogDiscover(ctx context.Context, _ json.RawMessage) (any, *bridge.BridgeError) {
	if err := ctx.Err(); err != nil {
		return nil, bridgeFailure("cancelled", "operação cancelada")
	}
	e.mu.Lock()
	metadata := e.metadata
	e.mu.Unlock()
	if metadata == nil {
		return nil, bridgeFailure("engine_unavailable", "catálogo ainda não foi inicializado")
	}
	discovery, err := metadata.Discover(ctx)
	if err != nil {
		if ctx.Err() != nil {
			return nil, bridgeFailure("cancelled", "busca de catálogo cancelada")
		}
		return nil, &bridge.BridgeError{Code: "catalog_unavailable", Message: err.Error(), Retryable: true}
	}
	return discovery, nil
}

func (e *Engine) catalogSearch(ctx context.Context, raw json.RawMessage) (any, *bridge.BridgeError) {
	var args struct {
		Query     string        `json:"query"`
		Page      int           `json:"page"`
		Preferred *domain.Anime `json:"preferred"`
	}
	if json.Unmarshal(raw, &args) != nil || len([]rune(args.Query)) == 0 || len([]rune(args.Query)) > 160 || args.Page < 1 || args.Page > 100 ||
		(args.Preferred != nil && args.Preferred.AniListID <= 0) {
		return nil, bridgeFailure("invalid_arguments", "consulta ou página de busca inválida")
	}
	args.Query = strings.TrimSpace(args.Query)
	if args.Query == "" {
		return nil, bridgeFailure("invalid_arguments", "consulta não pode ficar vazia")
	}
	e.mu.Lock()
	catalog, metadata := e.catalog, e.metadata
	e.mu.Unlock()
	if catalog == nil || metadata == nil {
		return nil, bridgeFailure("engine_unavailable", "catálogo ainda não foi inicializado")
	}
	searchCtx, cancel := context.WithTimeout(ctx, 35*time.Second)
	defer cancel()
	result, err := catalogsearch.Candidates(searchCtx, catalog, metadata, args.Query, args.Page, args.Preferred)
	if err != nil {
		if errors.Is(searchCtx.Err(), context.Canceled) || errors.Is(err, context.Canceled) {
			return nil, bridgeFailure("cancelled", "busca cancelada")
		}
		if errors.Is(searchCtx.Err(), context.DeadlineExceeded) || errors.Is(err, context.DeadlineExceeded) {
			return nil, &bridge.BridgeError{Code: "search_timeout", Message: "a busca excedeu o limite de tempo", Retryable: true}
		}
		return nil, &bridge.BridgeError{Code: "search_unavailable", Message: err.Error(), Retryable: true}
	}
	if !containsWarning(result.Warnings, "A disponibilidade dos episódios não foi validada no Android.") {
		result.Warnings = append(result.Warnings, "A disponibilidade dos episódios não foi validada no Android.")
	}
	return result, nil
}

func (e *Engine) catalogDetails(ctx context.Context, raw json.RawMessage) (any, *bridge.BridgeError) {
	var args struct {
		Anime *domain.Anime `json:"anime"`
	}
	if err := json.Unmarshal(raw, &args); err != nil || args.Anime == nil ||
		strings.TrimSpace(args.Anime.ID) == "" || strings.TrimSpace(args.Anime.Provider) == "" ||
		strings.TrimSpace(args.Anime.Title) == "" || len([]rune(args.Anime.Title)) > 300 {
		return nil, bridgeFailure("invalid_arguments", "anime com id, fonte e título válidos é obrigatório")
	}
	e.mu.Lock()
	catalog := e.catalog
	e.mu.Unlock()
	if catalog == nil {
		return nil, bridgeFailure("engine_unavailable", "catálogo mobile não inicializado")
	}
	if args.Anime.Provider != "anilist" && args.Anime.Provider != "legacy" {
		if _, err := catalog.Provider(args.Anime.Provider); err != nil {
			return nil, bridgeFailure("invalid_arguments", "fonte do anime não permitida")
		}
	}
	detailsCtx, cancel := context.WithTimeout(ctx, 35*time.Second)
	defer cancel()
	result, err := catalog.Details(detailsCtx, *args.Anime)
	if err != nil {
		if errors.Is(detailsCtx.Err(), context.Canceled) || errors.Is(err, context.Canceled) {
			return nil, bridgeFailure("cancelled", "consulta de detalhes cancelada")
		}
		if errors.Is(detailsCtx.Err(), context.DeadlineExceeded) || errors.Is(err, context.DeadlineExceeded) {
			return nil, &bridge.BridgeError{Code: "details_timeout", Message: "os detalhes excederam o limite de tempo", Retryable: true}
		}
		return nil, &bridge.BridgeError{Code: "details_unavailable", Message: err.Error(), Retryable: true}
	}
	return result, nil
}

func (e *Engine) libraryGet(ctx context.Context, _ json.RawMessage) (any, *bridge.BridgeError) {
	if err := ctx.Err(); err != nil {
		return nil, bridgeFailure("cancelled", "leitura da Minha Lista cancelada")
	}
	e.mu.Lock()
	db := e.store
	e.mu.Unlock()
	if db == nil {
		return nil, bridgeFailure("engine_unavailable", "banco mobile não inicializado")
	}
	items, err := store.DecodeList[domain.Anime](db, "watchlist")
	if err != nil {
		return nil, &bridge.BridgeError{Code: "library_unavailable", Message: "não foi possível ler a Minha Lista", Retryable: true}
	}
	if items == nil {
		items = []domain.Anime{}
	}
	return items, nil
}

func (e *Engine) libraryFavorite(ctx context.Context, raw json.RawMessage) (any, *bridge.BridgeError) {
	var args struct {
		Anime   *domain.Anime `json:"anime"`
		Enabled *bool         `json:"enabled"`
	}
	if err := json.Unmarshal(raw, &args); err != nil || args.Anime == nil || args.Enabled == nil ||
		strings.TrimSpace(args.Anime.ID) == "" || strings.TrimSpace(args.Anime.Provider) == "" ||
		strings.TrimSpace(args.Anime.Title) == "" {
		return nil, bridgeFailure("invalid_arguments", "anime e estado de favorito são obrigatórios")
	}
	if err := ctx.Err(); err != nil {
		return nil, bridgeFailure("cancelled", "alteração da Minha Lista cancelada")
	}
	e.mu.Lock()
	db, catalog := e.store, e.catalog
	e.mu.Unlock()
	if db == nil || catalog == nil {
		return nil, bridgeFailure("engine_unavailable", "catálogo mobile não inicializado")
	}
	if args.Anime.Provider != "anilist" && args.Anime.Provider != "legacy" {
		if _, err := catalog.Provider(args.Anime.Provider); err != nil {
			return nil, bridgeFailure("invalid_arguments", "fonte do anime não permitida")
		}
	}
	if *args.Enabled {
		anime := *args.Anime
		anime.Availability = nil
		if err := db.Put("watchlist", anime.Key(), anime); err != nil {
			return nil, &bridge.BridgeError{Code: "library_write_failed", Message: "não foi possível salvar o favorito", Retryable: true}
		}
	} else if err := db.Delete("watchlist", args.Anime.Key()); err != nil {
		return nil, &bridge.BridgeError{Code: "library_write_failed", Message: "não foi possível remover o favorito", Retryable: true}
	}
	return e.libraryGet(ctx, nil)
}

func (e *Engine) historyGet(ctx context.Context, _ json.RawMessage) (any, *bridge.BridgeError) {
	if err := ctx.Err(); err != nil {
		return nil, bridgeFailure("cancelled", "leitura do histórico cancelada")
	}
	e.mu.Lock()
	db := e.store
	e.mu.Unlock()
	if db == nil {
		return nil, bridgeFailure("engine_unavailable", "banco mobile não inicializado")
	}
	items, err := store.DecodeList[domain.History](db, "history")
	if err != nil {
		return nil, &bridge.BridgeError{Code: "history_unavailable", Message: "não foi possível ler o histórico", Retryable: true}
	}
	if items == nil {
		items = []domain.History{}
	}
	withKeys := make([]mobileHistoryItem, 0, len(items))
	for _, item := range items {
		withKeys = append(withKeys, mobileHistoryItem{Key: item.Anime.Key(), History: item})
	}
	return withKeys, nil
}

type mobileHistoryItem struct {
	Key string `json:"key"`
	domain.History
}

func (e *Engine) historyRemove(ctx context.Context, raw json.RawMessage) (any, *bridge.BridgeError) {
	var args struct {
		Key string `json:"key"`
	}
	if err := json.Unmarshal(raw, &args); err != nil || strings.TrimSpace(args.Key) == "" || len([]rune(args.Key)) > 256 {
		return nil, bridgeFailure("invalid_arguments", "chave do histórico inválida")
	}
	if err := ctx.Err(); err != nil {
		return nil, bridgeFailure("cancelled", "remoção do histórico cancelada")
	}
	e.mu.Lock()
	db := e.store
	e.mu.Unlock()
	if db == nil {
		return nil, bridgeFailure("engine_unavailable", "banco mobile não inicializado")
	}
	if err := db.Delete("history", args.Key); err != nil {
		return nil, &bridge.BridgeError{Code: "history_write_failed", Message: "não foi possível remover o item do histórico", Retryable: true}
	}
	return e.historyGet(ctx, nil)
}

func containsWarning(warnings []string, expected string) bool {
	for _, warning := range warnings {
		if warning == expected {
			return true
		}
	}
	return false
}

func bridgeFailure(code, message string) *bridge.BridgeError {
	return &bridge.BridgeError{Code: code, Message: message}
}

func (e *Engine) health(ctx context.Context, _ json.RawMessage) (any, *bridge.BridgeError) {
	if err := ctx.Err(); err != nil {
		return nil, &bridge.BridgeError{Code: "cancelled", Message: "operação cancelada"}
	}
	result := map[string]any{
		"ready":           true,
		"goVersion":       runtime.Version(),
		"contractVersion": bridge.ContractVersion,
	}
	e.emitEvent("system.health.checked", map[string]bool{"ready": true})
	return result, nil
}

func (e *Engine) cancelOperation(ctx context.Context, raw json.RawMessage) (any, *bridge.BridgeError) {
	if err := ctx.Err(); err != nil {
		return nil, &bridge.BridgeError{Code: "cancelled", Message: "operação cancelada"}
	}
	var args struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(raw, &args); err != nil || args.ID == "" {
		return nil, &bridge.BridgeError{Code: "invalid_arguments", Message: "identificador da operação é obrigatório"}
	}
	e.mu.Lock()
	cancel := e.operations[args.ID]
	e.mu.Unlock()
	if cancel == nil {
		return map[string]bool{"cancelled": false}, nil
	}
	cancel()
	return map[string]bool{"cancelled": true}, nil
}

type eventEnvelope struct {
	Version  int    `json:"version"`
	Sequence uint64 `json:"sequence"`
	Name     string `json:"name"`
	Data     any    `json:"data"`
}

func (e *Engine) emitEvent(name string, data any) bool {
	e.mu.Lock()
	if !e.started || e.closed {
		e.mu.Unlock()
		return false
	}
	e.sequence++
	sequence := e.sequence
	e.mu.Unlock()
	encoded, err := json.Marshal(eventEnvelope{Version: bridge.ContractVersion, Sequence: sequence, Name: name, Data: data})
	if err != nil {
		return false
	}
	select {
	case e.events <- string(encoded):
		return true
	default:
		// The UI can recover its current view from the snapshot methods.
		return false
	}
}
