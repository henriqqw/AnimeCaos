package mobile

import (
	"encoding/json"
	"path/filepath"
	"testing"
	"time"

	"github.com/henriqqw/animecaos/internal/domain"
	"github.com/henriqqw/animecaos/mobile/bridge"
)

// hostPayload encodes one versioned bridge request the same way Kotlin does.
func hostPayload(t *testing.T, id, method string, args any) string {
	t.Helper()
	payload, err := json.Marshal(map[string]any{
		"version": 1,
		"id":      id,
		"method":  method,
		"args":    args,
	})
	if err != nil {
		t.Fatal(err)
	}
	return string(payload)
}

func TestWebBridgeRejectsHostOnlyMethods(t *testing.T) {
	e := NewEngine()
	if err := e.Start(filepath.Join(t.TempDir(), "private")); err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	_ = nextEvent(t, e, time.Second)

	for _, method := range []string{"history.save", "player.plan", "manga.page", "download.claim", "download.update", "download.sync", "download.plan"} {
		assertEngineError(t, e.Call(hostPayload(t, "web-denied", method, map[string]any{})), "method_not_allowed")
	}
	// The trusted host reaches the same methods and their regular argument validation.
	for _, method := range []string{"history.save", "player.plan", "manga.page", "download.update", "download.plan"} {
		assertEngineError(t, e.CallHost(hostPayload(t, "host-invalid", method, map[string]any{})), "invalid_arguments")
	}
	assertEngineErrorAbsent(t, e.CallHost(hostPayload(t, "host-claim-empty", "download.claim", map[string]any{})))
	assertEngineErrorAbsent(t, e.CallHost(hostPayload(t, "host-sync-empty", "download.sync", map[string]any{})))
	assertEngineErrorAbsent(t, e.Call(hostPayload(t, "web-health", "system.health", map[string]any{})))
	assertEngineErrorAbsent(t, e.CallHost(hostPayload(t, "host-health", "system.health", map[string]any{})))
	assertEngineError(t, e.Call(hostPayload(t, "web-prepare-invalid", "player.prepare", map[string]any{})), "invalid_arguments")
}

func TestHistorySaveTracksProgressCompletionAndRemoval(t *testing.T) {
	e := NewEngine()
	if err := e.Start(filepath.Join(t.TempDir(), "private")); err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	_ = nextEvent(t, e, time.Second)

	anime := domain.Anime{ID: "fixture-1", Provider: "animefire", Title: "Fixture Anime"}
	episode := domain.Episode{ID: "ep-1", AnimeID: "fixture-1", Provider: "animefire", Number: 1, Title: "Episódio um"}
	save := func(id string, position, duration float64, completed bool) []mobileHistoryItem {
		raw := e.CallHost(hostPayload(t, id, "history.save", map[string]any{
			"anime":     anime,
			"episode":   episode,
			"position":  position,
			"duration":  duration,
			"completed": completed,
		}))
		var response bridge.Response
		if err := json.Unmarshal([]byte(raw), &response); err != nil {
			t.Fatal(err)
		}
		if response.Error != nil {
			t.Fatalf("history.save falhou: %+v", response.Error)
		}
		var items []mobileHistoryItem
		if err := json.Unmarshal(response.Result, &items); err != nil {
			t.Fatal(err)
		}
		return items
	}

	items := save("save-progress", 300, 1440, false)
	if len(items) != 1 || items[0].Key != "animefire:fixture-1" || items[0].Duration != 1440 || items[0].Completed || items[0].Progress < 20 || items[0].Progress > 21 {
		t.Fatalf("progresso salvo inesperado: %+v", items)
	}

	var listResponse bridge.Response
	if err := json.Unmarshal([]byte(e.Call(hostPayload(t, "history-read", "history.get", map[string]any{}))), &listResponse); err != nil || listResponse.Error != nil {
		t.Fatalf("history.get falhou: %+v err=%v", listResponse, err)
	}
	var viaWeb []mobileHistoryItem
	if err := json.Unmarshal(listResponse.Result, &viaWeb); err != nil || len(viaWeb) != 1 || viaWeb[0].Duration != 1440 || viaWeb[0].Episode.ID != "ep-1" {
		t.Fatalf("history.get não refletiu a gravação do host: %+v err=%v", viaWeb, err)
	}

	items = save("save-completed", 1440, 1440, true)
	if len(items) != 1 || !items[0].Completed || items[0].Progress != 100 || items[0].Position != 1440 {
		t.Fatalf("episódio concluído inesperado: %+v", items)
	}

	// A later save without duration keeps the known duration for the same episode.
	items = save("save-without-duration", 600, 0, false)
	if len(items) != 1 || items[0].Completed || items[0].Duration != 1440 || items[0].Progress < 41 || items[0].Progress > 42 {
		t.Fatalf("duração anterior não foi preservada: %+v", items)
	}

	var removeResponse bridge.Response
	if err := json.Unmarshal([]byte(e.Call(hostPayload(t, "history-remove", "history.remove", map[string]any{"key": "animefire:fixture-1"}))), &removeResponse); err != nil || removeResponse.Error != nil {
		t.Fatalf("history.remove falhou: %+v err=%v", removeResponse, err)
	}
	var afterRemove []mobileHistoryItem
	if err := json.Unmarshal(removeResponse.Result, &afterRemove); err != nil || len(afterRemove) != 0 {
		t.Fatalf("histórico não foi limpo: %+v err=%v", afterRemove, err)
	}
	var meta mobileHistoryMeta
	if err := e.store.Get("history_meta", "animefire:fixture-1", &meta); err == nil {
		t.Fatalf("history_meta órfão permaneceu após remoção: %+v", meta)
	}

	assertEngineError(t, e.CallHost(hostPayload(t, "save-invalid", "history.save", map[string]any{"anime": anime, "episode": episode, "position": -1})), "invalid_arguments")
	assertEngineError(t, e.CallHost(hostPayload(t, "save-missing", "history.save", map[string]any{"anime": anime})), "invalid_arguments")
}

