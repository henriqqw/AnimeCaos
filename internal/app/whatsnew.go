package app

import (
	"database/sql"
	"errors"
	"strings"

	"github.com/henriqqw/animecaos/internal/store"
	"github.com/henriqqw/animecaos/internal/update"
)

// WhatsNew asks the frontend to show the "O que há de novo" dialog of Version.
// Since is the last version whose dialog the person closed; it is empty when
// the install came from a version without the dialog (3.1.1 or older).
type WhatsNew struct {
	Version string `json:"version"`
	Since   string `json:"since"`
}

const whatsNewBucket, whatsNewKey = "app_state", "whats_new_seen"

// baseVersion drops the pre-release suffix: "3.2.0-rc1" is "3.2.0".
func baseVersion(v string) string {
	return strings.SplitN(strings.TrimPrefix(v, "v"), "-", 2)[0]
}

// loadWhatsNew decides once, right after the store opens, whether this run
// shows the dialog. It writes only on the first launch of a fresh install and
// after a rehearsal of the same version (3.2.0-rc1, then 3.2.0): the release
// workflow hashes state.db across a second launch of the same version
// (deploy/go/verify-windows-install.ps1, verify-appimage.sh).
func loadWhatsNew(db *store.Store, current string) *WhatsNew {
	var seen string
	switch err := db.Get(whatsNewBucket, whatsNewKey, &seen); {
	case errors.Is(err, sql.ErrNoRows):
		used, err := db.HasUserData()
		if err != nil {
			return nil
		}
		if used {
			return &WhatsNew{Version: current}
		}
		db.Put(whatsNewBucket, whatsNewKey, current)
		return nil
	case err != nil:
		return nil
	case baseVersion(seen) == baseVersion(current):
		if seen != current {
			db.Put(whatsNewBucket, whatsNewKey, current)
		}
		return nil
	case update.Newer(current, seen):
		return &WhatsNew{Version: current, Since: seen}
	default:
		// A downgrade has nothing new to show.
		return nil
	}
}

// MarkWhatsNewSeen records that the person closed the dialog of this version.
// The state clears even if the write fails: Initial runs again when the page
// reloads (a second instance reloads it), and the dialog must not come back.
func (s *Service) MarkWhatsNewSeen() error {
	s.mu.Lock()
	s.whatsNew = nil
	s.mu.Unlock()
	return s.db.Put(whatsNewBucket, whatsNewKey, update.Version)
}
