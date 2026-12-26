package mobile

import (
	"context"
	"encoding/json"
	"math"
	"sort"
	"strings"
	"time"

	"github.com/henriqqw/animecaos/internal/domain"
	"github.com/henriqqw/animecaos/internal/store"
	"github.com/henriqqw/animecaos/mobile/bridge"
)

const (
	downloadStatusQueued      = "queued"
	downloadStatusStarting    = "starting"
	downloadStatusDownloading = "downloading"
	downloadStatusCompleted   = "completed"
	downloadStatusFailed      = "failed"

	maxDownloadEpisodes     = 500
	maxDownloadInFlight     = 2
	maxDownloadErrorMessage = 320
)

// downloadItem is the Go-owned metadata for one offline episode. Stream URLs
// and request headers never enter this record: the trusted Kotlin host resolves
// and stores them locally when it prepares the native Media3 download.
type downloadItem struct {
	Key             string         `json:"key"`
	Anime           domain.Anime   `json:"anime"`
	Episode         domain.Episode `json:"episode"`
	Audio           string         `json:"audio"`
	Status          string         `json:"status"`
	Progress        float64        `json:"progress"`
	BytesDownloaded int64          `json:"bytesDownloaded"`
	TotalBytes      int64          `json:"totalBytes"`
	Error           string         `json:"error,omitempty"`
	CreatedAt       int64          `json:"createdAt"`
	UpdatedAt       int64          `json:"updatedAt"`
}

type downloadEnqueueArgs struct {
	Anime    *domain.Anime    `json:"anime"`
	Episodes []domain.Episode `json:"episodes"`
	Audio    string           `json:"audio"`
}

type downloadUpdateArgs struct {
	Key             string  `json:"key"`
	Status          string  `json:"status"`
	Progress        float64 `json:"progress"`
	BytesDownloaded int64   `json:"bytesDownloaded"`
	TotalBytes      int64   `json:"totalBytes"`
	Error           string  `json:"error"`
}

type downloadClaimResult struct {
	Item *downloadItem `json:"item"`
}

type downloadPlanResult struct {
	Sources []playerSource `json:"sources"`
}

func downloadKeyForEpisode(episode domain.Episode) string {
	return strings.TrimSpace(episode.Provider) + ":" + strings.TrimSpace(episode.ID)
}

func validDownloadStatus(status string) bool {
	switch status {
	case downloadStatusQueued, downloadStatusStarting, downloadStatusDownloading, downloadStatusCompleted, downloadStatusFailed:
		return true
	default:
		return false
	}
}

func cleanDownloadError(message string) string {
	message = strings.TrimSpace(message)
	if len([]rune(message)) > maxDownloadErrorMessage {
		message = string([]rune(message)[:maxDownloadErrorMessage]) + "…"
	}
	return message
}

func normalizeDownloadAudio(audio, fallback string) string {
	audio = strings.ToLower(strings.TrimSpace(audio))
	if audio == "legendado" || audio == "dublado" {
		return audio
	}
	fallback = strings.ToLower(strings.TrimSpace(fallback))
	if fallback == "legendado" || fallback == "dublado" {
		return fallback
	}
	return "legendado"
}

func normalizeDownloadItem(item *downloadItem) {
	if item.Progress < 0 || math.IsNaN(item.Progress) || math.IsInf(item.Progress, 0) {
		item.Progress = 0
	}
	if item.Progress > 100 {
		item.Progress = 100
	}
	if item.Status == downloadStatusCompleted {
		item.Progress = 100
		item.Error = ""
	}
	if item.BytesDownloaded < 0 {
		item.BytesDownloaded = 0
	}
	if item.TotalBytes < 0 {
		item.TotalBytes = 0
	}
	item.Error = cleanDownloadError(item.Error)
	if item.Status != downloadStatusFailed {
		item.Error = ""
	}
}

