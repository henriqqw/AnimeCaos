package mobile

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"github.com/henriqqw/animecaos/internal/domain"
	"github.com/henriqqw/animecaos/internal/providers"
	"github.com/henriqqw/animecaos/mobile/bridge"
)

func decodeBridgeResult(t *testing.T, raw string, target any) {
	t.Helper()
	var response bridge.Response
	if err := json.Unmarshal([]byte(raw), &response); err != nil {
		t.Fatal(err)
	}
	if response.Error != nil {
		t.Fatalf("chamada falhou: %+v", response.Error)
	}
	if target != nil {
		if err := json.Unmarshal(response.Result, target); err != nil {
			t.Fatal(err)
		}
	}
}

func drainEngineEvents(e *Engine) []testEventEnvelope {
	var events []testEventEnvelope
	for {
		raw := e.NextEvent(15)
		if raw == "" {
			return events
		}
		var event testEventEnvelope
		if err := json.Unmarshal([]byte(raw), &event); err == nil {
			events = append(events, event)
		}
	}
}

func eventNamed(events []testEventEnvelope, name string) (testEventEnvelope, bool) {
	for _, event := range events {
		if event.Name == name {
			return event, true
		}
	}
	return testEventEnvelope{}, false
}

func TestDownloadQueueKeepsPipelineAndReconcilesWithHost(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "private")
	e := NewEngine()
	if err := e.Start(dir); err != nil {
		t.Fatal(err)
	}
	_ = nextEvent(t, e, time.Second)

	anime := domain.Anime{ID: "fixture-1", Provider: "fixture", Title: "Fixture Anime"}
	episodeOne := domain.Episode{ID: "ep-1", AnimeID: "fixture-1", Provider: "fixture", Title: "Um", Number: 1, Season: 1}
	episodeTwo := domain.Episode{ID: "ep-2", AnimeID: "fixture-1", Provider: "fixture", Title: "Dois", Number: 2, Season: 1}
	episodeThree := domain.Episode{ID: "ep-3", AnimeID: "fixture-1", Provider: "fixture", Title: "Três", Number: 3, Season: 1}
	enqueue := func(id string, episodes ...domain.Episode) []downloadItem {
		t.Helper()
		raw := e.Call(hostPayload(t, id, "download.enqueue", map[string]any{
			"anime":    anime,
			"episodes": episodes,
			"audio":    "legendado",
		}))
		var items []downloadItem
		decodeBridgeResult(t, raw, &items)
		return items
	}

	items := enqueue("enqueue-all", episodeOne, episodeTwo, episodeThree)
	if len(items) != 3 {
		t.Fatalf("downloads enfileirados = %d, esperava 3: %+v", len(items), items)
	}
	for _, item := range items {
		if item.Status != downloadStatusQueued || item.Audio != "legendado" || item.Anime.ID != anime.ID || item.Episode.AnimeID != anime.ID {
			t.Fatalf("registro enfileirado inesperado: %+v", item)
		}
	}
	events := drainEngineEvents(e)
	if _, ok := eventNamed(events, "download.request"); !ok {
		t.Fatalf("download.request não foi emitido: %+v", events)
	}
	if _, ok := eventNamed(events, "download.changed"); !ok {
		t.Fatalf("download.changed não foi emitido após enfileirar: %+v", events)
	}

	claim := func(id string) downloadClaimResult {
		t.Helper()
		var result downloadClaimResult
		decodeBridgeResult(t, e.CallHost(hostPayload(t, id, "download.claim", map[string]any{})), &result)
		return result
	}
	update := func(id, key, status string, progress float64, bytes, total int64, message string) downloadItem {
		t.Helper()
		var item downloadItem
		decodeBridgeResult(t, e.CallHost(hostPayload(t, id, "download.update", map[string]any{
			"key":             key,
			"status":          status,
			"progress":        progress,
			"bytesDownloaded": bytes,
			"totalBytes":      total,
			"error":           message,
		})), &item)
		return item
	}

	settings := e.mobileSettings()
	settings.Concurrent = 1
	if err := e.store.Put("settings", "app", settings); err != nil {
		t.Fatal(err)
	}
	first := claim("claim-first")
	if first.Item == nil || first.Item.Key != "fixture:ep-1" || first.Item.Status != downloadStatusStarting {
		t.Fatalf("primeiro claim inesperado: %+v", first.Item)
	}
	secondItem := claim("claim-second")
	if secondItem.Item == nil || secondItem.Item.Key != "fixture:ep-2" || secondItem.Item.Status != downloadStatusStarting {
		t.Fatalf("segundo claim em pipeline inesperado: %+v", secondItem.Item)
	}
	if blocked := claim("claim-blocked"); blocked.Item != nil {
		t.Fatalf("terceiro episódio foi reivindicado com dois já em voo: %+v", blocked.Item)
	}

	progressed := update("update-progress", "fixture:ep-1", downloadStatusDownloading, 42.5, 4250, 10000, "")
	if progressed.Status != downloadStatusDownloading || progressed.Progress != 42.5 || progressed.BytesDownloaded != 4250 || progressed.TotalBytes != 10000 {
		t.Fatalf("progresso do download não foi aplicado: %+v", progressed)
	}
	if blocked := claim("claim-still-blocked"); blocked.Item != nil {
		t.Fatalf("novo episódio foi reivindicado com download ativo e próximo em voo: %+v", blocked.Item)
	}
	completed := update("update-complete", "fixture:ep-1", downloadStatusCompleted, 80, 10000, 10000, "erro ignorado")
	if completed.Status != downloadStatusCompleted || completed.Progress != 100 || completed.Error != "" {
		t.Fatalf("conclusão do download não foi normalizada: %+v", completed)
	}

	third := claim("claim-third")
	if third.Item == nil || third.Item.Key != "fixture:ep-3" || third.Item.Status != downloadStatusStarting {
		t.Fatalf("terceiro claim inesperado: %+v", third.Item)
	}
	if blocked := claim("claim-after-third"); blocked.Item != nil {
		t.Fatalf("novo episódio foi reivindicado com a janela cheia de novo: %+v", blocked.Item)
	}
	var removedThird []downloadItem
	decodeBridgeResult(t, e.Call(hostPayload(t, "remove-third", "download.remove", map[string]any{"key": "fixture:ep-3"})), &removedThird)
	if len(removedThird) != 2 {
		t.Fatalf("remoção do terceiro download inesperada: %+v", removedThird)
	}
	_ = drainEngineEvents(e)
	failed := update("update-fail", "fixture:ep-2", downloadStatusFailed, 10, 1000, 5000, "fonte recusou a conexão")
	if failed.Status != downloadStatusFailed || failed.Error != "fonte recusou a conexão" || failed.Progress != 10 {
		t.Fatalf("falha do download inesperada: %+v", failed)
	}

	var removed []downloadItem
	decodeBridgeResult(t, e.Call(hostPayload(t, "remove-second", "download.remove", map[string]any{"key": "fixture:ep-2"})), &removed)
	if len(removed) != 1 || removed[0].Key != "fixture:ep-1" || removed[0].Status != downloadStatusCompleted {
		t.Fatalf("remoção do download inesperada: %+v", removed)
	}
	events = drainEngineEvents(e)
	cancelEvent, ok := eventNamed(events, "download.cancel")
	if !ok {
		t.Fatalf("download.cancel não foi emitido: %+v", events)
	}
	var cancelData map[string][]string
	if err := json.Unmarshal(cancelEvent.Data, &cancelData); err != nil || len(cancelData["keys"]) != 1 || cancelData["keys"][0] != "fixture:ep-2" {
		t.Fatalf("payload de cancelamento inesperado: %s err=%v", string(cancelEvent.Data), err)
	}

	var synced []downloadItem
	decodeBridgeResult(t, e.CallHost(hostPayload(t, "sync-missing", "download.sync", map[string]any{"items": []any{}})), &synced)
	if len(synced) != 1 || synced[0].Status != downloadStatusFailed || synced[0].Error == "" || synced[0].Progress != 0 {
		t.Fatalf("completed ausente no host deveria virar falha explícita: %+v", synced)
	}
	var resynced []downloadItem
	decodeBridgeResult(t, e.CallHost(hostPayload(t, "sync-native", "download.sync", map[string]any{
		"items": []any{map[string]any{
			"key": "fixture:ep-1", "status": "completed", "progress": 100, "bytesDownloaded": 10000, "totalBytes": 10000,
		}},
	})), &resynced)
	if len(resynced) != 1 || resynced[0].Status != downloadStatusCompleted || resynced[0].Progress != 100 {
		t.Fatalf("sincronização com o host não restaurou o episódio concluído: %+v", resynced)
	}

	var list []downloadItem
	decodeBridgeResult(t, e.Call(hostPayload(t, "list-web", "download.list", map[string]any{})), &list)
	if len(list) != 1 || list[0].Key != "fixture:ep-1" {
		t.Fatalf("download.list inesperado: %+v", list)
	}
	assertEngineError(t, e.Call(hostPayload(t, "enqueue-invalid", "download.enqueue", map[string]any{"anime": anime, "episodes": []any{}})), "invalid_arguments")
	assertEngineError(t, e.CallHost(hostPayload(t, "update-missing", "download.update", map[string]any{"key": "fixture:unknown", "status": "completed"})), "download_not_found")
	e.Close()

	restarted := NewEngine()
	if err := restarted.Start(dir); err != nil {
		t.Fatal(err)
	}
	defer restarted.Close()
	_ = nextEvent(t, restarted, time.Second)
	var persisted []downloadItem
	decodeBridgeResult(t, restarted.Call(hostPayload(t, "list-restart", "download.list", map[string]any{})), &persisted)
	if len(persisted) != 1 || persisted[0].Key != "fixture:ep-1" || persisted[0].Status != downloadStatusCompleted {
		t.Fatalf("downloads não persistiram no banco privado: %+v", persisted)
	}
}

