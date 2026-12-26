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
	// Parallel is how many episodes the host may download at the same time.
	Parallel int `json:"parallel"`
	// Waiting says that other episodes are still in the queue.
	Waiting bool `json:"waiting"`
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
	db := e.store
	items, err := loadDownloadItems(db)
	if err != nil {
		return nil, retryable("download_unavailable", "não foi possível ler os downloads")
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
	db := e.store
	settings := e.mobileSettings()
	audio := normalizeDownloadAudio(args.Audio, settings.Audio)
	anime := *args.Anime
	anime.Availability = nil
	existing, err := store.DecodeList[downloadItem](db, "downloads")
	if err != nil {
		return nil, retryable("download_unavailable", "não foi possível ler os downloads")
	}
	byKey := make(map[string]downloadItem, len(existing))
	for _, item := range existing {
		byKey[item.Key] = item
	}
	now := time.Now().Unix()
	seen := map[string]bool{}
	queued := []string{}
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
				return nil, retryable("download_write_failed", "não foi possível salvar o download")
			}
			byKey[key] = current
			queued = append(queued, key)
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
			return nil, retryable("download_write_failed", "não foi possível salvar o download")
		}
		byKey[key] = item
		queued = append(queued, key)
		needsPump = true
	}
	if needsPump && !e.emitEvent("download.request", map[string]any{"keys": queued}) {
		return nil, retryable("download_unavailable", "não foi possível iniciar o download agora")
	}
	if needsPump {
		_ = e.emitEvent("download.changed", map[string]any{"queued": len(queued)})
	}
	items := make([]downloadItem, 0, len(byKey))
	for _, item := range byKey {
		items = append(items, item)
	}
	sortDownloadItems(items)
	return items, nil
}

// removalKeys reads the records to remove: one key or several.
func removalKeys(raw json.RawMessage) ([]string, *bridge.BridgeError) {
	var args struct {
		Key  string   `json:"key"`
		Keys []string `json:"keys"`
	}
	if json.Unmarshal(raw, &args) != nil || len(args.Keys) > maxDownloadEpisodes {
		return nil, bridgeFailure("invalid_arguments", "chave do download inválida")
	}
	if args.Key != "" {
		args.Keys = append(args.Keys, args.Key)
	}
	for i, key := range args.Keys {
		args.Keys[i] = strings.TrimSpace(key)
		if args.Keys[i] == "" || len([]rune(key)) > 512 {
			return nil, bridgeFailure("invalid_arguments", "chave do download inválida")
		}
	}
	if len(args.Keys) == 0 {
		return nil, bridgeFailure("invalid_arguments", "chave do download inválida")
	}
	return args.Keys, nil
}

// downloadRemove tells the host to delete the files before it forgets the
// records: a record removed without its cancel would leave the episode taking
// space with nothing in the interface to remove it.
func (e *Engine) downloadRemove(ctx context.Context, raw json.RawMessage) (any, *bridge.BridgeError) {
	keys, failure := removalKeys(raw)
	if failure != nil {
		return nil, failure
	}
	if !e.emitEvent("download.cancel", map[string][]string{"keys": keys}) {
		return nil, retryable("download_unavailable", "não foi possível remover o download agora")
	}
	for _, key := range keys {
		if err := e.store.Delete("downloads", key); err != nil {
			return nil, retryable("download_write_failed", "não foi possível remover o download")
		}
	}
	e.emitEvent("download.changed", map[string]any{"removed": true})
	return e.downloadList(ctx, nil)
}

// downloadClaim hands the oldest queued episode to the trusted Kotlin host.
// The host downloads as many episodes at once as the settings allow and keeps
// one more prepared, so that the foreground DownloadService stays alive between
// episodes.
func (e *Engine) downloadClaim(ctx context.Context, _ json.RawMessage) (any, *bridge.BridgeError) {
	db := e.store
	items, err := loadDownloadItems(db)
	if err != nil {
		return nil, retryable("download_unavailable", "não foi possível ler os downloads")
	}
	inFlight, queued := 0, 0
	for _, item := range items {
		if item.Status == downloadStatusStarting || item.Status == downloadStatusDownloading {
			inFlight++
		}
		if item.Status == downloadStatusQueued {
			queued++
		}
	}
	parallel := e.mobileSettings().Concurrent
	if inFlight > parallel {
		return downloadClaimResult{Parallel: parallel, Waiting: queued > 0}, nil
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
		return downloadClaimResult{Parallel: parallel}, nil
	}
	now := time.Now()
	candidate := *next
	candidate.Status = downloadStatusStarting
	candidate.UpdatedAt = now.Unix()
	if err := db.Put("downloads", candidate.Key, candidate); err != nil {
		return nil, retryable("download_write_failed", "não foi possível preparar o download")
	}
	_ = e.emitEvent("download.changed", map[string]any{"key": candidate.Key, "status": candidate.Status})
	return downloadClaimResult{Item: &candidate, Parallel: parallel, Waiting: queued > 1}, nil
}

func (e *Engine) downloadUpdate(ctx context.Context, raw json.RawMessage) (any, *bridge.BridgeError) {
	var args downloadUpdateArgs
	if err := json.Unmarshal(raw, &args); err != nil || strings.TrimSpace(args.Key) == "" || len([]rune(args.Key)) > 512 || !validDownloadStatus(args.Status) {
		return nil, bridgeFailure("invalid_arguments", "atualização de download inválida")
	}
	args.Key = strings.TrimSpace(args.Key)
	db := e.store
	var item downloadItem
	if err := db.Get("downloads", args.Key, &item); err != nil {
		return nil, bridgeFailure("download_not_found", "download não encontrado")
	}
	applyDownloadUpdate(&item, args, time.Now().Unix())
	if err := db.Put("downloads", item.Key, item); err != nil {
		return nil, retryable("download_write_failed", "não foi possível atualizar o download")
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
	db := e.store
	items, err := loadDownloadItems(db)
	if err != nil {
		return nil, retryable("download_unavailable", "não foi possível ler os downloads")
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
			return nil, retryable("download_write_failed", "não foi possível sincronizar os downloads")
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
	catalog := e.catalog
	settings := e.mobileSettings()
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
	db := e.store
	var item downloadItem
	if err := db.Get("downloads", downloadKeyForEpisode(episode), &item); err != nil {
		return downloadItem{}, false
	}
	if item.Status != downloadStatusCompleted {
		return downloadItem{}, false
	}
	return item, true
}

// adjacentDownloads finds the downloaded episodes around current, so that a
// season plays without a connection.
func (e *Engine) adjacentDownloads(anime domain.Anime, current domain.Episode, audio string) (previous, next *domain.Episode) {
	items, err := loadDownloadItems(e.store)
	if err != nil {
		return nil, nil
	}
	var episodes []domain.Episode
	index := -1
	for _, item := range items {
		if item.Status != downloadStatusCompleted || item.Anime.Key() != anime.Key() || (item.Audio != "" && item.Audio != audio) {
			continue
		}
		if item.Key == downloadKeyForEpisode(current) {
			index = len(episodes)
		}
		episodes = append(episodes, item.Episode)
	}
	return around(episodes, index)
}
