package app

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
	"time"

	"github.com/henriqqw/animecaos/internal/domain"
	"github.com/henriqqw/animecaos/internal/store"
	"github.com/henriqqw/animecaos/internal/update"
)

// A backup file carries Minha Lista, the anime and manga history, the activity
// log and the preferences, so they can move to another install. docs/specs/backup.md
// describes the format and the rules of restore and undo.
const (
	backupFormat   = "animecaos-backup"
	backupVersion  = 1
	maxBackupBytes = 64 << 20
	undoFormat     = "animecaos-restore-undo"
	undoVersion    = 1
	undoFileName   = "restore-undo.json"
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
	activityBucket: func(key string, value json.RawMessage) (json.RawMessage, error) {
		return cleanRecord(key, value, checkActivity)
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

// preferences are the settings a backup carries. The player, the downloads
// folder and the window size and position belong to the computer and stay.
type preferences struct {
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

func preferencesOf(v domain.Settings) preferences {
	return preferences{UIScale: v.UIScale, Theme: v.Theme, Concurrent: v.Concurrent, AutoClose: v.AutoClose, AutoCloseMS: v.AutoCloseMS, Autoplay: v.Autoplay, SkipMode: v.SkipMode, Audio: v.Audio, Discord: v.Discord}
}

func (p preferences) applyTo(v domain.Settings) domain.Settings {
	v.UIScale, v.Theme, v.Concurrent, v.AutoClose = p.UIScale, p.Theme, p.Concurrent, p.AutoClose
	v.AutoCloseMS, v.Autoplay, v.Audio, v.Discord = p.AutoCloseMS, p.Autoplay, p.Audio, p.Discord
	v.SkipMode = p.SkipMode
	return v
}

// undo sets each preference that still has the value after gave it back to
// its value in before. A preference changed since stays as it is.
func (p preferences) undo(before, after preferences) preferences {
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
func restorable(p preferences) bool {
	return validatePreferences(p) == nil && (p.Audio == "legendado" || p.Audio == "dublado")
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

type backupFile struct {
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
	Before preferences `json:"before"`
	After  preferences `json:"after"`
}

// ExportBackup writes a backup of this install to path, adding .json when the
// name has no extension, and says what went into it. It is a function and not
// a Service method so that Wails does not expose it: the interface cannot
// write a file of its choosing, only the desktop shell, with the path the
// user picked in the save dialog.
func ExportBackup(s *Service, path string) (domain.BackupSummary, error) {
	if !filepath.IsAbs(path) {
		return domain.BackupSummary{}, errors.New("escolha onde salvar o backup")
	}
	if filepath.Ext(path) == "" {
		path += ".json"
	}
	s.backupMu.Lock()
	defer s.backupMu.Unlock()
	records, err := s.db.Records(slices.Sorted(maps.Keys(backupBuckets))...)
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
		case activityBucket:
			summary.Activity++
		}
	}
	prefs, err := json.Marshal(preferencesOf(s.Settings()))
	if err != nil {
		return domain.BackupSummary{}, err
	}
	data, err := json.MarshalIndent(backupFile{Format: backupFormat, Version: backupVersion, AppVersion: update.Version, CreatedAt: time.Now().UTC().Format(time.RFC3339), Preferences: prefs, Records: kept}, "", "  ")
	if err != nil {
		return domain.BackupSummary{}, err
	}
	if len(data) >= maxBackupBytes {
		return domain.BackupSummary{}, errors.New("o backup passaria de 64 MiB, o limite que a restauração aceita")
	}
	if err := replaceFile(path, append(data, '\n')); err != nil {
		return domain.BackupSummary{}, fmt.Errorf("não foi possível salvar o backup: %w", err)
	}
	return summary, nil
}

// RestoreBackup merges the backup at path into this install. An entry missing
// here, or newer in the backup, is written with the backup's time; an entry
// here that is as new or newer stays. Nothing is deleted. The backup's
// preferences replace the ones here. The changes go to the undo journal
// before they are committed. Like ExportBackup, only the desktop shell calls
// it, with the file the user picked in the open dialog.
func RestoreBackup(s *Service, path string) (domain.RestoreSummary, error) {
	file, err := readBackup(path)
	if err != nil {
		return domain.RestoreSummary{}, err
	}
	s.backupMu.Lock()
	defer s.backupMu.Unlock()
	now := time.Now()
	records, ignored := restorableRecords(file.Records, now.Unix())
	summary := domain.RestoreSummary{CreatedAt: file.CreatedAt, Ignored: ignored, Preferences: "unchanged"}
	current := s.Settings()
	next := current
	if len(file.Preferences) > 0 {
		p := preferencesOf(current)
		if json.Unmarshal(file.Preferences, &p) == nil && restorable(p) {
			next = p.applyTo(current)
		} else {
			summary.Preferences = "ignored"
		}
	}
	journal := undoJournal{Format: undoFormat, Version: undoVersion, RestoredAt: now.UTC().Format(time.RFC3339), BackupCreatedAt: file.CreatedAt}
	if next != current {
		journal.Preferences = &preferenceChange{Before: preferencesOf(current), After: preferencesOf(next)}
	}
	journalPath := filepath.Join(s.db.Dir, undoFileName)
	wroteJournal := false
	counts, err := s.db.Merge(records, newerRecord, func(changes []store.Change) error {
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
		// Only the preferences change, and storeSettings skips the checks of
		// the player and the downloads folder, which stay as they were.
		if err := s.storeSettings(next); err != nil {
			return domain.RestoreSummary{}, err
		}
		summary.Preferences = "applied"
	}
	summary.Library = domain.RestoreCount(counts["watchlist"])
	summary.History = domain.RestoreCount(counts["history"])
	summary.Manga = domain.RestoreCount(counts["manga_history"])
	summary.Activity = domain.RestoreCount(counts[activityBucket])
	summary.Settings = s.Settings()
	return summary, nil
}

// LastRestore says whether the last restore can still be undone.
func (s *Service) LastRestore() domain.LastRestore {
	journal, err := readUndoJournal(s.db.Dir)
	if err != nil {
		return domain.LastRestore{}
	}
	return domain.LastRestore{Undoable: true, RestoredAt: journal.RestoredAt}
}

// UndoRestore puts back what the last restore changed, except what changed
// again after it, and then forgets that restore.
func (s *Service) UndoRestore() (domain.UndoSummary, error) {
	s.backupMu.Lock()
	defer s.backupMu.Unlock()
	journal, err := readUndoJournal(s.db.Dir)
	if errors.Is(err, os.ErrNotExist) {
		return domain.UndoSummary{}, errors.New("não há restauração para desfazer")
	}
	if err != nil {
		return domain.UndoSummary{}, err
	}
	restored, kept, err := s.db.Undo(journal.Changes)
	if err != nil {
		return domain.UndoSummary{}, err
	}
	summary := domain.UndoSummary{Restored: restored, Kept: kept}
	if change := journal.Preferences; change != nil {
		current := s.Settings()
		if next := preferencesOf(current).undo(change.Before, change.After).applyTo(current); next != current {
			if err := s.storeSettings(next); err != nil {
				return domain.UndoSummary{}, err
			}
			summary.Preferences = true
		}
	}
	// Undo is safe to repeat, so a journal that fails to go away does no harm.
	if err := os.Remove(filepath.Join(s.db.Dir, undoFileName)); err != nil && !errors.Is(err, os.ErrNotExist) {
		return domain.UndoSummary{}, err
	}
	summary.Settings = s.Settings()
	return summary, nil
}

// readBackup reads and checks the header of a backup file. The records are
// checked one by one by restorableRecords.
func readBackup(path string) (backupFile, error) {
	f, err := os.Open(path)
	if err != nil {
		return backupFile{}, fmt.Errorf("não foi possível abrir o backup: %w", err)
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, maxBackupBytes+1))
	if err != nil {
		return backupFile{}, fmt.Errorf("não foi possível ler o backup: %w", err)
	}
	if len(data) > maxBackupBytes {
		return backupFile{}, errors.New("o arquivo passa de 64 MiB e não é um backup do AnimeCaos")
	}
	// An editor that saves with a byte order mark must not break the file.
	data = bytes.TrimPrefix(data, []byte("\xef\xbb\xbf"))
	var header struct {
		Format  string `json:"format"`
		Version int    `json:"version"`
	}
	if json.Unmarshal(data, &header) != nil || header.Format != backupFormat {
		return backupFile{}, errors.New("este arquivo não é um backup do AnimeCaos")
	}
	if header.Version > backupVersion {
		return backupFile{}, errors.New("este backup foi feito por uma versão mais nova do AnimeCaos; atualize o app para restaurá-lo")
	}
	var file backupFile
	if header.Version < 1 || json.Unmarshal(data, &file) != nil {
		return backupFile{}, errors.New("o backup está corrompido")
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
	data, err := os.ReadFile(filepath.Join(dir, undoFileName))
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
