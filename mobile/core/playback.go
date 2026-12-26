package mobile

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/henriqqw/animecaos/internal/domain"
	"github.com/henriqqw/animecaos/internal/media"
	"github.com/henriqqw/animecaos/internal/providers"
	"github.com/henriqqw/animecaos/mobile/bridge"
)

const (
	maxPlayerSources   = 6
	playerResolveLimit = 50 * time.Second
)

// playerSource is the media element handed to the native Android player. The
// WebView never needs stream URLs: player.prepare emits the plan only to the
// trusted host loop, which launches ExoPlayer.
type playerSource struct {
	URL       string            `json:"url"`
	Kind      string            `json:"kind"`
	Audio     string            `json:"audio"`
	Source    string            `json:"source,omitempty"`
	Quality   string            `json:"quality,omitempty"`
	Height    int               `json:"height,omitempty"`
	Bandwidth int               `json:"bandwidth,omitempty"`
	Headers   map[string]string `json:"headers,omitempty"`
}

type playbackPlan struct {
	Session        string          `json:"session"`
	Anime          domain.Anime    `json:"anime"`
	Episode        domain.Episode  `json:"episode"`
	NextEpisode    *domain.Episode `json:"nextEpisode,omitempty"`
	Audio          string          `json:"audio"`
	Kind           string          `json:"kind"`
	Quality        string          `json:"quality,omitempty"`
	SelectedSource string          `json:"selectedSource,omitempty"`
	StartPosition  float64         `json:"startPosition"`
	Resume         bool            `json:"resume"`
	Autoplay       bool            `json:"autoplay"`
	Offline        bool            `json:"offline,omitempty"`
	DownloadKey    string          `json:"downloadKey,omitempty"`
	Sources        []playerSource  `json:"sources,omitempty"`
}

// playerPrepareAck is the small response returned to the React bridge. It
// confirms the native host opened the player without exposing signed URLs.
type playerPrepareAck struct {
	Session        string  `json:"session"`
	Audio          string  `json:"audio"`
	Kind           string  `json:"kind"`
	Quality        string  `json:"quality,omitempty"`
	SelectedSource string  `json:"selectedSource,omitempty"`
	StartPosition  float64 `json:"startPosition"`
	Resume         bool    `json:"resume"`
	NextEpisode    bool    `json:"nextEpisode"`
	Offline        bool    `json:"offline,omitempty"`
	DownloadKey    string  `json:"downloadKey,omitempty"`
}

type playerArgs struct {
	Anime   *domain.Anime   `json:"anime"`
	Episode *domain.Episode `json:"episode"`
	Audio   string          `json:"audio"`
	Resume  *bool           `json:"resume"`
}

var qualityHeightRE = regexp.MustCompile(`(?i)(\d{3,4})p`)

// mobileHistoryMeta stores playback facts that domain.History does not carry.
// It is intentionally separate so the desktop/mobile persisted schema stays
// compatible while mobile can resume only unfinished episodes.
type mobileHistoryMeta struct {
	Duration   float64 `json:"duration"`
	Completed  bool    `json:"completed"`
	EpisodeKey string  `json:"episodeKey"`
	Updated    int64   `json:"updated"`
}

type historySaveArgs struct {
	Anime     *domain.Anime   `json:"anime"`
	Episode   *domain.Episode `json:"episode"`
	Position  float64         `json:"position"`
	Duration  float64         `json:"duration"`
	Completed bool            `json:"completed"`
}