func TestPlaybackPrefersCompletedDownloadAndAdvancesOffline(t *testing.T) {
	e := NewEngine()
	if err := e.Start(filepath.Join(t.TempDir(), "private")); err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	_ = nextEvent(t, e, time.Second)

	anime := domain.Anime{ID: "fixture-1", Provider: "fixture", Title: "Fixture Anime"}
	episodeOne := domain.Episode{ID: "ep-1", AnimeID: "fixture-1", Provider: "fixture", Title: "Um", Number: 1, Season: 1}
	episodeTwo := domain.Episode{ID: "ep-2", AnimeID: "fixture-1", Provider: "fixture", Title: "Dois", Number: 2, Season: 1}
	episodeThree := domain.Episode{ID: "ep-3", AnimeID: "fixture-1", Provider: "fixture", Title: "Três", Number: 3, Season: 1}
	raw := e.Call(hostPayload(t, "enqueue-offline", "download.enqueue", map[string]any{
		"anime":    anime,
		"episodes": []domain.Episode{episodeOne, episodeTwo, episodeThree},
		"audio":    "legendado",
	}))
	var queued []downloadItem
	decodeBridgeResult(t, raw, &queued)
	if len(queued) != 3 {
		t.Fatalf("esperava 3 downloads enfileirados: %+v", queued)
	}
	drainEngineEvents(e)

	complete := func(id, key string) {
		t.Helper()
		var claim downloadClaimResult
		decodeBridgeResult(t, e.CallHost(hostPayload(t, "claim-"+id, "download.claim", map[string]any{})), &claim)
		if claim.Item == nil || claim.Item.Key != key {
			t.Fatalf("claim de %s inesperado: %+v", key, claim.Item)
		}
		var updated downloadItem
		decodeBridgeResult(t, e.CallHost(hostPayload(t, "complete-"+id, "download.update", map[string]any{
			"key": key, "status": "completed", "progress": 100, "bytesDownloaded": 9000, "totalBytes": 9000,
		})), &updated)
		if updated.Status != downloadStatusCompleted {
			t.Fatalf("update de %s não concluiu: %+v", key, updated)
		}
	}
	complete("one", "fixture:ep-1")
	complete("two", "fixture:ep-2")
	// ep-3 fica pendente e não pode entrar no autoplay offline.
	drainEngineEvents(e)

	// O caminho offline não pode depender do catálogo online.
	e.mu.Lock()
	e.catalog = &providers.Catalog{}
	e.mu.Unlock()

	var saved []mobileHistoryItem
	decodeBridgeResult(t, e.CallHost(hostPayload(t, "history-progress", "history.save", map[string]any{
		"anime": anime, "episode": episodeOne, "position": 120, "duration": 1440, "completed": false,
	})), &saved)
	if len(saved) != 1 || !saved[0].Completed && saved[0].Progress <= 0 {
		t.Fatalf("progresso salvo inesperado: %+v", saved)
	}

	var ack playerPrepareAck
	decodeBridgeResult(t, e.Call(hostPayload(t, "prepare-offline", "player.prepare", map[string]any{
		"anime": anime, "episode": episodeOne, "audio": "legendado",
	})), &ack)
	if !ack.Offline || ack.DownloadKey != "fixture:ep-1" || !ack.NextEpisode || ack.Kind != "offline" || !ack.Resume || ack.StartPosition != 120 {
		t.Fatalf("ack offline inesperado: %+v", ack)
	}
	events := drainEngineEvents(e)
	openEvent, ok := eventNamed(events, "player.open")
	if !ok {
		t.Fatalf("player.open não foi emitido: %+v", events)
	}
	var plan playbackPlan
	if err := json.Unmarshal(openEvent.Data, &plan); err != nil {
		t.Fatal(err)
	}
	if !plan.Offline || plan.DownloadKey != "fixture:ep-1" || len(plan.Sources) != 0 || plan.NextEpisode == nil || plan.NextEpisode.ID != "ep-2" || plan.Kind != "offline" {
		t.Fatalf("plano offline inesperado: %+v", plan)
	}
	if plan.StartPosition != 120 || !plan.Resume || !plan.Autoplay {
		t.Fatalf("retomada/autoplay offline inesperados: %+v", plan)
	}

	var nextPlan playbackPlan
	decodeBridgeResult(t, e.CallHost(hostPayload(t, "next-offline", "player.plan", map[string]any{
		"anime": anime, "episode": episodeTwo, "audio": "legendado", "resume": false,
	})), &nextPlan)
	if !nextPlan.Offline || nextPlan.DownloadKey != "fixture:ep-2" || nextPlan.NextEpisode != nil || nextPlan.StartPosition != 0 || nextPlan.Resume {
		t.Fatalf("próximo episódio offline inesperado: %+v", nextPlan)
	}

	// Sem fonte com o áudio pedido, o arquivo com o outro áudio ainda serve.
	var other playerPrepareAck
	decodeBridgeResult(t, e.Call(hostPayload(t, "prepare-audio-mismatch", "player.prepare", map[string]any{
		"anime": anime, "episode": episodeOne, "audio": "dublado",
	})), &other)
	if !other.Offline || other.Audio != "legendado" {
		t.Fatalf("plano com o outro áudio inesperado: %+v", other)
	}
	// Sem download concluído e sem catálogo, não há plano.
	assertEngineError(t, e.Call(hostPayload(t, "prepare-not-downloaded", "player.prepare", map[string]any{
		"anime": anime, "episode": episodeThree, "audio": "legendado",
	})), "playback_unavailable")
}