func sortDownloadItems(items []downloadItem) {
	sort.SliceStable(items, func(i, j int) bool {
		left, right := items[i], items[j]
		leftTitle, rightTitle := strings.ToLower(left.Anime.Title), strings.ToLower(right.Anime.Title)
		if leftTitle != rightTitle {
			return leftTitle < rightTitle
		}
		if left.Episode.Season != right.Episode.Season {
			return left.Episode.Season < right.Episode.Season
		}
		if left.Episode.Number != right.Episode.Number {
			return left.Episode.Number < right.Episode.Number
		}
		return left.Key < right.Key
	})
}

func (e *Engine) downloadStore() *store.Store {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.store
}

func loadDownloadItems(db *store.Store) ([]downloadItem, error) {
	items, err := store.DecodeList[downloadItem](db, "downloads")
	if err != nil {
		return nil, err
	}
	sortDownloadItems(items)
	return items, nil
}

func applyDownloadUpdate(item *downloadItem, update downloadUpdateArgs, now int64) {
	item.Status = update.Status
	item.Progress = update.Progress
	item.BytesDownloaded = update.BytesDownloaded
	item.TotalBytes = update.TotalBytes
	item.Error = update.Error
	item.UpdatedAt = now
	normalizeDownloadItem(item)
}

func (e *Engine) downloadList(ctx context.Context, _ json.RawMessage) (any, *bridge.BridgeError) {
	if err := ctx.Err(); err != nil {
		return nil, bridgeFailure("cancelled", "leitura dos downloads cancelada")
	}
	db := e.downloadStore()
	if db == nil {
		return nil, bridgeFailure("engine_unavailable", "banco mobile não inicializado")
	}
	items, err := loadDownloadItems(db)
	if err != nil {
		return nil, &bridge.BridgeError{Code: "download_unavailable", Message: "não foi possível ler os downloads", Retryable: true}
	}
	if items == nil {
		items = []downloadItem{}
	}
	return items, nil
}

func (e *Engine) downloadEnqueue(ctx context.Context, raw json.RawMessage) (any, *bridge.BridgeError) {
	var args downloadEnqueueArgs
	if err := json.Unmarshal(raw, &args); err != nil || !validAnimeForPlayback(args.Anime) || len(args.Episodes) == 0 || len(args.Episodes) > maxDownloadEpisodes {
		return nil, bridgeFailure("invalid_arguments", "anime e lista de episódios válidos são obrigatórios")
	}
	if err := ctx.Err(); err != nil {
		return nil, bridgeFailure("cancelled", "pedido de download cancelado")
	}
	db := e.downloadStore()
	if db == nil {
		return nil, bridgeFailure("engine_unavailable", "banco mobile não inicializado")
	}
	settings := e.playbackSettings()
	audio := normalizeDownloadAudio(args.Audio, settings.Audio)
	anime := *args.Anime
	anime.Availability = nil
	existing, err := store.DecodeList[downloadItem](db, "downloads")
	if err != nil {
		return nil, &bridge.BridgeError{Code: "download_unavailable", Message: "não foi possível ler os downloads", Retryable: true}
	}
	byKey := make(map[string]downloadItem, len(existing))
	for _, item := range existing {
		byKey[item.Key] = item
	}
	now := time.Now().Unix()
	seen := map[string]bool{}
	queued := 0
	needsPump := false
	for _, episode := range args.Episodes {
		if !validEpisodeForPlayback(&episode) {
			return nil, bridgeFailure("invalid_arguments", "episódio inválido na lista de downloads")
		}
		if strings.TrimSpace(episode.AnimeID) == "" {
			episode.AnimeID = anime.ID
		}
		key := downloadKeyForEpisode(episode)
		if key == ":" || seen[key] {
			continue
		}
		seen[key] = true
		if current, ok := byKey[key]; ok {
			switch current.Status {
			case downloadStatusCompleted, downloadStatusDownloading, downloadStatusStarting:
				continue
			case downloadStatusQueued:
				// Keep the pending record, but signal the host again in case a
				// previous native event was lost.
				needsPump = true
				continue
			}
			// Failed records may be retried by enqueuing them again.
			current.Anime = anime
			current.Episode = episode
			current.Audio = audio
			current.Status = downloadStatusQueued
			current.Progress = 0
			current.BytesDownloaded = 0
			current.TotalBytes = 0
			current.Error = ""
			current.UpdatedAt = now
			if err := db.Put("downloads", key, current); err != nil {
				return nil, &bridge.BridgeError{Code: "download_write_failed", Message: "não foi possível salvar o download", Retryable: true}
			}
			byKey[key] = current
			queued++
			needsPump = true
			continue
		}
		item := downloadItem{
			Key:       key,
			Anime:     anime,
			Episode:   episode,
			Audio:     audio,
			Status:    downloadStatusQueued,
			CreatedAt: now,
			UpdatedAt: now,
		}
		if err := db.Put("downloads", key, item); err != nil {
			return nil, &bridge.BridgeError{Code: "download_write_failed", Message: "não foi possível salvar o download", Retryable: true}
		}
		byKey[key] = item
		queued++
		needsPump = true
	}
	if needsPump && !e.emitEvent("download.request", map[string]any{"queued": queued}) {
		return nil, &bridge.BridgeError{Code: "download_unavailable", Message: "não foi possível iniciar o download agora", Retryable: true}
	}
	if needsPump {
		_ = e.emitEvent("download.changed", map[string]any{"queued": queued})
	}
	items := make([]downloadItem, 0, len(byKey))
	for _, item := range byKey {
		items = append(items, item)
	}
	sortDownloadItems(items)
	return items, nil
}

