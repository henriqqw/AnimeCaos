package mobile

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"math"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/henriqqw/animecaos/internal/domain"
	"github.com/henriqqw/animecaos/internal/integrations"
	"github.com/henriqqw/animecaos/internal/media"
	"github.com/henriqqw/animecaos/internal/netx"
	"github.com/henriqqw/animecaos/internal/providers"
	"github.com/henriqqw/animecaos/internal/tracking"
	"github.com/henriqqw/animecaos/mobile/bridge"
)

const (
	maxPlayerSources   = 6
	maxSourceChecks    = 4
	playerResolveLimit = 50 * time.Second
	adjacentGrace      = 3 * time.Second
	// An episode counts as watched from here on, as on the desktop.
	watchedFraction = 0.8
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
	Session         string          `json:"session"`
	Anime           domain.Anime    `json:"anime"`
	Episode         domain.Episode  `json:"episode"`
	PreviousEpisode *domain.Episode `json:"previousEpisode,omitempty"`
	NextEpisode     *domain.Episode `json:"nextEpisode,omitempty"`
	Audio           string          `json:"audio"`
	Kind            string          `json:"kind"`
	Quality         string          `json:"quality,omitempty"`
	SelectedSource  string          `json:"selectedSource,omitempty"`
	StartPosition   float64         `json:"startPosition"`
	Resume          bool            `json:"resume"`
	Autoplay        bool            `json:"autoplay"`
	SkipMode        string          `json:"skipMode"`
	Offline         bool            `json:"offline,omitempty"`
	DownloadKey     string          `json:"downloadKey,omitempty"`
	Sources         []playerSource  `json:"sources,omitempty"`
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
	db := e.store
	anime := *args.Anime
	anime.Availability = nil
	episode := *args.Episode
	now := time.Now().Unix()
	position := args.Position
	// As on the desktop, an episode played to the end does not resume there.
	// The companion meta marks it as completed.
	if args.Completed {
		position = 0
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
		return nil, retryable("history_write_failed", "não foi possível salvar o histórico")
	}
	if err := db.Put("history_meta", anime.Key(), meta); err != nil {
		return nil, retryable("history_write_failed", "não foi possível salvar o progresso")
	}
	if args.Completed || (meta.Duration > 0 && position >= meta.Duration*watchedFraction) {
		e.recordWatched(anime, episode, meta.Duration)
	}
	return e.historyGet(ctx, nil)
}

// recordWatched puts the episode in the activity log. The player saves its
// position every few seconds, so only the first save of the day that counts as
// watched reaches the connected accounts.
func (e *Engine) recordWatched(anime domain.Anime, episode domain.Episode, duration float64) {
	entry, ok := tracking.WatchedEntry(anime, episode, duration)
	if !ok {
		return
	}
	if added, err := tracking.RecordActivity(e.store, entry, time.Now()); err != nil || !added {
		return
	}
	e.background(workSync, "sync.failed", func(ctx context.Context) error {
		return e.tracker.Watched(ctx, anime, episode)
	})
}

// playerSkips gives the opening, ending and recap times of the episode that is
// playing. Without times, or with AniSkip out of reach, the player goes on.
func (e *Engine) playerSkips(ctx context.Context, raw json.RawMessage) (any, *bridge.BridgeError) {
	var args struct {
		Anime    *domain.Anime   `json:"anime"`
		Episode  *domain.Episode `json:"episode"`
		Duration float64         `json:"duration"`
	}
	if json.Unmarshal(raw, &args) != nil || !validAnimeForPlayback(args.Anime) || !validEpisodeForPlayback(args.Episode) {
		return nil, bridgeFailure("invalid_arguments", "anime e episódio válidos são obrigatórios")
	}
	out := struct {
		Skips []integrations.SkipTime `json:"skips"`
	}{Skips: []integrations.SkipTime{}}
	id, number, ok := tracking.SkipEpisode(*args.Anime, *args.Episode)
	if !ok {
		return out, nil
	}
	skipCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	if times, err := e.aniskip.Times(skipCtx, id, number, args.Duration); err == nil && times != nil {
		out.Skips = times
	}
	return out, nil
}

