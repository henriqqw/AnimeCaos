// Package backup exports, restores and undoes the restore of the lists and
// preferences of an install. The desktop app and the Android app share it, so
// a backup made in one opens in the other. docs/specs/backup.md
package backup

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"sync"
	"time"

	"github.com/henriqqw/animecaos/internal/domain"
	"github.com/henriqqw/animecaos/internal/store"
	"github.com/henriqqw/animecaos/internal/tracking"
)

// A backup file carries Minha Lista, the anime and manga history, the activity
// log and the preferences, so they can move to another install. docs/specs/backup.md
// describes the format and the rules of restore and undo.
const (
	Format       = "animecaos-backup"
	Version      = 1
	MaxBytes     = 64 << 20
	undoFormat   = "animecaos-restore-undo"
	undoVersion  = 1
	UndoFileName = "restore-undo.json"
)

// errThisComputer marks a record that only makes sense where it was written:
// a history entry of a local file that is not tied to an anime.
var errThisComputer = errors.New("registro deste computador")

// backupBuckets are the lists a backup carries, each with the check its
// records pass on the way out and on the way back in. Accounts, downloads,
// the local library, caches and the app's own markers stay out: they hold
// credentials or paths of this computer, or rebuild themselves.
var backupBuckets = map[string]func(key string, value json.RawMessage) (json.RawMessage, error){
	"watchlist": func(key string, value json.RawMessage) (json.RawMessage, error) {
		return cleanRecord(key, value, func(a *domain.Anime) (string, error) {
			a.Availability = nil // as Favorite stores it
			return a.Key(), nil
		})
	},
	"history": func(key string, value json.RawMessage) (json.RawMessage, error) {
		return cleanRecord(key, value, func(h *domain.History) (string, error) {
			if h.Anime.Provider == "local" {
				return "", errThisComputer
			}
			return h.Anime.Key(), nil
		})
	},
	"manga_history": func(key string, value json.RawMessage) (json.RawMessage, error) {
		return cleanRecord(key, value, func(p *domain.MangaProgress) (string, error) { return p.Manga.ID, nil })
	},
	tracking.ActivityBucket: func(key string, value json.RawMessage) (json.RawMessage, error) {
		return cleanRecord(key, value, tracking.CheckActivity)
	},
}

// cleanRecord decodes value as the app writes it, lets check fix it and name
// its key, and encodes it again. A record that does not decode, or that sits
// under a key other than the one the app gives it, is refused: the app could
// neither show it nor remove it.
func cleanRecord[T any](key string, value json.RawMessage, check func(*T) (string, error)) (json.RawMessage, error) {
	var v T
	if err := json.Unmarshal(value, &v); err != nil {
		return nil, err
	}
	want, err := check(&v)
	if err != nil {
		return nil, err
	}
	if key == "" || key != want {
		return nil, fmt.Errorf("a chave %q não corresponde ao registro", key)
	}
	return json.Marshal(v)
}

// Preferences are the settings a backup carries. The player, the downloads
// folder and the window size and position belong to the computer and stay.
type Preferences struct {
	UIScale     float64 `json:"uiScale"`
	Theme       string  `json:"theme"`
	Concurrent  int     `json:"concurrent"`
	AutoClose   bool    `json:"autoClose"`
	AutoCloseMS int     `json:"autoCloseMs"`
	Autoplay    bool    `json:"autoplay"`
	SkipMode    string  `json:"skipMode"`
	Audio       string  `json:"audio"`
	Discord     bool    `json:"discord"`
}

// PreferencesOf picks the preferences out of the settings.
func PreferencesOf(v domain.Settings) Preferences {
	return Preferences{UIScale: v.UIScale, Theme: v.Theme, Concurrent: v.Concurrent, AutoClose: v.AutoClose, AutoCloseMS: v.AutoCloseMS, Autoplay: v.Autoplay, SkipMode: v.SkipMode, Audio: v.Audio, Discord: v.Discord}
}

// ApplyTo puts the preferences in v and leaves its other settings.
func (p Preferences) ApplyTo(v domain.Settings) domain.Settings {
	v.UIScale, v.Theme, v.Concurrent, v.AutoClose = p.UIScale, p.Theme, p.Concurrent, p.AutoClose
	v.AutoCloseMS, v.Autoplay, v.Audio, v.Discord = p.AutoCloseMS, p.Autoplay, p.Audio, p.Discord
	v.SkipMode = p.SkipMode
	return v
}