func (e *Engine) historySave(ctx context.Context, raw json.RawMessage) (any, *bridge.BridgeError) {
	var args historySaveArgs
	if err := json.Unmarshal(raw, &args); err != nil || args.Anime == nil || args.Episode == nil ||
		strings.TrimSpace(args.Anime.ID) == "" || strings.TrimSpace(args.Anime.Provider) == "" || strings.TrimSpace(args.Anime.Title) == "" ||
		strings.TrimSpace(args.Episode.ID) == "" || strings.TrimSpace(args.Episode.Provider) == "" {
		return nil, bridgeFailure("invalid_arguments", "anime e episódio válidos são obrigatórios")
	}
	if math.IsNaN(args.Position) || math.IsInf(args.Position, 0) || args.Position < 0 ||
		math.IsNaN(args.Duration) || math.IsInf(args.Duration, 0) || args.Duration < 0 || args.Duration > 24*60*60 {
		return nil, bridgeFailure("invalid_arguments", "posição ou duração inválida")
	}
	if err := ctx.Err(); err != nil {
		return nil, bridgeFailure("cancelled", "gravação do histórico cancelada")
	}
	e.mu.Lock()
	db := e.store
	e.mu.Unlock()
	if db == nil {
		return nil, bridgeFailure("engine_unavailable", "banco mobile não inicializado")
	}
	anime := *args.Anime
	anime.Availability = nil
	episode := *args.Episode
	now := time.Now().Unix()
	position := args.Position
	// Completed episodes are stored at the end, like the desktop player. The
	// companion meta marks them so mobile starts a fresh replay at zero.
	if args.Completed && args.Duration > 0 {
		position = args.Duration
	}
	previous := e.loadHistoryMeta(anime.Key())
	meta := mobileHistoryMeta{Duration: args.Duration, Completed: args.Completed, EpisodeKey: episode.Key(), Updated: now}
	if !args.Completed && args.Duration <= 0 && previous.EpisodeKey == episode.Key() && previous.Duration > 0 {
		meta.Duration = previous.Duration
	}
	if meta.Duration > 0 && position > meta.Duration {
		position = meta.Duration
	}
	item := domain.History{Anime: anime, Episode: episode, Position: position, Updated: now}
	if err := db.Put("history", anime.Key(), item); err != nil {
		return nil, &bridge.BridgeError{Code: "history_write_failed", Message: "não foi possível salvar o histórico", Retryable: true}
	}
	if err := db.Put("history_meta", anime.Key(), meta); err != nil {
		return nil, &bridge.BridgeError{Code: "history_write_failed", Message: "não foi possível salvar o progresso", Retryable: true}
	}
	return e.historyGet(ctx, nil)
}

func (e *Engine) loadHistoryMeta(key string) mobileHistoryMeta {
	e.mu.Lock()
	db := e.store
	e.mu.Unlock()
	var meta mobileHistoryMeta
	if db != nil {
		_ = db.Get("history_meta", key, &meta)
	}
	return meta
}

func (e *Engine) playbackSettings() domain.Settings {
	e.mu.Lock()
	db := e.store
	e.mu.Unlock()
	if db == nil {
		return domain.Settings{Autoplay: true, Audio: "legendado"}
	}
	settings := db.Defaults()
	if settings.Audio != "legendado" && settings.Audio != "dublado" {
		settings.Audio = "legendado"
	}
	return settings
}

func validAnimeForPlayback(a *domain.Anime) bool {
	return a != nil && strings.TrimSpace(a.ID) != "" && strings.TrimSpace(a.Provider) != "" && strings.TrimSpace(a.Title) != "" && len([]rune(a.Title)) <= 300
}

func validEpisodeForPlayback(ep *domain.Episode) bool {
	return ep != nil && strings.TrimSpace(ep.ID) != "" && strings.TrimSpace(ep.Provider) != "" && len([]rune(ep.ID)) <= 2048 && len([]rune(ep.Provider)) <= 64
}

func (e *Engine) playerPrepare(ctx context.Context, raw json.RawMessage) (any, *bridge.BridgeError) {
	plan, failure := e.buildPlaybackPlan(ctx, raw)
	if failure != nil {
		return nil, failure
	}
	if !e.emitEvent("player.open", plan) {
		return nil, &bridge.BridgeError{Code: "player_unavailable", Message: "não foi possível abrir o player agora", Retryable: true}
	}
	return playerPrepareAck{
		Session:        plan.Session,
		Audio:          plan.Audio,
		Kind:           plan.Kind,
		Quality:        plan.Quality,
		SelectedSource: plan.SelectedSource,
		StartPosition:  plan.StartPosition,
		Resume:         plan.Resume,
		NextEpisode:    plan.NextEpisode != nil,
		Offline:        plan.Offline,
		DownloadKey:    plan.DownloadKey,
	}, nil
}

func (e *Engine) playerPlan(ctx context.Context, raw json.RawMessage) (any, *bridge.BridgeError) {
	return e.buildPlaybackPlan(ctx, raw)
}

