package mobile

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/henriqqw/animecaos/internal/domain"
	"github.com/henriqqw/animecaos/internal/netx"
	"github.com/henriqqw/animecaos/internal/tracking"
	"github.com/henriqqw/animecaos/mobile/bridge"
)

func startedEngine(t *testing.T) *Engine {
	t.Helper()
	e := NewEngine()
	e.SetAppVersion("3.4.0")
	if err := e.Start(filepath.Join(t.TempDir(), "private")); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(e.Close)
	_ = nextEvent(t, e, time.Second)
	return e
}

// callHost runs a host call and decodes its result.
func callHost[T any](t *testing.T, e *Engine, id, method string, args any) T {
	t.Helper()
	var response bridge.Response
	if err := json.Unmarshal([]byte(e.CallHost(hostPayload(t, id, method, args))), &response); err != nil || response.Error != nil {
		t.Fatalf("%s falhou: %+v err=%v", method, response.Error, err)
	}
	var out T
	if err := json.Unmarshal(response.Result, &out); err != nil {
		t.Fatal(err)
	}
	return out
}

func TestWatchedEpisodeEntersTheActivityLogOnce(t *testing.T) {
	e := startedEngine(t)
	args := func(position float64, completed bool) map[string]any {
		return map[string]any{
			"anime":    domain.Anime{ID: "frieren", Provider: "animefire", Title: "Frieren"},
			"episode":  domain.Episode{ID: "ep-1", Provider: "animefire", Season: 1, Number: 1},
			"position": position, "duration": 1000, "completed": completed,
		}
	}
	entries := func() int {
		records, err := e.store.Records(tracking.ActivityBucket)
		if err != nil {
			t.Fatal(err)
		}
		return len(records)
	}
	callHost[[]mobileHistoryItem](t, e, "half", "history.save", args(500, false))
	if n := entries(); n != 0 {
		t.Fatalf("metade do episódio contou como visto: %d registros", n)
	}
	callHost[[]mobileHistoryItem](t, e, "eighty", "history.save", args(810, false))
	items := callHost[[]mobileHistoryItem](t, e, "end", "history.save", args(1000, true))
	if n := entries(); n != 1 {
		t.Fatalf("registros = %d; esperava 1", n)
	}
	if len(items) != 1 || !items[0].Completed || items[0].Position != 0 {
		t.Fatalf("episódio concluído deveria voltar ao começo: %+v", items)
	}
}

func TestValidatePlayerSourcesKeepsOrderAndDoesNotAddUpTheWaits(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(300 * time.Millisecond)
		if strings.Contains(r.URL.Path, "broken") {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "video/mp4")
		w.Write(append([]byte("\x00\x00\x00\x18ftypmp42"), make([]byte, 4096)...))
	}))
	t.Cleanup(server.Close)
	var input []domain.Stream
	for _, name := range []string{"a", "broken", "b", "a", "c"} {
		input = append(input, domain.Stream{URL: server.URL + "/" + name + ".mp4", Kind: "file", Qualities: []string{"720p"}})
	}
	started := time.Now()
	got := validatePlayerSources(context.Background(), input)
	if len(got) != 3 || !strings.HasSuffix(got[0].URL, "/a.mp4") || !strings.HasSuffix(got[1].URL, "/b.mp4") || !strings.HasSuffix(got[2].URL, "/c.mp4") {
		t.Fatalf("fontes = %+v", got)
	}
	if got[0].Height != 720 || got[0].Quality != "720p" {
		t.Fatalf("qualidade = %+v", got[0])
	}
	if elapsed := time.Since(started); elapsed > 1100*time.Millisecond {
		t.Fatalf("as checagens somaram as esperas: %s", elapsed)
	}
}

func TestAroundGivesTheNeighbours(t *testing.T) {
	episodes := []domain.Episode{{ID: "1"}, {ID: "2"}, {ID: "3"}}
	if p, n := around(episodes, 0); p != nil || n == nil || n.ID != "2" {
		t.Fatalf("primeiro: %v %v", p, n)
	}
	if p, n := around(episodes, 2); p == nil || p.ID != "2" || n != nil {
		t.Fatalf("último: %v %v", p, n)
	}
	if p, n := around(episodes, -1); p != nil || n != nil {
		t.Fatalf("fora da lista: %v %v", p, n)
	}
}

// mangaDexFixture serves chapters of two pages.
func mangaDexFixture(t *testing.T, e *Engine) {
	t.Helper()
	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/at-home/server/") {
			io.WriteString(w, `{"baseUrl":"`+server.URL+`","chapter":{"hash":"h","data":["1.png","2.png"],"dataSaver":["1.jpg","2.jpg"]}}`)
			return
		}
		w.Header().Set("Content-Type", "image/png")
		io.WriteString(w, "png "+r.URL.Path)
	}))
	t.Cleanup(server.Close)
	e.mangas.Base = server.URL
	e.mangas.Gate.Interval = 0
}