func (e *Engine) downloadRemove(ctx context.Context, raw json.RawMessage) (any, *bridge.BridgeError) {
	var args struct {
		Key string `json:"key"`
	}
	if err := json.Unmarshal(raw, &args); err != nil || strings.TrimSpace(args.Key) == "" || len([]rune(args.Key)) > 512 {
		return nil, bridgeFailure("invalid_arguments", "chave do download inválida")
	}
	if err := ctx.Err(); err != nil {
		return nil, bridgeFailure("cancelled", "remoção do download cancelada")
	}
	args.Key = strings.TrimSpace(args.Key)
	db := e.downloadStore()
	if db == nil {
		return nil, bridgeFailure("engine_unavailable", "banco mobile não inicializado")
	}
	if err := db.Delete("downloads", args.Key); err != nil {
		return nil, &bridge.BridgeError{Code: "download_write_failed", Message: "não foi possível remover o download", Retryable: true}
	}
	e.emitEvent("download.cancel", map[string]string{"key": args.Key})
	_ = e.emitEvent("download.changed", map[string]any{"key": args.Key, "removed": true})
	if items, err := loadDownloadItems(db); err == nil {
		if items == nil {
			items = []downloadItem{}
		}
		return items, nil
	}
	return []downloadItem{}, nil
}