func (e *Engine) buildPlaybackPlan(ctx context.Context, raw json.RawMessage) (*playbackPlan, *bridge.BridgeError) {
	var args playerArgs
	if err := json.Unmarshal(raw, &args); err != nil || !validAnimeForPlayback(args.Anime) || !validEpisodeForPlayback(args.Episode) {
		return nil, bridgeFailure("invalid_arguments", "anime e episódio válidos são obrigatórios")
	}
	if err := ctx.Err(); err != nil {
		return nil, bridgeFailure("cancelled", "preparação do episódio cancelada")
	}
	settings := e.playbackSettings()
	chosenAudio := strings.ToLower(strings.TrimSpace(args.Audio))
	if chosenAudio != "legendado" && chosenAudio != "dublado" {
		chosenAudio = settings.Audio
	}
	resumeWanted := true
	if args.Resume != nil {
		resumeWanted = *args.Resume
	}
	anime := *args.Anime
	anime.Availability = nil
	episode := *args.Episode
	if episode.AnimeID == "" {
		episode.AnimeID = anime.ID
	}
	// A completed download is preferred over any online source so a saved
	// episode keeps playing when the device has no connection and player.plan
	// can advance offline to the next downloaded episode.
	if item, ok := e.completedDownloadForEpisode(episode); ok && (item.Audio == "" || item.Audio == chosenAudio) {
		position, resumed := e.resumePositionFor(anime, episode, resumeWanted)
		audio := item.Audio
		if audio == "" {
			audio = chosenAudio
		}
		nextDownloaded := e.findNextDownloadedEpisode(anime, episode, audio)
		return &playbackPlan{
			Session:       media.ID(),
			Anime:         anime,
			Episode:       episode,
			NextEpisode:   nextDownloaded,
			Audio:         audio,
			Kind:          "offline",
			StartPosition: position,
			Resume:        resumed,
			Autoplay:      settings.Autoplay,
			Offline:       true,
			DownloadKey:   item.Key,
		}, nil
	}
	e.mu.Lock()
	catalog := e.catalog
	e.mu.Unlock()
	if catalog == nil {
		return nil, bridgeFailure("engine_unavailable", "catálogo mobile não inicializado")
	}
	sources, failure := e.resolvePlayerSources(ctx, catalog, anime, episode, chosenAudio)
	if failure != nil {
		return nil, failure
	}

	selected := sources[0]
	startPosition, resumed := e.resumePositionFor(anime, episode, resumeWanted)

	next := e.findNextEpisode(ctx, catalog, anime, episode)
	plan := &playbackPlan{
		Session:        media.ID(),
		Anime:          anime,
		Episode:        episode,
		NextEpisode:    next,
		Audio:          selected.Audio,
		Kind:           selected.Kind,
		Quality:        selected.Quality,
		SelectedSource: selected.Source,
		StartPosition:  startPosition,
		Resume:         resumed,
		Autoplay:       settings.Autoplay,
		Sources:        sources,
	}
	return plan, nil
}

// resolvePlayerSources resolves, validates and orders the playable sources for
// one episode. The native player and the offline downloader share it so a
// download always uses the same candidate order as playback.
func (e *Engine) resolvePlayerSources(ctx context.Context, catalog *providers.Catalog, anime domain.Anime, episode domain.Episode, chosenAudio string) ([]playerSource, *bridge.BridgeError) {
	resolveCtx, cancel := context.WithTimeout(ctx, playerResolveLimit)
	defer cancel()

	var firstErr error
	rawSources, err := resolvePrimaryStreams(resolveCtx, catalog, episode)
	if err != nil {
		firstErr = err
	}
	sources := validatePlayerSources(resolveCtx, rawSources, chosenAudio)
	// The selected provider is the fast path. The shared resolver is only
	// consulted when it failed, returned nothing playable, or only offered a
	// different audio track than the one requested in settings.
	if len(sources) == 0 || !hasPreferredAudio(sources, chosenAudio) {
		if ctx.Err() != nil {
			return nil, bridgeFailure("cancelled", "preparação do episódio cancelada")
		}
		alternates, altErr := catalog.ResolveCandidates(resolveCtx, anime, episode, chosenAudio)
		if altErr != nil && firstErr == nil {
			firstErr = altErr
		}
		extra := validatePlayerSources(resolveCtx, alternates, chosenAudio)
		sources = mergePlayerSources(sources, extra)
	}
	if ctx.Err() != nil {
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return nil, &bridge.BridgeError{Code: "playback_timeout", Message: "a fonte de vídeo demorou demais para responder", Retryable: true}
		}
		return nil, bridgeFailure("cancelled", "preparação do episódio cancelada")
	}
	if len(sources) == 0 {
		message := "nenhuma fonte de vídeo disponível para este episódio"
		if firstErr != nil {
			message = cleanPlaybackError(firstErr.Error())
		}
		return nil, &bridge.BridgeError{Code: "playback_unavailable", Message: message, Retryable: true}
	}
	sortPlayerSources(sources, chosenAudio)
	if len(sources) > maxPlayerSources {
		sources = sources[:maxPlayerSources]
	}
	return sources, nil
}