type mobileDownloadFixtureProvider struct {
	streams []domain.Stream
	detail  domain.Detail
}

func (p *mobileDownloadFixtureProvider) Name() string { return "fixture" }
func (p *mobileDownloadFixtureProvider) Search(context.Context, string, int) (domain.SearchResult, error) {
	return domain.SearchResult{}, nil
}
func (p *mobileDownloadFixtureProvider) Details(context.Context, domain.Anime) (domain.Detail, error) {
	return p.detail, nil
}
func (p *mobileDownloadFixtureProvider) Resolve(context.Context, domain.Episode) ([]domain.Stream, error) {
	return p.streams, nil
}

func TestDownloadClaimPreservesEpisodeOrderWithinSameRequest(t *testing.T) {
	e := NewEngine()
	if err := e.Start(filepath.Join(t.TempDir(), "private")); err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	_ = nextEvent(t, e, time.Second)

	anime := domain.Anime{ID: "fixture-1", Provider: "fixture", Title: "Fixture Anime"}
	episodes := []domain.Episode{
		{ID: "ep-1", AnimeID: "fixture-1", Provider: "fixture", Number: 1, Season: 1},
		{ID: "ep-2", AnimeID: "fixture-1", Provider: "fixture", Number: 2, Season: 1},
		{ID: "ep-10", AnimeID: "fixture-1", Provider: "fixture", Number: 10, Season: 1},
	}
	var queued []downloadItem
	decodeBridgeResult(t, e.Call(hostPayload(t, "enqueue-order", "download.enqueue", map[string]any{
		"anime": anime, "episodes": episodes, "audio": "legendado",
	})), &queued)
	if len(queued) != 3 {
		t.Fatalf("esperava 3 episódios enfileirados: %+v", queued)
	}
	drainEngineEvents(e)

	want := []string{"fixture:ep-1", "fixture:ep-2", "fixture:ep-10"}
	for _, key := range want {
		var claim downloadClaimResult
		decodeBridgeResult(t, e.CallHost(hostPayload(t, "claim-"+key, "download.claim", map[string]any{})), &claim)
		if claim.Item == nil || claim.Item.Key != key {
			t.Fatalf("ordem de download inesperada: queria %s, veio %+v", key, claim.Item)
		}
		var updated downloadItem
		decodeBridgeResult(t, e.CallHost(hostPayload(t, "complete-"+key, "download.update", map[string]any{
			"key": key, "status": "completed", "progress": 100,
		})), &updated)
	}
}