func TestMangaChapterDownloadsAndReadsOffline(t *testing.T) {
	e := startedEngine(t)
	mangaDexFixture(t, e)
	item := domain.Manga{ID: "manga-1", Title: "Mangá"}
	chapter := domain.Chapter{ID: "chapter-1", Number: "1", Language: "pt-br", Pages: 5}

	online := callHost[mangaPageSource](t, e, "online", "manga.page", map[string]any{"chapterId": "chapter-1", "index": 1})
	if len(online.URLs) != 2 || !strings.HasSuffix(online.URLs[0], "/data/h/2.png") || !strings.HasSuffix(online.URLs[1], "/data-saver/h/2.jpg") {
		t.Fatalf("página online = %+v", online)
	}

	callHost[[]mangaDownload](t, e, "enqueue", "manga.download.enqueue", map[string]any{"manga": item, "chapters": []domain.Chapter{chapter}})
	var saved []mangaDownload
	for deadline := time.Now().Add(10 * time.Second); ; time.Sleep(20 * time.Millisecond) {
		saved = callHost[[]mangaDownload](t, e, "list", "manga.download.list", map[string]any{})
		if len(saved) == 1 && saved[0].Status == downloadStatusCompleted {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("capítulo não terminou: %+v", saved)
		}
	}
	if saved[0].Pages != 2 || filepath.IsAbs(saved[0].File) {
		t.Fatalf("registro = %+v", saved[0])
	}
	pages := callHost[[]mangaPageRef](t, e, "pages", "manga.pages", map[string]any{"chapterId": "chapter-1"})
	offline := callHost[mangaPageSource](t, e, "offline", "manga.page", map[string]any{"chapterId": "chapter-1", "index": 0})
	if len(pages) != 2 || offline.File == "" || offline.Entry == "" || len(offline.URLs) != 0 {
		t.Fatalf("leitura offline = %+v, %+v", pages, offline)
	}
	if usage := callHost[storageUsage](t, e, "storage", "system.storage", map[string]any{}); usage.Mangas != 1 || usage.Manga == 0 {
		t.Fatalf("armazenamento = %+v", usage)
	}
	if left := callHost[[]mangaDownload](t, e, "remove", "manga.download.remove", map[string]any{"key": "chapter-1"}); len(left) != 0 {
		t.Fatalf("restaram = %+v", left)
	}
	if _, err := os.Stat(offline.File); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("o arquivo continuou no aparelho: %v", err)
	}
}

func TestInterruptedMangaDownloadGoesOnAtTheNextStart(t *testing.T) {
	e := startedEngine(t)
	mangaDexFixture(t, e)
	if err := e.store.Put(mangaDownloadsBucket, "chapter-1", mangaDownload{Key: "chapter-1", Manga: domain.Manga{ID: "m", Title: "Mangá"}, Chapter: domain.Chapter{ID: "chapter-1", Number: "1"}, Status: downloadStatusDownloading}); err != nil {
		t.Fatal(err)
	}
	e.resumeMangaQueue()
	for deadline := time.Now().Add(10 * time.Second); ; time.Sleep(20 * time.Millisecond) {
		if _, pages, ok := e.offlineChapter("chapter-1"); ok && len(pages) == 2 {
			return
		}
		if time.Now().After(deadline) {
			t.Fatal("o capítulo interrompido não continuou")
		}
	}
}

func TestMangaPageCacheStaysBounded(t *testing.T) {
	e := startedEngine(t)
	mangaDexFixture(t, e)
	cache := newMangaPageCache()
	for i := range maxCachedChapters + 10 {
		if _, err := cache.sources(context.Background(), e.mangas, "chapter-"+string(rune('A'+i)), false); err != nil {
			t.Fatal(err)
		}
	}
	if len(cache.entries) != maxCachedChapters {
		t.Fatalf("capítulos em memória = %d; esperava %d", len(cache.entries), maxCachedChapters)
	}
}

func TestCachedMangaFallsBackToTheLastAnswer(t *testing.T) {
	e := startedEngine(t)
	fetch := func(value string, err error) func(context.Context) (string, time.Duration, error) {
		return func(context.Context) (string, time.Duration, error) { return value, 0, err }
	}
	if got, err := cachedManga(e, context.Background(), "k", time.Second, time.Hour, fetch("first", nil)); err != nil || got != "first" {
		t.Fatalf("%q %v", got, err)
	}
	if got, err := cachedManga(e, context.Background(), "k", time.Second, time.Hour, fetch("", errors.New("sem rede"))); err != nil || got != "first" {
		t.Fatalf("sem rede = %q, %v", got, err)
	}
}