func (e *Engine) loadHistoryMeta(key string) mobileHistoryMeta {
	var meta mobileHistoryMeta
	_ = e.store.Get("history_meta", key, &meta)
	return meta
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
		return nil, retryable("player_unavailable", "não foi possível abrir o player agora")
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
	settings := e.mobileSettings()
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
	// A completed download is preferred over any online source, so a saved
	// episode plays without a connection.
	saved, downloaded := e.completedDownloadForEpisode(episode)
	if downloaded && (saved.Audio == "" || saved.Audio == chosenAudio) {
		return e.offlinePlan(saved, anime, episode, chosenAudio, resumeWanted, settings), nil
	}
	catalog := e.catalog
	// The neighbours come from the details, usually cached by the screen that
	// opened the player. They load beside the sources and hold the player for
	// a moment at most.
	adjacent := make(chan [2]*domain.Episode, 1)
	adjacentCtx, stopAdjacent := context.WithTimeout(ctx, playerResolveLimit)
	defer stopAdjacent()
	go func() {
		previous, next := adjacentEpisodes(adjacentCtx, catalog, anime, episode)
		adjacent <- [2]*domain.Episode{previous, next}
	}()
	sources, failure := e.resolvePlayerSources(ctx, catalog, anime, episode, chosenAudio)
	if failure != nil {
		// The file with the other audio is better than an error.
		if downloaded && ctx.Err() == nil {
			return e.offlinePlan(saved, anime, episode, chosenAudio, resumeWanted, settings), nil
		}
		return nil, failure
	}

	selected := sources[0]
	startPosition, resumed := e.resumePositionFor(anime, episode, resumeWanted)

	var neighbours [2]*domain.Episode
	select {
	case neighbours = <-adjacent:
	case <-time.After(adjacentGrace):
	case <-ctx.Done():
		return nil, bridgeFailure("cancelled", "preparação do episódio cancelada")
	}
	plan := &playbackPlan{
		Session:         media.ID(),
		Anime:           anime,
		Episode:         episode,
		PreviousEpisode: neighbours[0],
		NextEpisode:     neighbours[1],
		Audio:           selected.Audio,
		Kind:            selected.Kind,
		Quality:         selected.Quality,
		SelectedSource:  selected.Source,
		StartPosition:   startPosition,
		Resume:          resumed,
		Autoplay:        settings.Autoplay,
		SkipMode:        settings.SkipMode,
		Sources:         sources,
	}
	return plan, nil
}

func (e *Engine) offlinePlan(item downloadItem, anime domain.Anime, episode domain.Episode, chosenAudio string, resumeWanted bool, settings domain.Settings) *playbackPlan {
	audio := item.Audio
	if audio == "" {
		audio = chosenAudio
	}
	position, resumed := e.resumePositionFor(anime, episode, resumeWanted)
	previous, next := e.adjacentDownloads(anime, episode, audio)
	return &playbackPlan{
		Session:         media.ID(),
		Anime:           anime,
		Episode:         episode,
		PreviousEpisode: previous,
		NextEpisode:     next,
		Audio:           audio,
		Kind:            "offline",
		StartPosition:   position,
		Resume:          resumed,
		Autoplay:        settings.Autoplay,
		SkipMode:        settings.SkipMode,
		Offline:         true,
		DownloadKey:     item.Key,
	}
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
	sources := validatePlayerSources(resolveCtx, rawSources)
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
		extra := validatePlayerSources(resolveCtx, alternates)
		sources = mergePlayerSources(sources, extra)
	}
	if ctx.Err() != nil {
		return nil, bridgeFailure("cancelled", "preparação do episódio cancelada")
	}
	if len(sources) == 0 && errors.Is(resolveCtx.Err(), context.DeadlineExceeded) {
		return nil, retryable("playback_timeout", "a fonte de vídeo demorou demais para responder")
	}
	if len(sources) == 0 {
		message := "nenhuma fonte de vídeo disponível para este episódio"
		if firstErr != nil {
			message = readableError(firstErr)
		}
		return nil, retryable("playback_unavailable", message)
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
	streams, err := provider.Resolve(ctx, ep)
	for i := range streams {
		if streams[i].Source == "" {
			streams[i].Source = ep.Provider
		}
	}
	return streams, err
}

