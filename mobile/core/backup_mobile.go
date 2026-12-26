package mobile

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"time"

	"github.com/henriqqw/animecaos/internal/backup"
	"github.com/henriqqw/animecaos/internal/domain"
	"github.com/henriqqw/animecaos/mobile/bridge"
)

// The file has the desktop format (docs/specs/backup.md), so a backup made on
// the computer restores here and the other way around. Android only gives
// access to a document the user picks, so Go works on a private copy: the host
// takes it to the chosen document, or brings the chosen document in.
func (e *Engine) newBackups() *backup.Manager {
	return &backup.Manager{
		Store:        e.store,
		AppVersion:   e.appVersion,
		Settings:     e.store.Defaults,
		SaveSettings: func(v domain.Settings) error { return e.store.Put("settings", "app", v) },
	}
}

func (e *Engine) backupDir() string { return filepath.Join(e.dataDir, "backup") }

type backupFile struct {
	Path    string               `json:"path"`
	Name    string               `json:"name"`
	Summary domain.BackupSummary `json:"summary"`
}

// backupExport writes the backup and asks the host to offer where to keep it.
func (e *Engine) backupExport(_ context.Context, _ json.RawMessage) (any, *bridge.BridgeError) {
	if err := os.MkdirAll(e.backupDir(), 0700); err != nil {
		return nil, bridgeFailure("backup_failed", "não foi possível preparar o backup")
	}
	name := "AnimeCaos-backup-" + time.Now().Format(time.DateOnly) + ".json"
	summary, err := e.backups.Export(filepath.Join(e.backupDir(), "export.json"))
	if err != nil {
		return nil, bridgeFailure("backup_failed", readableError(err))
	}
	if !e.emitEvent("backup.save", backupFile{Path: summary.Path, Name: name, Summary: summary}) {
		return nil, retryable("backup_failed", "não foi possível abrir a escolha do arquivo agora")
	}
	summary.Path = ""
	return summary, nil
}

// backupPick asks the host to let the user choose the backup to restore. The
// host answers with backup.restore.
func (e *Engine) backupPick(_ context.Context, _ json.RawMessage) (any, *bridge.BridgeError) {
	if !e.emitEvent("backup.pick", map[string]bool{"open": true}) {
		return nil, retryable("backup_failed", "não foi possível abrir a escolha do arquivo agora")
	}
	return map[string]bool{"opened": true}, nil
}

// backupRestore is host-only: it reads a file of the private backup folder.
func (e *Engine) backupRestore(_ context.Context, raw json.RawMessage) (any, *bridge.BridgeError) {
	var args struct {
		Name string `json:"name"`
	}
	if json.Unmarshal(raw, &args) != nil || args.Name == "" || filepath.Base(args.Name) != args.Name {
		return nil, bridgeFailure("invalid_arguments", "arquivo de backup inválido")
	}
	path := filepath.Join(e.backupDir(), args.Name)
	defer os.Remove(path)
	e.settingsMu.Lock()
	summary, err := e.backups.Restore(path)
	e.settingsMu.Unlock()
	if err != nil {
		e.emitEvent("backup.failed", map[string]string{"message": readableError(err)})
		return nil, bridgeFailure("backup_failed", readableError(err))
	}
	summary.Settings = e.mobileSettings()
	e.emitEvent("backup.restored", summary)
	return summary, nil
}

func (e *Engine) backupLast(_ context.Context, _ json.RawMessage) (any, *bridge.BridgeError) {
	return e.backups.LastRestore(), nil
}

func (e *Engine) backupUndo(_ context.Context, _ json.RawMessage) (any, *bridge.BridgeError) {
	e.settingsMu.Lock()
	summary, err := e.backups.Undo()
	e.settingsMu.Unlock()
	if err != nil {
		return nil, bridgeFailure("backup_failed", readableError(err))
	}
	summary.Settings = e.mobileSettings()
	return summary, nil
}