// Validate checks the preferences by the rules the settings screen follows.
func (p Preferences) Validate() error {
	if p.Theme != "system" && p.Theme != "light" && p.Theme != "dark" {
		return errors.New("tema inválido")
	}
	if p.UIScale < 1 || p.UIScale > 1.5 {
		return errors.New("escala deve ficar entre 1 e 1,5")
	}
	if p.Concurrent < 1 || p.Concurrent > 5 {
		return errors.New("downloads simultâneos: 1 a 5")
	}
	if p.AutoCloseMS < 0 || p.AutoCloseMS > 60000 {
		return errors.New("tempo de fechamento inválido")
	}
	if p.SkipMode != "ask" && p.SkipMode != "auto" && p.SkipMode != "off" {
		return errors.New("opção de abertura e encerramento inválida")
	}
	return nil
}

// undo sets each preference that still has the value after gave it back to
// its value in before. A preference changed since stays as it is.
func (p Preferences) undo(before, after Preferences) Preferences {
	current, was, restored := reflect.ValueOf(&p).Elem(), reflect.ValueOf(before), reflect.ValueOf(after)
	for i := range current.NumField() {
		if current.Field(i).Equal(restored.Field(i)) {
			current.Field(i).Set(was.Field(i))
		}
	}
	return p
}

// restorable reports whether a backup's preferences can replace the ones here:
// they follow SaveSettings' rules and name an audio the interface offers.
func restorable(p Preferences) bool {
	return p.Validate() == nil && (p.Audio == "legendado" || p.Audio == "dublado")
}

// newerRecord decides whether a restore replaces the entry here with the
// backup's copy. Anime and manga history entries compare the time of the
// progress they hold: the time the record was written also moves when the app
// saves a recovered cover, which is no new progress. Entries without that
// time, as the Python version left them, and Minha Lista compare the time the
// record was written. A tie keeps the entry here.
func newerRecord(here, incoming store.Record) bool {
	if incoming.Bucket == "history" || incoming.Bucket == "manga_history" {
		mine, theirs := progressTime(here.Value), progressTime(incoming.Value)
		if mine > 0 || theirs > 0 {
			return theirs > mine
		}
	}
	return incoming.Updated > here.Updated
}

func progressTime(value json.RawMessage) int64 {
	var v struct {
		Updated int64 `json:"updated"`
	}
	_ = json.Unmarshal(value, &v)
	return v.Updated
}

type File struct {
	Format      string          `json:"format"`
	Version     int             `json:"version"`
	AppVersion  string          `json:"appVersion"`
	CreatedAt   string          `json:"createdAt"`
	Preferences json.RawMessage `json:"preferences,omitempty"`
	Records     []store.Record  `json:"records"`
}

// undoJournal holds what the last restore changed. It stays in the data
// folder until UndoRestore uses it or a later restore replaces it.
type undoJournal struct {
	Format          string            `json:"format"`
	Version         int               `json:"version"`
	RestoredAt      string            `json:"restoredAt"`
	BackupCreatedAt string            `json:"backupCreatedAt"`
	Preferences     *preferenceChange `json:"preferences,omitempty"`
	Changes         []store.Change    `json:"changes"`
}

type preferenceChange struct {
	Before Preferences `json:"before"`
	After  Preferences `json:"after"`
}

// Manager makes and restores the backups of one install. Settings gives the
// settings in force and SaveSettings stores new ones, which differ from them
// only in the preferences.
type Manager struct {
	Store        *store.Store
	AppVersion   string
	Settings     func() domain.Settings
	SaveSettings func(domain.Settings) error

	mu sync.Mutex // one export, restore or undo at a time
}

