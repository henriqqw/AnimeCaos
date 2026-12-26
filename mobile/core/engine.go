package mobile

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strings"
	"sync"
	"time"

	"github.com/henriqqw/animecaos/internal/backup"
	"github.com/henriqqw/animecaos/internal/catalogsearch"
	"github.com/henriqqw/animecaos/internal/domain"
	"github.com/henriqqw/animecaos/internal/integrations"
	"github.com/henriqqw/animecaos/internal/manga"
	"github.com/henriqqw/animecaos/internal/netx"
	"github.com/henriqqw/animecaos/internal/providers"
	"github.com/henriqqw/animecaos/internal/store"
	"github.com/henriqqw/animecaos/internal/tracking"
	"github.com/henriqqw/animecaos/mobile/bridge"
	"github.com/henriqqw/animecaos/mobile/credentials"
	"github.com/henriqqw/animecaos/mobile/nativeactions"
)

// Engine is the narrow Java-bindable entrypoint. It deliberately contains no
// Wails or desktop process integrations.
type Engine struct {
	mu             sync.Mutex
	dispatcher     *bridge.Dispatcher
	hostDispatcher *bridge.Dispatcher
	credentials    *credentials.Broker
	externalOpen   *nativeactions.ExternalOpener
	accounts       *integrations.Accounts
	metadata       *integrations.Metadata
	catalog        *providers.Catalog
	mangas         *manga.Service
	mangaPages     *mangaPageCache
	root           context.Context
	cancelRoot     context.CancelFunc
	operations     map[string]context.CancelFunc
	operationsWG   sync.WaitGroup
	work           map[string]int // see beginWork
	events         chan string
	sequence       uint64
	dataDir        string
	store          *store.Store
	settingsMu     sync.Mutex
	client         *netx.Client
	tracker        *tracking.Sync
	backups        *backup.Manager
	aniskip        *integrations.AniSkip
	appVersion     string
	releaseURL     string
	mangaQueueMu   sync.Mutex // guards the three fields below and the chapter records
	mangaRunning   bool
	mangaActive    string
	mangaCancel    context.CancelFunc
	started        bool
	closed         bool
}

func NewEngine() *Engine {
	engine := &Engine{
		dispatcher:     bridge.NewDispatcher(64 * 1024),
		hostDispatcher: bridge.NewDispatcher(256 * 1024),
		operations:     make(map[string]context.CancelFunc),
		work:           make(map[string]int),
		events:         make(chan string, 256),
		releaseURL:     latestReleaseURL,
	}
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
	shared := []struct {
		method  string
		handler bridge.Handler
	}{
		{"system.health", engine.health},
		{"system.cancel", engine.cancelOperation},
		{"settings.get", engine.getMobileSettings},
		{"settings.save", engine.saveMobileSettings},
		{"accounts.profiles", engine.accountProfiles},
		{"accounts.login", engine.accountLogin},
		{"accounts.logout", engine.accountLogout},
		{"accounts.profile", engine.accountProfile},
		{"catalog.discover", engine.catalogDiscover},
		{"catalog.browse", engine.catalogBrowse},
		{"catalog.search", engine.catalogSearch},
		{"catalog.details", engine.catalogDetails},
		{"library.get", engine.libraryGet},
		{"library.favorite", engine.libraryFavorite},
		{"history.get", engine.historyGet},
		{"history.remove", engine.historyRemove},
		{"download.list", engine.downloadList},
		{"download.enqueue", engine.downloadEnqueue},
		{"download.remove", engine.downloadRemove},
		{"player.prepare", engine.playerPrepare},
		{"manga.discover", engine.mangaDiscover},
		{"manga.search", engine.mangaSearch},
		{"manga.category", engine.mangaCategory},
		{"manga.chapters", engine.mangaChapters},
		{"manga.pages", engine.mangaPagesList},
		{"manga.progress.get", engine.mangaProgressGet},
		{"manga.progress.save", engine.mangaProgressSave},
		{"manga.progress.remove", engine.mangaProgressRemove},
		{"manga.download.list", engine.mangaDownloadList},
		{"manga.download.enqueue", engine.mangaDownloadEnqueue},
		{"manga.download.remove", engine.mangaDownloadRemove},
		{"library.import", engine.libraryImport},
		{"backup.export", engine.backupExport},
		{"backup.pick", engine.backupPick},
		{"backup.last", engine.backupLast},
		{"backup.undo", engine.backupUndo},
		{"system.storage", engine.storage},
		{"system.checkUpdate", engine.checkUpdate},
		{"system.openLink", engine.openLink},
		{"system.clearCache", engine.clearCache},
	}
	for _, entry := range shared {
		register(engine.dispatcher, entry.method, entry.handler)
		register(engine.hostDispatcher, entry.method, entry.handler)
	}
	// Host-only bridge: these methods accept signed stream/page URLs or write
	// playback progress on behalf of the native player and manga proxy. Only
	// Kotlin trusted code calls CallHost; the WebView bridge uses Call, which
	// rejects them as method_not_allowed.
	register(engine.hostDispatcher, "history.save", engine.historySave)
	register(engine.hostDispatcher, "player.plan", engine.playerPlan)
	register(engine.hostDispatcher, "player.skips", engine.playerSkips)
	register(engine.hostDispatcher, "backup.restore", engine.backupRestore)
	register(engine.hostDispatcher, "manga.page", engine.mangaPageSource)
	register(engine.hostDispatcher, "download.claim", engine.downloadClaim)
	register(engine.hostDispatcher, "download.update", engine.downloadUpdate)
	register(engine.hostDispatcher, "download.sync", engine.downloadSync)
	register(engine.hostDispatcher, "download.plan", engine.downloadPlan)
	engine.mangaPages = newMangaPageCache()
	return engine
}