// downloadClaim hands the oldest queued episode to the trusted Kotlin host.
// The host keeps at most two episodes in flight: one already downloading (or
// queued in Media3) and one being prepared to enter the native queue before
// the current episode finishes. That keeps the foreground DownloadService
// alive between episodes; only one native download consumes the network at a
// time because DownloadStore sets maxParallelDownloads(1).
func (e *Engine) downloadClaim(ctx context.Context, _ json.RawMessage) (any, *bridge.BridgeError) {
	if err := ctx.Err(); err != nil {
		return nil, bridgeFailure("cancelled", "preparação do download cancelada")
	}
	db := e.downloadStore()
	if db == nil {
		return nil, bridgeFailure("engine_unavailable", "banco mobile não inicializado")
	}
	items, err := loadDownloadItems(db)
	if err != nil {
		return nil, &bridge.BridgeError{Code: "download_unavailable", Message: "não foi possível ler os downloads", Retryable: true}
	}
	inFlight := 0
	for _, item := range items {
		if item.Status == downloadStatusStarting || item.Status == downloadStatusDownloading {
			inFlight++
		}
	}
	if inFlight >= maxDownloadInFlight {
		return downloadClaimResult{}, nil
	}
	var next *downloadItem
	for index := range items {
		if items[index].Status != downloadStatusQueued {
			continue
		}
		// items is already sorted by anime title, season and episode number.
		// Prefer the oldest request, keeping that episode order for records
		// enqueued in the same second (a season download).
		if next == nil || items[index].CreatedAt < next.CreatedAt {
			next = &items[index]
		}
	}
	if next == nil {
		return downloadClaimResult{}, nil
	}
	now := time.Now()
	candidate := *next
	candidate.Status = downloadStatusStarting
	candidate.UpdatedAt = now.Unix()
	if err := db.Put("downloads", candidate.Key, candidate); err != nil {
		return nil, &bridge.BridgeError{Code: "download_write_failed", Message: "não foi possível preparar o download", Retryable: true}
	}
	_ = e.emitEvent("download.changed", map[string]any{"key": candidate.Key, "status": candidate.Status})
	return downloadClaimResult{Item: &candidate}, nil
}

func (e *Engine) downloadUpdate(ctx context.Context, raw json.RawMessage) (any, *bridge.BridgeError) {
	var args downloadUpdateArgs
	if err := json.Unmarshal(raw, &args); err != nil || strings.TrimSpace(args.Key) == "" || len([]rune(args.Key)) > 512 || !validDownloadStatus(args.Status) {
		return nil, bridgeFailure("invalid_arguments", "atualização de download inválida")
	}
	if err := ctx.Err(); err != nil {
		return nil, bridgeFailure("cancelled", "atualização do download cancelada")
	}
	args.Key = strings.TrimSpace(args.Key)
	db := e.downloadStore()
	if db == nil {
		return nil, bridgeFailure("engine_unavailable", "banco mobile não inicializado")
	}
	var item downloadItem
	if err := db.Get("downloads", args.Key, &item); err != nil {
		return nil, bridgeFailure("download_not_found", "download não encontrado")
	}
	applyDownloadUpdate(&item, args, time.Now().Unix())
	if err := db.Put("downloads", item.Key, item); err != nil {
		return nil, &bridge.BridgeError{Code: "download_write_failed", Message: "não foi possível atualizar o download", Retryable: true}
	}
	_ = e.emitEvent("download.changed", map[string]any{"key": item.Key, "status": item.Status, "progress": item.Progress})
	return item, nil
}

// downloadSync reconciles the Go records with the native Media3 download
// index after a cold start. Records that the host no longer knows about go
// back to queued so the host resolves them again.
func (e *Engine) downloadSync(ctx context.Context, raw json.RawMessage) (any, *bridge.BridgeError) {
	var args struct {
		Items []downloadUpdateArgs `json:"items"`
	}
	if err := json.Unmarshal(raw, &args); err != nil || len(args.Items) > 1000 {
		return nil, bridgeFailure("invalid_arguments", "sincronização de downloads inválida")
	}
	if err := ctx.Err(); err != nil {
		return nil, bridgeFailure("cancelled", "sincronização dos downloads cancelada")
	}
	db := e.downloadStore()
	if db == nil {
		return nil, bridgeFailure("engine_unavailable", "banco mobile não inicializado")
	}
	items, err := loadDownloadItems(db)
	if err != nil {
		return nil, &bridge.BridgeError{Code: "download_unavailable", Message: "não foi possível ler os downloads", Retryable: true}
	}
	native := make(map[string]downloadUpdateArgs, len(args.Items))
	for _, update := range args.Items {
		update.Key = strings.TrimSpace(update.Key)
		if update.Key == "" || !validDownloadStatus(update.Status) {
			continue
		}
		native[update.Key] = update
	}
	now := time.Now().Unix()
	changed := false
	for index := range items {
		item := &items[index]
		if update, ok := native[item.Key]; ok {
			applyDownloadUpdate(item, update, now)
		} else if item.Status == downloadStatusStarting || item.Status == downloadStatusDownloading {
			item.Status = downloadStatusQueued
			item.Progress = 0
			item.BytesDownloaded = 0
			item.Error = ""
			item.UpdatedAt = now
		} else if item.Status == downloadStatusCompleted {
			// The Go record claims the episode is available offline, but the
			// native Media3 index does not know it (cache cleared or index
			// lost). Require an explicit retry instead of silently downloading
			// again.
			item.Status = downloadStatusFailed
			item.Progress = 0
			item.BytesDownloaded = 0
			item.TotalBytes = 0
			item.Error = "arquivo baixado não encontrado no aparelho"
			item.UpdatedAt = now
		} else {
			continue
		}
		if err := db.Put("downloads", item.Key, *item); err != nil {
			return nil, &bridge.BridgeError{Code: "download_write_failed", Message: "não foi possível sincronizar os downloads", Retryable: true}
		}
		changed = true
	}
	if changed {
		_ = e.emitEvent("download.changed", map[string]any{"synced": true})
	}
	sortDownloadItems(items)
	return items, nil
}