func TestOfflineAutoplayIgnoresDownloadInAnotherAudio(t *testing.T) {
	e := NewEngine()
	if err := e.Start(filepath.Join(t.TempDir(), "private")); err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	_ = nextEvent(t, e, time.Second)

	anime := domain.Anime{ID: "fixture-1", Provider: "fixture", Title: "Fixture Anime"}
	episodeOne := domain.Episode{ID: "ep-1", AnimeID: "fixture-1", Provider: "fixture", Number: 1, Season: 1}
	episodeTwo := domain.Episode{ID: "ep-2", AnimeID: "fixture-1", Provider: "fixture", Number: 2, Season: 1}
	complete := func(episode domain.Episode, audio string) {
		t.Helper()
		var queued []downloadItem
		decodeBridgeResult(t, e.Call(hostPayload(t, "enqueue-"+episode.ID, "download.enqueue", map[string]any{
			"anime": anime, "episodes": []domain.Episode{episode}, "audio": audio,
		})), &queued)
		drainEngineEvents(e)
		var claim downloadClaimResult
		decodeBridgeResult(t, e.CallHost(hostPayload(t, "claim-"+episode.ID, "download.claim", map[string]any{})), &claim)
		if claim.Item == nil || claim.Item.Key != downloadKeyForEpisode(episode) || claim.Item.Audio != audio {
			t.Fatalf("claim inesperado para %s/%s: %+v", episode.ID, audio, claim.Item)
		}
		decodeBridgeResult(t, e.CallHost(hostPayload(t, "complete-"+episode.ID, "download.update", map[string]any{
			"key": downloadKeyForEpisode(episode), "status": "completed", "progress": 100,
		})), &downloadItem{})
	}
	complete(episodeOne, "legendado")
	complete(episodeTwo, "dublado")
	drainEngineEvents(e)

	e.mu.Lock()
	e.catalog = &providers.Catalog{}
	e.mu.Unlock()

	var ack playerPrepareAck
	decodeBridgeResult(t, e.Call(hostPayload(t, "prepare-mixed-audio", "player.prepare", map[string]any{
		"anime": anime, "episode": episodeOne, "audio": "legendado",
	})), &ack)
	if !ack.Offline || ack.DownloadKey != downloadKeyForEpisode(episodeOne) || ack.NextEpisode {
		t.Fatalf("autoplay offline deveria ignorar episódio baixado em outro áudio: %+v", ack)
	}
}