// register fails loudly: a method the dispatcher refuses would only show up as
// a button that does nothing.
func register(d *bridge.Dispatcher, method string, handler bridge.Handler) {
	if err := d.Register(method, handler); err != nil {
		panic(err)
	}
}

// SetAppVersion says the version of the installed app. The host calls it before
// Start; update checks and backups use it.
func (e *Engine) SetAppVersion(version string) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if !e.started {
		e.appVersion = strings.TrimSpace(version)
	}
}

// Start opens the private data and makes the services. Nothing replaces them
// afterwards, and dispatch only lets a call in between Start and Close, so the
// handlers read them without a lock.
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
		providers.NewAnimesFHD(client),
	}, Store: dataStore}
	accounts := integrations.NewAccountsWithCredentialsAndOpen(dataStore, metadata, e.credentials, e.externalOpen.Open)
	accounts.ReturnToAppURL = "animecaos://oauth/complete"
	e.root, e.cancelRoot = context.WithCancel(context.Background())
	e.dataDir = dataDir
	e.store = dataStore
	e.metadata = metadata
	e.catalog = catalog
	e.mangas = manga.New(client)
	e.accounts = accounts
	e.client = client
	e.tracker = &tracking.Sync{Store: dataStore, Accounts: accounts, Manga: e.mangas}
	e.aniskip = integrations.NewAniSkip(client, dataStore)
	e.backups = e.newBackups()
	e.started = true
	e.mu.Unlock()
	e.emitEvent("system.ready", map[string]bool{"ready": true})
	e.resumeMangaQueue()
	return nil
}

// Call accepts one versioned JSON request from the WebView bridge and returns
// one correlated JSON response. Kotlin must call it on an I/O executor, not
// the UI thread. Methods that expose signed URLs or persist native-player
// progress are not in this dispatcher; see CallHost.
func (e *Engine) Call(payload string) string {
	dispatcher := e.dispatcher
	return e.dispatch(payload, dispatcher)
}

// CallHost is the trusted Android host entrypoint (native player and manga
// page proxy). It serves the same allowlist as Call plus host-only methods
// (history.save, player.plan, manga.page). It is never wired to the WebView
// bridge; JS reaches Go only through Call.
func (e *Engine) CallHost(payload string) string {
	dispatcher := e.hostDispatcher
	return e.dispatch(payload, dispatcher)
}