// resumePositionFor returns the saved position for the current episode unless
// it was completed or is already near the end. It is shared by online and
// offline plans.
func (e *Engine) resumePositionFor(anime domain.Anime, episode domain.Episode, resumeWanted bool) (float64, bool) {
	if !resumeWanted {
		return 0, false
	}
	history, ok := e.historyFor(anime.Key())
	if !ok || history.Episode.Key() != episode.Key() || history.Position <= 3 {
		return 0, false
	}
	meta := e.loadHistoryMeta(anime.Key())
	finished := meta.EpisodeKey == episode.Key() && meta.Completed
	nearEnd := meta.EpisodeKey == episode.Key() && meta.Duration > 0 && history.Position >= meta.Duration-10
	if finished || nearEnd {
		return 0, false
	}
	return history.Position, true
}

func resolvePrimaryStreams(ctx context.Context, catalog *providers.Catalog, ep domain.Episode) ([]domain.Stream, error) {
	provider, err := catalog.Provider(ep.Provider)
	if err != nil {
		return nil, err
	}
	type result struct {
		streams []domain.Stream
		err     error
	}
	done := make(chan result, 1)
	go func() {
		streams, resolveErr := provider.Resolve(ctx, ep)
		done <- result{streams: streams, err: resolveErr}
	}()
	select {
	case r := <-done:
		return r.streams, r.err
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func validatePlayerSources(ctx context.Context, input []domain.Stream, preferredAudio string) []playerSource {
	out := make([]playerSource, 0, min(len(input), maxPlayerSources))
	seen := map[string]bool{}
	for _, stream := range input {
		if len(out) >= maxPlayerSources*2 || ctx.Err() != nil {
			break
		}
		urlValue := strings.TrimSpace(stream.URL)
		if urlValue == "" {
			continue
		}
		kind := strings.ToLower(strings.TrimSpace(stream.Kind))
		if kind != "hls" {
			kind = "file"
		}
		key := kind + "\x00" + urlValue
		if seen[key] {
			continue
		}
		seen[key] = true
		candidate := stream
		candidate.URL = urlValue
		candidate.Kind = kind
		// Keep the master HLS playlist so ExoPlayer can switch variants
		// adaptively on mobile networks. The desktop gateway used to resolve
		// the highest variant here, which would lock phones to one bitrate.
		if err := validatePlaybackCandidate(ctx, candidate); err != nil {
			continue
		}
		height := max(candidate.Height, qualityHeight(candidate.Qualities))
		quality := strings.TrimSpace(strings.Join(candidate.Qualities, " "))
		if height > 0 {
			quality = fmt.Sprintf("%dp", height)
		} else if kind == "hls" {
			quality = "auto"
		}
		headers := map[string]string{}
		for name, value := range candidate.Headers {
			headers[name] = value
		}
		out = append(out, playerSource{
			URL:       candidate.URL,
			Kind:      kind,
			Audio:     strings.ToLower(strings.TrimSpace(candidate.Audio)),
			Source:    strings.TrimSpace(candidate.Source),
			Quality:   quality,
			Height:    height,
			Bandwidth: candidate.Bandwidth,
			Headers:   headers,
		})
	}
	// Deduplicate again after HLS variant resolution may have reduced two
	// candidates to the same playlist.
	unique := out[:0]
	seen = map[string]bool{}
	for _, item := range out {
		key := item.Kind + "\x00" + item.URL + "\x00" + item.Audio
		if seen[key] {
			continue
		}
		seen[key] = true
		unique = append(unique, item)
	}
	return unique
}

func validatePlaybackCandidate(ctx context.Context, stream domain.Stream) error {
	checkCtx, cancel := context.WithTimeout(ctx, 12*time.Second)
	defer cancel()
	return media.Validate(checkCtx, stream)
}

func hasPreferredAudio(sources []playerSource, preferred string) bool {
	if strings.TrimSpace(preferred) == "" {
		return true
	}
	for _, source := range sources {
		if playerAudioRank(source.Audio, preferred) <= 1 {
			return true
		}
	}
	return false
}

func mergePlayerSources(primary, extra []playerSource) []playerSource {
	if len(extra) == 0 {
		return primary
	}
	out := make([]playerSource, 0, len(primary)+len(extra))
	seen := map[string]bool{}
	for _, group := range [][]playerSource{primary, extra} {
		for _, item := range group {
			key := item.Kind + "\x00" + item.URL + "\x00" + item.Audio
			if seen[key] {
				continue
			}
			seen[key] = true
			out = append(out, item)
		}
	}
	return out
}

func qualityHeight(qualities []string) int {
	height := 0
	for _, quality := range qualities {
		match := qualityHeightRE.FindStringSubmatch(quality)
		if len(match) != 2 {
			continue
		}
		value, err := strconv.Atoi(match[1])
		if err == nil {
			height = max(height, value)
		}
	}
	return height
}

func playerAudioRank(audio, preferred string) int {
	preferred = strings.ToLower(strings.TrimSpace(preferred))
	audio = strings.ToLower(strings.TrimSpace(audio))
	if preferred == "" || audio == preferred {
		return 0
	}
	if audio == "" || strings.Contains(audio, preferred) {
		// Providers that do not label audio are treated as compatible so a
		// missing tag never blocks playback or forces slow cross-provider
		// resolution.
		return 1
	}
	return 2
}

func sortPlayerSources(sources []playerSource, preferredAudio string) {
	sort.SliceStable(sources, func(i, j int) bool {
		left, right := sources[i], sources[j]
		if leftRank, rightRank := playerAudioRank(left.Audio, preferredAudio), playerAudioRank(right.Audio, preferredAudio); leftRank != rightRank {
			return leftRank < rightRank
		}
		if left.Height != right.Height {
			return left.Height > right.Height
		}
		return left.Bandwidth > right.Bandwidth
	})
}

func (e *Engine) findNextEpisode(parent context.Context, catalog *providers.Catalog, anime domain.Anime, current domain.Episode) *domain.Episode {
	lookupCtx, cancel := context.WithTimeout(parent, 12*time.Second)
	defer cancel()
	detail, err := catalog.Details(lookupCtx, anime)
	if err != nil || len(detail.Episodes) == 0 {
		return nil
	}
	episodes := detail.Episodes
	for index, candidate := range episodes {
		if candidate.Provider == current.Provider && candidate.ID == current.ID {
			if index+1 < len(episodes) {
				next := episodes[index+1]
				return &next
			}
			return nil
		}
	}
	for index, candidate := range episodes {
		if candidate.Provider == current.Provider && candidate.Season == current.Season && candidate.Number == current.Number && candidate.Number > 0 {
			if index+1 < len(episodes) {
				next := episodes[index+1]
				return &next
			}
			return nil
		}
	}
	return nil
}

func (e *Engine) historyFor(key string) (domain.History, bool) {
	e.mu.Lock()
	db := e.store
	e.mu.Unlock()
	if db == nil {
		return domain.History{}, false
	}
	var item domain.History
	if err := db.Get("history", key, &item); err != nil {
		return domain.History{}, false
	}
	return item, true
}

func cleanPlaybackError(message string) string {
	message = strings.TrimSpace(message)
	if message == "" {
		return "nenhuma fonte de vídeo disponível para este episódio"
	}
	if len([]rune(message)) > 320 {
		message = string([]rune(message)[:320]) + "…"
	}
	return message
}

func (e *Engine) clearCache(ctx context.Context, _ json.RawMessage) (any, *bridge.BridgeError) {
	if err := ctx.Err(); err != nil {
		return nil, bridgeFailure("cancelled", "limpeza de cache cancelada")
	}
	e.mu.Lock()
	db := e.store
	e.mu.Unlock()
	if db == nil {
		return nil, bridgeFailure("engine_unavailable", "banco mobile não inicializado")
	}
	if _, err := db.DB.Exec(`DELETE FROM cache`); err != nil {
		return nil, &bridge.BridgeError{Code: "cache_clear_failed", Message: "não foi possível limpar o cache", Retryable: true}
	}
	e.emitEvent("system.cache.cleared", map[string]bool{"cleared": true})
	return map[string]bool{"cleared": true}, nil
}