func TestDownloadPlanResolvesSourcesOnlyForTrustedHost(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/vnd.apple.mpegurl")
		_, _ = w.Write([]byte("#EXTM3U\n#EXT-X-VERSION:3\n"))
	}))
	defer server.Close()
	e := NewEngine()
	if err := e.Start(filepath.Join(t.TempDir(), "private")); err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	_ = nextEvent(t, e, time.Second)

	provider := &mobileDownloadFixtureProvider{
		streams: []domain.Stream{{
			URL:     server.URL + "/playlist.m3u8",
			Kind:    "hls",
			Audio:   "legendado",
			Source:  "fixture",
			Headers: map[string]string{"Referer": "https://fixture.invalid/"},
		}},
		detail: domain.Detail{
			Anime:    domain.Anime{ID: "fixture-1", Provider: "fixture", Title: "Fixture Anime"},
			Episodes: []domain.Episode{{ID: "ep-1", AnimeID: "fixture-1", Provider: "fixture", Title: "Um", Number: 1, Season: 1}},
		},
	}
	e.catalog = &providers.Catalog{Providers: []domain.AnimeProvider{provider}, Store: e.store}

	anime := domain.Anime{ID: "fixture-1", Provider: "fixture", Title: "Fixture Anime"}
	episode := domain.Episode{ID: "ep-1", AnimeID: "fixture-1", Provider: "fixture", Title: "Um", Number: 1, Season: 1}
	assertEngineError(t, e.Call(hostPayload(t, "plan-web-denied", "download.plan", map[string]any{
		"anime": anime, "episode": episode, "audio": "legendado",
	})), "method_not_allowed")

	var plan downloadPlanResult
	decodeBridgeResult(t, e.CallHost(hostPayload(t, "plan-host", "download.plan", map[string]any{
		"anime": anime, "episode": episode, "audio": "legendado",
	})), &plan)
	if len(plan.Sources) == 0 || plan.Sources[0].URL != server.URL+"/playlist.m3u8" || plan.Sources[0].Kind != "hls" || plan.Sources[0].Headers["Referer"] != "https://fixture.invalid/" {
		t.Fatalf("download.plan inesperado: %+v", plan)
	}
}