// Export writes a backup of this install to path, adding .json when the name
// has no extension, and says what went into it.
func (m *Manager) Export(path string) (domain.BackupSummary, error) {
	if !filepath.IsAbs(path) {
		return domain.BackupSummary{}, errors.New("escolha onde salvar o backup")
	}
	if filepath.Ext(path) == "" {
		path += ".json"
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	records, err := m.Store.Records(slices.Sorted(maps.Keys(backupBuckets))...)
	if err != nil {
		return domain.BackupSummary{}, err
	}
	summary := domain.BackupSummary{Path: path}
	kept := records[:0]
	for _, r := range records {
		value, err := backupBuckets[r.Bucket](r.Key, r.Value)
		if errors.Is(err, errThisComputer) {
			continue
		}
		if err != nil {
			summary.Skipped++
			continue
		}
		r.Value = value
		kept = append(kept, r)
		switch r.Bucket {
		case "watchlist":
			summary.Library++
		case "history":
			summary.History++
		case "manga_history":
			summary.Manga++
		case tracking.ActivityBucket:
			summary.Activity++
		}
	}
	prefs, err := json.Marshal(PreferencesOf(m.Settings()))
	if err != nil {
		return domain.BackupSummary{}, err
	}
	data, err := json.MarshalIndent(File{Format: Format, Version: Version, AppVersion: m.AppVersion, CreatedAt: time.Now().UTC().Format(time.RFC3339), Preferences: prefs, Records: kept}, "", "  ")
	if err != nil {
		return domain.BackupSummary{}, err
	}
	if len(data) >= MaxBytes {
		return domain.BackupSummary{}, errors.New("o backup passaria de 64 MiB, o limite que a restauração aceita")
	}
	if err := replaceFile(path, append(data, '\n')); err != nil {
		return domain.BackupSummary{}, fmt.Errorf("não foi possível salvar o backup: %w", err)
	}
	return summary, nil
}

// Restore merges the backup at path into this install. An entry missing here,
// or newer in the backup, is written with the backup's time; an entry here
// that is as new or newer stays. Nothing is deleted. The backup's preferences
// replace the ones here. The changes go to the undo journal before they are
// committed.
func (m *Manager) Restore(path string) (domain.RestoreSummary, error) {
	file, err := readBackup(path)
	if err != nil {
		return domain.RestoreSummary{}, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	now := time.Now()
	records, ignored := restorableRecords(file.Records, now.Unix())
	summary := domain.RestoreSummary{CreatedAt: file.CreatedAt, Ignored: ignored, Preferences: "unchanged"}
	current := m.Settings()
	next := current
	if len(file.Preferences) > 0 {
		p := PreferencesOf(current)
		if json.Unmarshal(file.Preferences, &p) == nil && restorable(p) {
			next = p.ApplyTo(current)
		} else {
			summary.Preferences = "ignored"
		}
	}
	journal := undoJournal{Format: undoFormat, Version: undoVersion, RestoredAt: now.UTC().Format(time.RFC3339), BackupCreatedAt: file.CreatedAt}
	if next != current {
		journal.Preferences = &preferenceChange{Before: PreferencesOf(current), After: PreferencesOf(next)}
	}
	journalPath := filepath.Join(m.Store.Dir, UndoFileName)
	wroteJournal := false
	counts, err := m.Store.Merge(records, newerRecord, func(changes []store.Change) error {
		// A restore that changes nothing keeps the journal of the one before.
		if len(changes) == 0 && journal.Preferences == nil {
			return nil
		}
		journal.Changes = changes
		data, err := json.Marshal(journal)
		if err != nil {
			return err
		}
		if err := replaceFile(journalPath, data); err != nil {
			return fmt.Errorf("não foi possível guardar o registro para desfazer: %w", err)
		}
		wroteJournal = true
		return nil
	})
	if err != nil {
		if wroteJournal {
			os.Remove(journalPath)
		}
		return domain.RestoreSummary{}, err
	}
	if journal.Preferences != nil {
		// Only the preferences change, and SaveSettings skips the checks of
		// the player and the downloads folder, which stay as they were.
		if err := m.SaveSettings(next); err != nil {
			return domain.RestoreSummary{}, err
		}
		summary.Preferences = "applied"
	}
	summary.Library = domain.RestoreCount(counts["watchlist"])
	summary.History = domain.RestoreCount(counts["history"])
	summary.Manga = domain.RestoreCount(counts["manga_history"])
	summary.Activity = domain.RestoreCount(counts[tracking.ActivityBucket])
	summary.Settings = m.Settings()
	return summary, nil
}

// LastRestore says whether the last restore can still be undone.
func (m *Manager) LastRestore() domain.LastRestore {
	journal, err := readUndoJournal(m.Store.Dir)
	if err != nil {
		return domain.LastRestore{}
	}
	return domain.LastRestore{Undoable: true, RestoredAt: journal.RestoredAt}
}

// Undo puts back what the last restore changed, except what changed
// again after it, and then forgets that restore.
func (m *Manager) Undo() (domain.UndoSummary, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	journal, err := readUndoJournal(m.Store.Dir)
	if errors.Is(err, os.ErrNotExist) {
		return domain.UndoSummary{}, errors.New("não há restauração para desfazer")
	}
	if err != nil {
		return domain.UndoSummary{}, err
	}
	restored, kept, err := m.Store.Undo(journal.Changes)
	if err != nil {
		return domain.UndoSummary{}, err
	}
	summary := domain.UndoSummary{Restored: restored, Kept: kept}
	if change := journal.Preferences; change != nil {
		current := m.Settings()
		if next := PreferencesOf(current).undo(change.Before, change.After).ApplyTo(current); next != current {
			if err := m.SaveSettings(next); err != nil {
				return domain.UndoSummary{}, err
			}
			summary.Preferences = true
		}
	}
	// Undo is safe to repeat, so a journal that fails to go away does no harm.
	if err := os.Remove(filepath.Join(m.Store.Dir, UndoFileName)); err != nil && !errors.Is(err, os.ErrNotExist) {
		return domain.UndoSummary{}, err
	}
	summary.Settings = m.Settings()
	return summary, nil
}

// readBackup reads and checks the header of a backup file. The records are
// checked one by one by restorableRecords.
func readBackup(path string) (File, error) {
	f, err := os.Open(path)
	if err != nil {
		return File{}, fmt.Errorf("não foi possível abrir o backup: %w", err)
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, MaxBytes+1))
	if err != nil {
		return File{}, fmt.Errorf("não foi possível ler o backup: %w", err)
	}
	if len(data) > MaxBytes {
		return File{}, errors.New("o arquivo passa de 64 MiB e não é um backup do AnimeCaos")
	}
	// An editor that saves with a byte order mark must not break the file.
	data = bytes.TrimPrefix(data, []byte("\xef\xbb\xbf"))
	var header struct {
		Format  string `json:"format"`
		Version int    `json:"version"`
	}
	if json.Unmarshal(data, &header) != nil || header.Format != Format {
		return File{}, errors.New("este arquivo não é um backup do AnimeCaos")
	}
	if header.Version > Version {
		return File{}, errors.New("este backup foi feito por uma versão mais nova do AnimeCaos; atualize o app para restaurá-lo")
	}
	var file File
	if header.Version < 1 || json.Unmarshal(data, &file) != nil {
		return File{}, errors.New("o backup está corrompido")
	}
	if _, err := time.Parse(time.RFC3339, file.CreatedAt); err != nil {
		file.CreatedAt = ""
	}
	return file, nil
}

// restorableRecords keeps the records a restore may write: from the lists a
// backup carries, decoding as the app writes them, under the key the app gives
// them. It returns how many it left out. A time later than now becomes now,
// so a clock ahead on the other computer cannot pin an entry to the top of the
// history.
func restorableRecords(in []store.Record, now int64) ([]store.Record, int) {
	out := make([]store.Record, 0, len(in))
	ignored := 0
	for _, r := range in {
		clean, ok := backupBuckets[r.Bucket]
		if !ok {
			ignored++
			continue
		}
		value, err := clean(r.Key, r.Value)
		if err != nil {
			ignored++
			continue
		}
		r.Value, r.Updated = value, min(max(r.Updated, 0), now)
		out = append(out, r)
	}
	return out, ignored
}

func readUndoJournal(dir string) (undoJournal, error) {
	data, err := os.ReadFile(filepath.Join(dir, UndoFileName))
	if err != nil {
		return undoJournal{}, err
	}
	var journal undoJournal
	if json.Unmarshal(data, &journal) != nil || journal.Format != undoFormat || journal.Version != undoVersion {
		return undoJournal{}, errors.New("o registro da última restauração está corrompido")
	}
	return journal, nil
}

// replaceFile writes data to path through a temporary file in the same
// folder, so path holds either its old content or all of data.
func replaceFile(path string, data []byte) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".animecaos-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	_, err = tmp.Write(data)
	if err == nil {
		err = tmp.Sync()
	}
	if closeErr := tmp.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}
