package app

import (
	"github.com/henriqqw/animecaos/internal/domain"
)

// ExportBackup writes a backup of this install to path. It is a function and
// not a Service method so that Wails does not expose it: the interface cannot
// write a file of its choosing, only the desktop shell, with the path the user
// picked in the save dialog.
func ExportBackup(s *Service, path string) (domain.BackupSummary, error) {
	return s.backups.Export(path)
}

// RestoreBackup merges the backup at path into this install. Like
// ExportBackup, only the desktop shell calls it, with the file the user picked
// in the open dialog.
func RestoreBackup(s *Service, path string) (domain.RestoreSummary, error) {
	return s.backups.Restore(path)
}

// LastRestore says whether the last restore can still be undone.
func (s *Service) LastRestore() domain.LastRestore { return s.backups.LastRestore() }

// UndoRestore puts back what the last restore changed, except what changed
// again after it.
func (s *Service) UndoRestore() (domain.UndoSummary, error) { return s.backups.Undo() }