func TestBackupTravelsBetweenDevices(t *testing.T) {
	from, to := startedEngine(t), startedEngine(t)
	if err := from.store.Put("watchlist", "animefire:frieren", domain.Anime{ID: "frieren", Provider: "animefire", Title: "Frieren"}); err != nil {
		t.Fatal(err)
	}
	summary := callHost[domain.BackupSummary](t, from, "export", "backup.export", map[string]any{})
	if summary.Library != 1 || summary.Path != "" {
		t.Fatalf("resumo = %+v", summary)
	}
	event := nextEvent(t, from, time.Second)
	var file backupFile
	if err := json.Unmarshal(event.Data, &file); err != nil || event.Name != "backup.save" || !strings.HasSuffix(file.Name, ".json") {
		t.Fatalf("evento = %+v %v", event, err)
	}
	data, err := os.ReadFile(file.Path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(to.backupDir(), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(to.backupDir(), "import.json"), data, 0600); err != nil {
		t.Fatal(err)
	}
	assertEngineError(t, to.CallHost(hostPayload(t, "outside", "backup.restore", map[string]any{"name": "../state.db"})), "invalid_arguments")
	assertEngineError(t, to.Call(hostPayload(t, "web", "backup.restore", map[string]any{"name": "import.json"})), "method_not_allowed")
	restored := callHost[domain.RestoreSummary](t, to, "restore", "backup.restore", map[string]any{"name": "import.json"})
	if restored.Library.Added != 1 {
		t.Fatalf("restauração = %+v", restored)
	}
	if last := callHost[domain.LastRestore](t, to, "last", "backup.last", map[string]any{}); !last.Undoable {
		t.Fatal("a restauração deveria poder ser desfeita")
	}
	if undone := callHost[domain.UndoSummary](t, to, "undo", "backup.undo", map[string]any{}); undone.Restored != 1 {
		t.Fatalf("desfazer = %+v", undone)
	}
}

func TestCheckUpdateNeedsAnAPK(t *testing.T) {
	e := startedEngine(t)
	body := ""
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { io.WriteString(w, body) }))
	t.Cleanup(server.Close)
	e.releaseURL = server.URL
	for _, c := range []struct {
		name, body string
		available  bool
	}{
		{"nova", `{"tag_name":"v3.5.0","assets":[{"name":"AnimeCaos-3.5.0-android.apk","browser_download_url":"https://github.com/x.apk"}]}`, true},
		{"sem apk", `{"tag_name":"v3.5.0","assets":[{"name":"AnimeCaos-3.5.0-windows-setup.exe","browser_download_url":"https://github.com/x.exe"}]}`, false},
		{"mesma", `{"tag_name":"v3.4.0","assets":[{"name":"AnimeCaos-3.4.0-android.apk","browser_download_url":"https://github.com/x.apk"}]}`, false},
	} {
		body = c.body
		if got := callHost[mobileUpdate](t, e, "update", "system.checkUpdate", map[string]any{}); got.Available != c.available || got.Current != "3.4.0" {
			t.Errorf("%s = %+v", c.name, got)
		}
	}
}

func TestClearCacheIsReachableFromTheInterface(t *testing.T) {
	e := startedEngine(t)
	if err := e.store.CachePut("k", "v", time.Hour, time.Hour); err != nil {
		t.Fatal(err)
	}
	var response bridge.Response
	if err := json.Unmarshal([]byte(e.Call(hostPayload(t, "clear", "system.clearCache", map[string]any{}))), &response); err != nil || response.Error != nil {
		t.Fatalf("resposta = %+v %v", response.Error, err)
	}
	var value string
	if found, _ := e.store.CacheGet("k", &value); found {
		t.Fatal("o cache continuou")
	}
}

func TestDownloadClaimFollowsTheParallelSetting(t *testing.T) {
	e := startedEngine(t)
	settings := e.mobileSettings()
	settings.Concurrent = 1
	callHost[domain.Settings](t, e, "settings", "settings.save", settings)
	for _, id := range []string{"1", "2", "3"} {
		item := downloadItem{Key: "animefire:" + id, Anime: domain.Anime{ID: "a", Provider: "animefire", Title: "A"}, Episode: domain.Episode{ID: id, Provider: "animefire"}, Status: downloadStatusQueued}
		if err := e.store.Put("downloads", item.Key, item); err != nil {
			t.Fatal(err)
		}
	}
	claims := 0
	for range 3 {
		claim := callHost[downloadClaimResult](t, e, "claim", "download.claim", map[string]any{})
		if claim.Parallel != 1 {
			t.Fatalf("simultâneos = %d", claim.Parallel)
		}
		if !claim.Waiting {
			t.Fatal("a fila ainda tem episódio e o host não foi avisado")
		}
		if claim.Item != nil {
			claims++
		}
	}
	if claims != 2 {
		t.Fatalf("reservas = %d; esperava uma ativa e uma preparada", claims)
	}
}

// AnimesFHD answers 403 to an agent other than the one that passed the check.
func TestSourceCarriesTheAgentOfTheCheck(t *testing.T) {
	if got := playerSourceOf(domain.Stream{URL: "https://video.test/a.mp4"}).Headers["User-Agent"]; got != netx.UserAgent {
		t.Fatalf("User-Agent = %q", got)
	}
	own := map[string]string{"User-Agent": "browser"}
	if got := playerSourceOf(domain.Stream{Headers: own}).Headers["User-Agent"]; got != "browser" {
		t.Fatalf("the agent of the source became %q", got)
	}
}