func TestMangaProgressPersistsInPrivateStore(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "private")
	e := NewEngine()
	if err := e.Start(dir); err != nil {
		t.Fatal(err)
	}
	_ = nextEvent(t, e, time.Second)

	manga := domain.Manga{ID: "manga-1", Title: "Manga Fixture", Status: "ongoing"}
	chapter := domain.Chapter{ID: "chapter-1", Title: "Capítulo 1", Number: "1", Language: "pt-br", Pages: 20}
	raw := e.Call(hostPayload(t, "manga-save", "manga.progress.save", map[string]any{"manga": manga, "chapter": chapter, "page": 7}))
	var response bridge.Response
	if err := json.Unmarshal([]byte(raw), &response); err != nil || response.Error != nil {
		t.Fatalf("manga.progress.save falhou: %+v err=%v", response, err)
	}
	var items []domain.MangaProgress
	if err := json.Unmarshal(response.Result, &items); err != nil || len(items) != 1 || items[0].Page != 7 || items[0].Chapter.ID != "chapter-1" {
		t.Fatalf("progresso de mangá inesperado: %+v err=%v", items, err)
	}
	assertEngineError(t, e.Call(hostPayload(t, "manga-invalid", "manga.progress.save", map[string]any{"manga": manga, "chapter": domain.Chapter{}, "page": 0})), "invalid_arguments")
	e.Close()

	restarted := NewEngine()
	if err := restarted.Start(dir); err != nil {
		t.Fatal(err)
	}
	defer restarted.Close()
	_ = nextEvent(t, restarted, time.Second)
	var replay bridge.Response
	if err := json.Unmarshal([]byte(restarted.Call(hostPayload(t, "manga-read", "manga.progress.get", map[string]any{}))), &replay); err != nil || replay.Error != nil {
		t.Fatalf("manga.progress.get falhou: %+v err=%v", replay, err)
	}
	items = nil
	if err := json.Unmarshal(replay.Result, &items); err != nil || len(items) != 1 || items[0].Page != 7 || items[0].Manga.Title != "Manga Fixture" {
		t.Fatalf("progresso de mangá não persistiu: %+v err=%v", items, err)
	}
}

func TestPublishEventValidatesPayloadAndKeepsSequence(t *testing.T) {
	e := NewEngine()
	if err := e.Start(filepath.Join(t.TempDir(), "private")); err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	ready := nextEvent(t, e, time.Second)
	if ready.Name != "system.ready" || ready.Sequence != 1 {
		t.Fatalf("evento inicial inesperado: %+v", ready)
	}
	if e.PublishEvent("system.ready", `{}`) {
		t.Fatal("nome fora do namespace do host foi aceito")
	}
	if e.PublishEvent("history.changed", `["não é objeto"]`) {
		t.Fatal("payload que não é objeto foi aceito")
	}
	if e.PublishEvent("history.changed", `{quebrado`) {
		t.Fatal("JSON inválido foi aceito")
	}
	if !e.PublishEvent("history.changed", `{"episodeId":"ep-1","completed":true}`) {
		t.Fatal("evento válido do host foi recusado")
	}
	event := nextEvent(t, e, time.Second)
	if event.Name != "history.changed" || event.Sequence != 2 {
		t.Fatalf("evento do host inesperado: %+v", event)
	}
	var data map[string]any
	if err := json.Unmarshal(event.Data, &data); err != nil || data["episodeId"] != "ep-1" || data["completed"] != true {
		t.Fatalf("payload do evento do host inesperado: %s err=%v", string(event.Data), err)
	}
}
