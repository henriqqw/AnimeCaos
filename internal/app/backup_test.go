package app

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/henriqqw/animecaos/internal/domain"
	"github.com/henriqqw/animecaos/internal/store"
)

// newBackupService opens a service whose downloads folder is a temporary one,
// so saving settings never creates folders in the user's profile.
func newBackupService(t *testing.T) *Service {
	t.Helper()
	s, err := New(context.Background(), t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	v := s.Settings()
	v.DownloadsDir = t.TempDir()
	if err := s.SaveSettings(v); err != nil {
		t.Fatal(err)
	}
	return s
}

// seed writes records with chosen updated times, as a restore would.
func seed(t *testing.T, s *Service, records ...store.Record) {
	t.Helper()
	if _, err := s.db.Merge(records, nil, nil); err != nil {
		t.Fatal(err)
	}
}

func record(t *testing.T, bucket, key string, updated int64, value any) store.Record {
	t.Helper()
	raw, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	return store.Record{Bucket: bucket, Key: key, Updated: updated, Value: raw}
}

func anime(id, title string) domain.Anime {
	return domain.Anime{ID: id, Provider: "animefire", Title: title}
}

func historyRecord(t *testing.T, a domain.Anime, episode float64, updated int64) store.Record {
	t.Helper()
	return record(t, "history", a.Key(), updated, domain.History{Anime: a, Episode: domain.Episode{ID: a.ID + "-ep", Provider: a.Provider, Number: episode}, Updated: updated})
}

func writeBackupFile(t *testing.T, file any) string {
	t.Helper()
	data, err := json.Marshal(file)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "backup.json")
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

func historyTitles(t *testing.T, s *Service) []string {
	t.Helper()
	items, err := s.History()
	if err != nil {
		t.Fatal(err)
	}
	titles := []string{}
	for _, item := range items {
		titles = append(titles, item.Anime.Title)
	}
	return titles
}

func TestBackupMovesListsAndPreferencesToAnotherInstall(t *testing.T) {
	src := newBackupService(t)
	prefs := src.Settings()
	prefs.Theme, prefs.UIScale, prefs.Concurrent, prefs.AutoClose, prefs.AutoCloseMS, prefs.Autoplay, prefs.Audio = "dark", 1.25, 3, false, 5000, false, "dublado"
	prefs.PlayerMode, prefs.PlayerPath = "custom", `C:\Players\mpv.exe`
	if err := src.SaveSettings(prefs); err != nil {
		t.Fatal(err)
	}
	frieren, dungeon, local := anime("frieren", "Frieren"), anime("dungeon", "Dungeon Meshi"), domain.Anime{ID: `D:\Videos\ep1.mkv`, Provider: "local", Title: "ep1.mkv"}
	if err := src.Favorite(frieren, true); err != nil {
		t.Fatal(err)
	}
	seed(t, src,
		historyRecord(t, frieren, 3, 2000),
		historyRecord(t, dungeon, 7, 3000),
		historyRecord(t, local, 1, 4000),
		record(t, "auth", "anilist", 100, map[string]string{"token": "secret"}),
	)
	if err := src.SaveMangaProgress(domain.MangaProgress{Manga: domain.Manga{ID: "one-piece", Title: "One Piece"}, Chapter: domain.Chapter{ID: "c1", Title: "Cap. 1"}, Page: 4}); err != nil {
		t.Fatal(err)
	}

	path := filepath.Join(t.TempDir(), "meu-backup")
	exported, err := ExportBackup(src, path)
	if err != nil {
		t.Fatal(err)
	}
	if want := (domain.BackupSummary{Path: path + ".json", Library: 1, History: 2, Manga: 1}); exported != want {
		t.Fatalf("export = %+v; want %+v", exported, want)
	}
	data, err := os.ReadFile(exported.Path)
	if err != nil {
		t.Fatal(err)
	}
	for _, private := range []string{"secret", `ep1.mkv`, "Players", "downloadsDir", "playerMode"} {
		if strings.Contains(string(data), private) {
			t.Fatalf("backup file carries %q", private)
		}
	}
	var header backupFile
	if err := json.Unmarshal(data, &header); err != nil || header.Format != backupFormat || header.Version != backupVersion || header.AppVersion == "" {
		t.Fatalf("header = %+v, %v", header, err)
	}
	if _, err := time.Parse(time.RFC3339, header.CreatedAt); err != nil {
		t.Fatalf("createdAt %q: %v", header.CreatedAt, err)
	}

	dst := newBackupService(t)
	before := dst.Settings()
	restored, err := RestoreBackup(dst, exported.Path)
	if err != nil {
		t.Fatal(err)
	}
	if restored.Library != (domain.RestoreCount{Added: 1}) || restored.History != (domain.RestoreCount{Added: 2}) || restored.Manga != (domain.RestoreCount{Added: 1}) || restored.Ignored != 0 || restored.Preferences != "applied" || restored.CreatedAt != header.CreatedAt {
		t.Fatalf("restore = %+v", restored)
	}
	want := preferencesOf(prefs).applyTo(before)
	if restored.Settings != want || dst.Settings() != want {
		t.Fatalf("settings after restore = %+v; want the backup's preferences on this computer's player, folder and window: %+v", dst.Settings(), want)
	}
	var stored domain.Settings
	if err := dst.db.Get("settings", "app", &stored); err != nil || stored != want {
		t.Fatalf("stored settings = %+v, %v; want %+v", stored, err, want)
	}
	if library, _ := dst.Library(); len(library) != 1 || library[0].Key() != frieren.Key() {
		t.Fatalf("library = %+v", library)
	}
	if got := historyTitles(t, dst); !reflect.DeepEqual(got, []string{"Dungeon Meshi", "Frieren"}) {
		t.Fatalf("history = %v; want the order of the backup", got)
	}
	if manga, _ := dst.MangaHistory(); len(manga) != 1 || manga[0].Page != 4 {
		t.Fatalf("manga history = %+v", manga)
	}
	var credentials map[string]string
	if err := dst.db.Get("auth", "anilist", &credentials); err == nil {
		t.Fatal("restore wrote credentials")
	}

	again, err := RestoreBackup(dst, exported.Path)
	if err != nil {
		t.Fatal(err)
	}
	if again.History != (domain.RestoreCount{Kept: 2}) || again.Preferences != "unchanged" {
		t.Fatalf("second restore = %+v; want everything kept", again)
	}
}

func TestRestoreKeepsWhatIsNewerHere(t *testing.T) {
	src, dst := newBackupService(t), newBackupService(t)
	newer, older := anime("newer", "Mais novo aqui"), anime("older", "Mais velho aqui")
	seed(t, src, historyRecord(t, newer, 2, 3000), historyRecord(t, older, 9, 3000))
	seed(t, dst, historyRecord(t, newer, 5, 5000), historyRecord(t, older, 1, 1000))
	exported, err := ExportBackup(src, filepath.Join(t.TempDir(), "b.json"))
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBackup(dst, exported.Path)
	if err != nil {
		t.Fatal(err)
	}
	if restored.History != (domain.RestoreCount{Updated: 1, Kept: 1}) {
		t.Fatalf("history count = %+v", restored.History)
	}
	episodes := map[string]float64{}
	items, _ := dst.History()
	for _, item := range items {
		episodes[item.Anime.ID] = item.Episode.Number
	}
	if episodes["newer"] != 5 || episodes["older"] != 9 {
		t.Fatalf("episodes = %v; want 5 kept here and 9 from the backup", episodes)
	}
}

// History entries compare the time of the progress they hold. Saving a
// recovered cover rewrites the record here without new progress, so it must
// not keep the backup's later episode out.
func TestRestoreComparesHistoryByProgress(t *testing.T) {
	src, dst := newBackupService(t), newBackupService(t)
	covered, legacy := anime("covered", "Capa recuperada"), anime("legacy", "Da versão Python")
	seed(t, src,
		record(t, "history", covered.Key(), 3000, domain.History{Anime: covered, Episode: domain.Episode{Number: 7}, Updated: 3000}),
		record(t, "history", legacy.Key(), 3000, domain.History{Anime: legacy, Episode: domain.Episode{Number: 2}}),
	)
	seed(t, dst,
		record(t, "history", covered.Key(), 5000, domain.History{Anime: covered, Episode: domain.Episode{Number: 3}, Updated: 1000}),
		record(t, "history", legacy.Key(), 5000, domain.History{Anime: legacy, Episode: domain.Episode{Number: 1}}),
	)
	exported, err := ExportBackup(src, filepath.Join(t.TempDir(), "b.json"))
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBackup(dst, exported.Path)
	if err != nil {
		t.Fatal(err)
	}
	if restored.History != (domain.RestoreCount{Updated: 1, Kept: 1}) {
		t.Fatalf("history count = %+v", restored.History)
	}
	episodes := map[string]float64{}
	items, _ := dst.History()
	for _, item := range items {
		episodes[item.Anime.ID] = item.Episode.Number
	}
	if want := map[string]float64{"covered": 7, "legacy": 1}; !reflect.DeepEqual(episodes, want) {
		t.Fatalf("episodes = %v; want %v: the later progress, and the later record for entries without progress time", episodes, want)
	}
}

func TestRestoreRefusesFilesThatAreNotBackups(t *testing.T) {
	dir := t.TempDir()
	write := func(name, content string) string {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	large := filepath.Join(dir, "large.json")
	f, err := os.Create(large)
	if err != nil {
		t.Fatal(err)
	}
	if err := f.Truncate(maxBackupBytes + 1); err != nil {
		t.Fatal(err)
	}
	f.Close()
	cases := map[string]struct{ path, want string }{
		"missing":      {filepath.Join(dir, "missing.json"), "não foi possível abrir o backup"},
		"not json":     {write("video.json", "\x1aE\xdf\xa3 not json"), "não é um backup do AnimeCaos"},
		"other json":   {write("other.json", `{"format":"outro-app","version":1}`), "não é um backup do AnimeCaos"},
		"newer format": {write("newer.json", `{"format":"animecaos-backup","version":2,"records":"changed"}`), "versão mais nova"},
		"no version":   {write("zero.json", `{"format":"animecaos-backup","records":[]}`), "corrompido"},
		"bad records":  {write("bad.json", `{"format":"animecaos-backup","version":1,"records":{}}`), "corrompido"},
		"too large":    {large, "64 MiB"},
	}
	s := newBackupService(t)
	settings := s.Settings()
	for name, c := range cases {
		if _, err := RestoreBackup(s, c.path); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: error = %v; want it to mention %q", name, err, c.want)
		}
	}
	if s.Settings() != settings || s.LastRestore().Undoable {
		t.Fatal("a refused file changed the install")
	}
}

// A backup is a file anyone can edit. Restore only writes the lists a backup
// carries, decoded as the app writes them and under the key the app gives
// them; the rest is counted and left out.
func TestRestoreLeavesOutWhatABackupMustNotCarry(t *testing.T) {
	s := newBackupService(t)
	settings := s.Settings()
	frieren := anime("frieren", "Frieren")
	future := time.Now().Add(240 * time.Hour).Unix()
	path := writeBackupFile(t, map[string]any{
		"format": backupFormat, "version": 1, "createdAt": "ontem",
		"preferences": map[string]any{"theme": "amoled", "uiScale": 1.5},
		"records": []store.Record{
			record(t, "auth", "anilist", 10, map[string]string{"token": "forged"}),
			record(t, "app_state", "whats_new_seen", 10, "9.9.9"),
			record(t, "playlists", "x", 10, map[string]string{}),
			record(t, "watchlist", "animefire:outro", 10, frieren),
			record(t, "history", "animefire:frieren", 10, "not a history entry"),
			historyRecord(t, domain.Anime{ID: `C:\x.mkv`, Provider: "local", Title: "x"}, 1, 10),
			record(t, "manga_history", "", 10, domain.MangaProgress{}),
			record(t, "watchlist", frieren.Key(), future, frieren),
		},
	})
	restored, err := RestoreBackup(s, path)
	if err != nil {
		t.Fatal(err)
	}
	if restored.Ignored != 7 || restored.Library != (domain.RestoreCount{Added: 1}) || restored.Preferences != "ignored" || restored.CreatedAt != "" {
		t.Fatalf("restore = %+v", restored)
	}
	if s.Settings() != settings {
		t.Fatal("invalid preferences replaced the ones here")
	}
	var token map[string]string
	if s.db.Get("auth", "anilist", &token) == nil {
		t.Fatal("restore wrote credentials")
	}
	records, err := s.db.Records("watchlist", "history", "manga_history", "playlists")
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 1 || records[0].Key != frieren.Key() || records[0].Updated > time.Now().Unix() {
		t.Fatalf("records = %+v; want only Frieren, dated no later than now", records)
	}
}

func TestUndoRestoreReturnsToTheStateBefore(t *testing.T) {
	src, dst := newBackupService(t), newBackupService(t)
	prefs := src.Settings()
	prefs.Theme, prefs.Audio = "dark", "dublado"
	if err := src.SaveSettings(prefs); err != nil {
		t.Fatal(err)
	}
	replaced, added, rewatched := anime("replaced", "Substituído"), anime("added", "Novo"), anime("rewatched", "Revisto")
	seed(t, src, historyRecord(t, replaced, 8, 3000), historyRecord(t, added, 2, 3000), historyRecord(t, rewatched, 4, 3000))
	local := dst.Settings()
	local.Theme, local.Audio = "light", "legendado"
	if err := dst.SaveSettings(local); err != nil {
		t.Fatal(err)
	}
	seed(t, dst, historyRecord(t, replaced, 1, 1000))
	exported, err := ExportBackup(src, filepath.Join(t.TempDir(), "b.json"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := RestoreBackup(dst, exported.Path); err != nil {
		t.Fatal(err)
	}
	last := dst.LastRestore()
	if _, err := time.Parse(time.RFC3339, last.RestoredAt); !last.Undoable || err != nil {
		t.Fatalf("LastRestore = %+v", last)
	}

	// After the restore the user changes the theme and watches one anime.
	changed := dst.Settings()
	changed.Theme = "system"
	if err := dst.SaveSettings(changed); err != nil {
		t.Fatal(err)
	}
	if err := dst.db.Put("history", rewatched.Key(), domain.History{Anime: rewatched, Episode: domain.Episode{Number: 5}}); err != nil {
		t.Fatal(err)
	}

	undone, err := dst.UndoRestore()
	if err != nil {
		t.Fatal(err)
	}
	if undone.Restored != 2 || undone.Kept != 1 || !undone.Preferences {
		t.Fatalf("undo = %+v", undone)
	}
	if got := dst.Settings(); got.Theme != "system" || got.Audio != "legendado" || undone.Settings != got {
		t.Fatalf("settings after undo = %+v; want the theme changed after the restore and the audio from before", got)
	}
	episodes := map[string]float64{}
	items, _ := dst.History()
	for _, item := range items {
		episodes[item.Anime.ID] = item.Episode.Number
	}
	if want := map[string]float64{"replaced": 1, "rewatched": 5}; !reflect.DeepEqual(episodes, want) {
		t.Fatalf("history after undo = %v; want %v", episodes, want)
	}
	if dst.LastRestore().Undoable {
		t.Fatal("the undone restore can still be undone")
	}
	if _, err := dst.UndoRestore(); err == nil || !strings.Contains(err.Error(), "não há restauração") {
		t.Fatalf("second undo error = %v", err)
	}
}

// A restore that finds everything up to date keeps the undo of the one before.
func TestRestoreThatChangesNothingKeepsTheLastUndo(t *testing.T) {
	src, dst := newBackupService(t), newBackupService(t)
	seed(t, src, historyRecord(t, anime("a", "A"), 1, 3000))
	exported, err := ExportBackup(src, filepath.Join(t.TempDir(), "b.json"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := RestoreBackup(dst, exported.Path); err != nil {
		t.Fatal(err)
	}
	first := dst.LastRestore()
	if _, err := RestoreBackup(dst, exported.Path); err != nil {
		t.Fatal(err)
	}
	if dst.LastRestore() != first {
		t.Fatalf("LastRestore = %+v; want the first restore %+v", dst.LastRestore(), first)
	}
	if undone, err := dst.UndoRestore(); err != nil || undone.Restored != 1 {
		t.Fatalf("undo = %+v, %v", undone, err)
	}
	if got := historyTitles(t, dst); len(got) != 0 {
		t.Fatalf("history after undo = %v; want empty", got)
	}
}

func TestRestoreWritesNothingWhenTheUndoJournalCannotBeSaved(t *testing.T) {
	src, dst := newBackupService(t), newBackupService(t)
	prefs := src.Settings()
	prefs.Theme = "dark"
	if err := src.SaveSettings(prefs); err != nil {
		t.Fatal(err)
	}
	seed(t, src, historyRecord(t, anime("a", "A"), 1, 3000))
	exported, err := ExportBackup(src, filepath.Join(t.TempDir(), "b.json"))
	if err != nil {
		t.Fatal(err)
	}
	// A folder where the journal goes makes saving it fail.
	if err := os.Mkdir(filepath.Join(dst.db.Dir, undoFileName), 0700); err != nil {
		t.Fatal(err)
	}
	settings := dst.Settings()
	if _, err := RestoreBackup(dst, exported.Path); err == nil || !strings.Contains(err.Error(), "desfazer") {
		t.Fatalf("restore error = %v", err)
	}
	if got := historyTitles(t, dst); len(got) != 0 || dst.Settings() != settings {
		t.Fatalf("a failed restore wrote history %v or settings %+v", got, dst.Settings())
	}
}

func TestExportBackupPathAndOverwrite(t *testing.T) {
	s := newBackupService(t)
	if _, err := ExportBackup(s, "relativo.json"); err == nil {
		t.Fatal("a relative path was accepted")
	}
	path := filepath.Join(t.TempDir(), "copia.bak")
	if err := os.WriteFile(path, []byte("old"), 0600); err != nil {
		t.Fatal(err)
	}
	seed(t, s, record(t, "watchlist", "animefire:wrong-key", 10, anime("right-key", "X")))
	exported, err := ExportBackup(s, path)
	if err != nil {
		t.Fatal(err)
	}
	if exported.Path != path || exported.Skipped != 1 {
		t.Fatalf("export = %+v; want the chosen name kept and the unreadable entry skipped", exported)
	}
	if data, _ := os.ReadFile(path); !strings.HasPrefix(string(data), "{") {
		t.Fatalf("file was not replaced: %q", data)
	}
	if leftovers, _ := filepath.Glob(filepath.Join(filepath.Dir(path), ".animecaos-*")); len(leftovers) != 0 {
		t.Fatalf("temporary files left behind: %v", leftovers)
	}
}

// Every setting either travels in a backup or belongs to the computer. A new
// setting must be put in one of the two.
func TestPreferencesCoverEverySetting(t *testing.T) {
	machine := map[string]bool{"playerMode": true, "playerPath": true, "downloadsDir": true, "width": true, "height": true, "x": true, "y": true}
	v := domain.Settings{UIScale: 1.25, Theme: "dark", PlayerMode: "custom", PlayerPath: "p", DownloadsDir: "d", Concurrent: 4, AutoClose: true, AutoCloseMS: 900, Autoplay: true, SkipMode: "auto", Audio: "dublado", Discord: true, Width: 1, Height: 2, X: 3, Y: 4}
	var all, prefs map[string]any
	settingsJSON, _ := json.Marshal(v)
	prefsJSON, _ := json.Marshal(preferencesOf(v))
	if json.Unmarshal(settingsJSON, &all) != nil || json.Unmarshal(prefsJSON, &prefs) != nil {
		t.Fatal("decode")
	}
	for key, value := range all {
		got, travels := prefs[key]
		switch {
		case machine[key] && travels:
			t.Errorf("%s belongs to the computer but travels in backups", key)
		case !machine[key] && !travels:
			t.Errorf("setting %s is neither a preference nor a field of the computer", key)
		case travels && got != value:
			t.Errorf("preference %s = %v; want %v", key, got, value)
		}
	}
	if len(prefs)+len(machine) != len(all) {
		t.Errorf("preferences %v and machine fields do not add up to the settings %v", prefs, all)
	}
	if back := preferencesOf(v).applyTo(domain.Settings{}); preferencesOf(back) != preferencesOf(v) || back.DownloadsDir != "" {
		t.Errorf("applyTo = %+v", back)
	}
}

func TestPreferencesUndoKeepsWhatChangedSince(t *testing.T) {
	before := preferences{UIScale: 1, Theme: "light", Concurrent: 2, Audio: "legendado"}
	after := preferences{UIScale: 1.25, Theme: "dark", Concurrent: 2, Audio: "dublado", Autoplay: true}
	current := after
	current.Theme = "system"
	got := current.undo(before, after)
	want := preferences{UIScale: 1, Theme: "system", Concurrent: 2, Audio: "legendado"}
	if got != want {
		t.Fatalf("undo = %+v; want %+v", got, want)
	}
}

func TestBackupCarriesTheActivityLog(t *testing.T) {
	src := newBackupService(t)
	evening := time.Date(2026, 12, 10, 21, 0, 0, 0, time.Local)
	watched := domain.ActivityEntry{Kind: "anime", Work: "animefire:frieren", Title: "Frieren", Season: 1, Episode: 3, Seconds: 1420}
	read := domain.ActivityEntry{Kind: "manga", Work: "a1c7c817", Title: "One Piece", Chapter: "ch-1100", Number: "1100", Pages: 17}
	for _, e := range []domain.ActivityEntry{watched, read} {
		if _, err := src.recordActivity(e, evening); err != nil {
			t.Fatal(err)
		}
	}
	path := filepath.Join(t.TempDir(), "backup.json")
	exported, err := ExportBackup(src, path)
	if err != nil || exported.Activity != 2 {
		t.Fatalf("export = %+v, %v", exported, err)
	}
	dst := newBackupService(t)
	restored, err := RestoreBackup(dst, path)
	if err != nil || restored.Activity != (domain.RestoreCount{Added: 2}) {
		t.Fatalf("restore = %+v, %v", restored, err)
	}
	if got, want := activityLog(t, dst), activityLog(t, src); !reflect.DeepEqual(got, want) {
		t.Fatalf("log after restore = %+v, want %+v", got, want)
	}

	// Entries this version would never write stay out; a cover that is not a
	// web address is dropped from an entry that is otherwise fine.
	entry := func(key string, e domain.ActivityEntry) store.Record {
		return record(t, activityBucket, key, evening.Unix(), e)
	}
	local := domain.ActivityEntry{Kind: "anime", Work: `local:D:\Videos\ep1.mkv`, Day: "2026-12-10", Episode: 1}
	noDay := watched
	noDay.Day = "ontem"
	music := watched
	music.Kind, music.Day = "music", "2026-12-10"
	moved := watched
	moved.Day, moved.Episode = "2026-12-10", 4
	covered := watched
	covered.Day, covered.Episode, covered.Cover = "2026-12-10", 5, "data:image/png;base64,AAAA"
	file := writeBackupFile(t, map[string]any{"format": "animecaos-backup", "version": 1, "records": []store.Record{
		entry(local.Key(), local), entry(noDay.Key(), noDay), entry(music.Key(), music), entry("anime|animefire:frieren|1|3|2026-12-10", moved), entry(covered.Key(), covered),
	}})
	summary, err := RestoreBackup(dst, file)
	if err != nil || summary.Ignored != 4 || summary.Activity != (domain.RestoreCount{Added: 1}) {
		t.Fatalf("restore of a crafted log = %+v, %v", summary, err)
	}
	log := activityLog(t, dst)
	if e, ok := log[covered.Key()]; !ok || e.Cover != "" || len(log) != 3 {
		t.Fatalf("log = %+v", log)
	}
}