func (e *Engine) dispatch(payload string, dispatcher *bridge.Dispatcher) string {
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
	return string(dispatcher.Dispatch(ctx, []byte(payload)))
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

// PublishEvent lets the trusted Android host enqueue a sequenced Go-to-UI
// event, for example when the native player saves progress or closes. It is
// not a dispatcher method and is never exposed to the WebView. The name is
// restricted to the host-owned player/history namespace and data must be a
// JSON object small enough for the native event queue.
func (e *Engine) PublishEvent(name, data string) bool {
	switch name {
	case "history.changed", "player.closed", "player.state":
	default:
		return false
	}
	payload := map[string]any{}
	if trimmed := strings.TrimSpace(data); trimmed != "" {
		if len(trimmed) > 16*1024 || !strings.HasPrefix(trimmed, "{") {
			return false
		}
		decoder := json.NewDecoder(strings.NewReader(trimmed))
		decoder.UseNumber()
		if err := decoder.Decode(&payload); err != nil {
			return false
		}
	}
	return e.emitEvent(name, payload)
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
	accounts := e.accounts
	return accounts.Profiles(), nil
}

func (e *Engine) accountLogin(ctx context.Context, raw json.RawMessage) (any, *bridge.BridgeError) {
	var args struct {
		Provider string `json:"provider"`
	}
	if json.Unmarshal(raw, &args) != nil || !validAccountProvider(args.Provider) {
		return nil, bridgeFailure("invalid_arguments", "provedor de conta inválido")
	}
	accounts := e.accounts
	// The browser covers the app while the user signs in, and the token is asked
	// for before the app comes back.
	defer e.beginWork(workLogin)()
	if err := accounts.Login(ctx, args.Provider, integrations.MALClientID); err != nil {
		if ctx.Err() != nil {
			return nil, bridgeFailure("cancelled", "login cancelado")
		}
		return nil, bridgeFailure("account_login_failed", readableError(err))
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
	accounts := e.accounts
	if err := accounts.Logout(args.Provider); err != nil {
		return nil, bridgeFailure("account_logout_failed", readableError(err))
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
	accounts := e.accounts
	profile, err := accounts.Profile(ctx, args.Provider, integrations.MALClientID)
	if err != nil {
		return nil, bridgeFailure("account_profile_failed", readableError(err))
	}
	return profile, nil
}

func validAccountProvider(provider string) bool {
	return provider == "anilist" || provider == "mal" || provider == "discord"
}

func (e *Engine) catalogDiscover(ctx context.Context, _ json.RawMessage) (any, *bridge.BridgeError) {
	metadata := e.metadata
	discovery, err := metadata.Discover(ctx)
	if err != nil {
		if ctx.Err() != nil {
			return nil, bridgeFailure("cancelled", "busca de catálogo cancelada")
		}
		return nil, retryable("catalog_unavailable", readableError(err))
	}
	// As on the desktop, only the rotating spotlight shows a synopsis, and a
	// slow translation leaves the original text.
	items := discovery.Trending[:min(5, len(discovery.Trending))]
	translateCtx, stop := context.WithTimeout(ctx, 4*time.Second)
	defer stop()
	var wg sync.WaitGroup
	for i := range items {
		wg.Go(func() { items[i].Description = metadata.Translate(translateCtx, items[i].Description) })
	}
	wg.Wait()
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
	catalog, metadata := e.catalog, e.metadata
	searchCtx, cancel := context.WithTimeout(ctx, 35*time.Second)
	defer cancel()
	result, err := catalogsearch.Candidates(searchCtx, catalog, metadata, args.Query, args.Page, args.Preferred)
	if err != nil {
		if errors.Is(searchCtx.Err(), context.Canceled) || errors.Is(err, context.Canceled) {
			return nil, bridgeFailure("cancelled", "busca cancelada")
		}
		if errors.Is(searchCtx.Err(), context.DeadlineExceeded) || errors.Is(err, context.DeadlineExceeded) {
			return nil, retryable("search_timeout", "a busca excedeu o limite de tempo")
		}
		return nil, retryable("search_unavailable", readableError(err))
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
	catalog := e.catalog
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
			return nil, retryable("details_timeout", "os detalhes excederam o limite de tempo")
		}
		return nil, retryable("details_unavailable", readableError(err))
	}
	if result.Anime.Provider == "anilist" || args.Anime.Provider == "anilist" {
		translateCtx, stop := context.WithTimeout(ctx, 4*time.Second)
		result.Anime.Description = e.metadata.Translate(translateCtx, result.Anime.Description)
		stop()
	}
	return result, nil
}

func (e *Engine) libraryGet(ctx context.Context, _ json.RawMessage) (any, *bridge.BridgeError) {
	db := e.store
	items, err := store.DecodeList[domain.Anime](db, "watchlist")
	if err != nil {
		return nil, retryable("library_unavailable", "não foi possível ler a Minha Lista")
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
	db, catalog := e.store, e.catalog
	if args.Anime.Provider != "anilist" && args.Anime.Provider != "legacy" {
		if _, err := catalog.Provider(args.Anime.Provider); err != nil {
			return nil, bridgeFailure("invalid_arguments", "fonte do anime não permitida")
		}
	}
	if *args.Enabled {
		anime := *args.Anime
		anime.Availability = nil
		if err := db.Put("watchlist", anime.Key(), anime); err != nil {
			return nil, retryable("library_write_failed", "não foi possível salvar o favorito")
		}
	} else if err := db.Delete("watchlist", args.Anime.Key()); err != nil {
		return nil, retryable("library_write_failed", "não foi possível remover o favorito")
	}
	return e.libraryGet(ctx, nil)
}

// libraryImport adds what the connected account has as watching or planning.
func (e *Engine) libraryImport(ctx context.Context, raw json.RawMessage) (any, *bridge.BridgeError) {
	var args struct {
		Provider string `json:"provider"`
	}
	if json.Unmarshal(raw, &args) != nil || (args.Provider != "anilist" && args.Provider != "mal") {
		return nil, bridgeFailure("invalid_arguments", "essa conta não tem lista para importar")
	}
	importCtx, cancel := context.WithTimeout(ctx, tracking.ListImportTimeout)
	defer cancel()
	result, err := e.tracker.ImportList(importCtx, args.Provider)
	if err != nil {
		if ctx.Err() != nil {
			return nil, cancelledError()
		}
		return nil, retryable("library_import_failed", readableError(err))
	}
	return result, nil
}

func (e *Engine) historyGet(ctx context.Context, _ json.RawMessage) (any, *bridge.BridgeError) {
	db := e.store
	items, err := store.DecodeList[domain.History](db, "history")
	if err != nil {
		return nil, retryable("history_unavailable", "não foi possível ler o histórico")
	}
	if items == nil {
		items = []domain.History{}
	}
	withKeys := make([]mobileHistoryItem, 0, len(items))
	for _, item := range items {
		entry := mobileHistoryItem{Key: item.Anime.Key(), History: item}
		meta := e.loadHistoryMeta(item.Anime.Key())
		if meta.EpisodeKey == item.Episode.Key() {
			entry.Duration = meta.Duration
			entry.Completed = meta.Completed
			if meta.Duration > 0 {
				entry.Progress = math.Round(math.Min(100, math.Max(0, item.Position/meta.Duration*100)))
			}
		}
		if entry.Completed {
			entry.Progress = 100
		}
		withKeys = append(withKeys, entry)
	}
	return withKeys, nil
}

type mobileHistoryItem struct {
	Key string `json:"key"`
	domain.History
	Duration  float64 `json:"duration,omitempty"`
	Completed bool    `json:"completed,omitempty"`
	Progress  float64 `json:"progress,omitempty"`
}

func (e *Engine) historyRemove(ctx context.Context, raw json.RawMessage) (any, *bridge.BridgeError) {
	var args struct {
		Key string `json:"key"`
	}
	if err := json.Unmarshal(raw, &args); err != nil || strings.TrimSpace(args.Key) == "" || len([]rune(args.Key)) > 256 {
		return nil, bridgeFailure("invalid_arguments", "chave do histórico inválida")
	}
	db := e.store
	if err := db.Delete("history", args.Key); err != nil {
		return nil, retryable("history_write_failed", "não foi possível remover o item do histórico")
	}
	_ = db.Delete("history_meta", args.Key)
	return e.historyGet(ctx, nil)
}

func retryable(code, message string) *bridge.BridgeError {
	return &bridge.BridgeError{Code: code, Message: message, Retryable: true}
}

func cancelledError() *bridge.BridgeError {
	return bridgeFailure("cancelled", "operação cancelada")
}

func bridgeFailure(code, message string) *bridge.BridgeError {
	return &bridge.BridgeError{Code: code, Message: message}
}

func (e *Engine) cancelOperation(ctx context.Context, raw json.RawMessage) (any, *bridge.BridgeError) {
	var args struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(raw, &args); err != nil || args.ID == "" {
		return nil, bridgeFailure("invalid_arguments", "identificador da operação é obrigatório")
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