// validatePlayerSources keeps the streams that answer, in the order they came.
// The checks run beside each other: in a row, one server that does not answer
// would hold the episode for the whole time limit of its check.
func validatePlayerSources(ctx context.Context, input []domain.Stream) []playerSource {
	candidates := make([]domain.Stream, 0, len(input))
	seen := map[string]bool{}
	for _, stream := range input {
		stream.URL = strings.TrimSpace(stream.URL)
		if !strings.EqualFold(strings.TrimSpace(stream.Kind), "hls") {
			stream.Kind = "file"
		} else {
			stream.Kind = "hls"
		}
		key := stream.Kind + "\x00" + stream.URL
		if stream.URL == "" || seen[key] || len(candidates) == maxPlayerSources*2 {
			continue
		}
		seen[key] = true
		candidates = append(candidates, stream)
	}
	playable := make([]bool, len(candidates))
	slots := make(chan struct{}, maxSourceChecks)
	var wg sync.WaitGroup
	for i, stream := range candidates {
		wg.Go(func() {
			slots <- struct{}{}
			defer func() { <-slots }()
			playable[i] = validatePlaybackCandidate(ctx, stream) == nil
		})
	}
	wg.Wait()
	out := make([]playerSource, 0, len(candidates))
	for i, stream := range candidates {
		if playable[i] {
			out = append(out, playerSourceOf(stream))
		}
	}
	return out
}

// playerSourceOf keeps the master HLS playlist, so that ExoPlayer changes the
// quality with the network. The desktop gateway picks the highest variant,
// which would lock a phone to one bitrate.
func playerSourceOf(stream domain.Stream) playerSource {
	height := max(stream.Height, qualityHeight(stream.Qualities))
	quality := strings.TrimSpace(strings.Join(stream.Qualities, " "))
	if height > 0 {
		quality = fmt.Sprintf("%dp", height)
	} else if stream.Kind == "hls" {
		quality = "auto"
	}
	headers := maps.Clone(stream.Headers)
	if headers == nil {
		headers = map[string]string{}
	}
	if headers["User-Agent"] == "" {
		headers["User-Agent"] = netx.UserAgent // the one the check used
	}
	return playerSource{
		URL:       stream.URL,
		Kind:      stream.Kind,
		Audio:     strings.ToLower(strings.TrimSpace(stream.Audio)),
		Source:    strings.TrimSpace(stream.Source),
		Quality:   quality,
		Height:    height,
		Bandwidth: stream.Bandwidth,
		Headers:   headers,
	}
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

// adjacentEpisodes finds the episodes before and after current in the list the
// details screen shows.
func adjacentEpisodes(ctx context.Context, catalog *providers.Catalog, anime domain.Anime, current domain.Episode) (previous, next *domain.Episode) {
	detail, err := catalog.Details(ctx, anime)
	if err != nil {
		return nil, nil
	}
	index := slices.IndexFunc(detail.Episodes, func(ep domain.Episode) bool {
		return ep.Provider == current.Provider && ep.ID == current.ID
	})
	if index < 0 && current.Number > 0 {
		index = slices.IndexFunc(detail.Episodes, func(ep domain.Episode) bool {
			return ep.Provider == current.Provider && ep.Season == current.Season && ep.Number == current.Number
		})
	}
	return around(detail.Episodes, index)
}

func around(episodes []domain.Episode, index int) (previous, next *domain.Episode) {
	if index < 0 {
		return nil, nil
	}
	if index > 0 {
		previous = &episodes[index-1]
	}
	if index+1 < len(episodes) {
		next = &episodes[index+1]
	}
	return previous, next
}

func (e *Engine) historyFor(key string) (domain.History, bool) {
	var item domain.History
	err := e.store.Get("history", key, &item)
	return item, err == nil
}

// cleanMessage keeps an error short enough for the interface.