// downloadPlan resolves the stream candidates for one episode for the trusted
// Kotlin downloader. Signed URLs never travel through the WebView bridge.
func (e *Engine) downloadPlan(ctx context.Context, raw json.RawMessage) (any, *bridge.BridgeError) {
	var args playerArgs
	if err := json.Unmarshal(raw, &args); err != nil || !validAnimeForPlayback(args.Anime) || !validEpisodeForPlayback(args.Episode) {
		return nil, bridgeFailure("invalid_arguments", "anime e episódio válidos são obrigatórios")
	}
	if err := ctx.Err(); err != nil {
		return nil, bridgeFailure("cancelled", "preparação do download cancelada")
	}
	e.mu.Lock()
	catalog := e.catalog
	e.mu.Unlock()
	if catalog == nil {
		return nil, bridgeFailure("engine_unavailable", "catálogo mobile não inicializado")
	}
	settings := e.playbackSettings()
	chosenAudio := normalizeDownloadAudio(args.Audio, settings.Audio)
	anime := *args.Anime
	anime.Availability = nil
	episode := *args.Episode
	if strings.TrimSpace(episode.AnimeID) == "" {
		episode.AnimeID = anime.ID
	}
	sources, failure := e.resolvePlayerSources(ctx, catalog, anime, episode, chosenAudio)
	if failure != nil {
		return nil, failure
	}
	return downloadPlanResult{Sources: sources}, nil
}

func (e *Engine) completedDownloadForEpisode(episode domain.Episode) (downloadItem, bool) {
	db := e.downloadStore()
	if db == nil {
		return downloadItem{}, false
	}
	var item downloadItem
	if err := db.Get("downloads", downloadKeyForEpisode(episode), &item); err != nil {
		return downloadItem{}, false
	}
	if item.Status != downloadStatusCompleted {
		return downloadItem{}, false
	}
	return item, true
}

func (e *Engine) findNextDownloadedEpisode(anime domain.Anime, current domain.Episode, audio string) *domain.Episode {
	db := e.downloadStore()
	if db == nil {
		return nil
	}
	items, err := loadDownloadItems(db)
	if err != nil {
		return nil
	}
	animeKey := anime.Key()
	completed := make([]downloadItem, 0, len(items))
	for _, item := range items {
		if item.Status == downloadStatusCompleted && item.Anime.Key() == animeKey && (item.Audio == "" || item.Audio == audio) {
			completed = append(completed, item)
		}
	}
	currentKey := downloadKeyForEpisode(current)
	for index, item := range completed {
		if item.Key == currentKey {
			if index+1 < len(completed) {
				next := completed[index+1].Episode
				return &next
			}
			return nil
		}
	}
	return nil
}
