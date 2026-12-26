package update

import (
	"encoding/json"
	"os"
	"time"
)

// AttemptFile names the record of the last installation. It lives in the
// folder of downloaded packages, where the helper copy also runs from. The app
// writes it right before it starts the helper (Service.InstallUpdate), the
// helper adds its error when the update fails, and the next start reads it to
// tell an update that failed from one that worked.
const AttemptFile = "update-status.json"

// Attempt is one installation started by the app.
type Attempt struct {
	Version string    `json:"version"` // version being installed
	From    string    `json:"from"`    // version that started the installation
	Started time.Time `json:"started"`
	Error   string    `json:"error,omitempty"`
}

// WriteAttempt saves a to path, replacing the record that was there.
func WriteAttempt(path string, a Attempt) error {
	data, err := json.Marshal(a)
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0600); err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		os.Remove(tmp)
		return err
	}
	return nil
}

// ReadAttempt loads the record at path.
func ReadAttempt(path string) (Attempt, error) {
	var a Attempt
	data, err := os.ReadFile(path)
	if err != nil {
		return a, err
	}
	err = json.Unmarshal(data, &a)
	return a, err
}

// recordFailure adds err to the record at path. Without a record, as when the
// release smoke test starts the helper by hand, it does nothing.
func recordFailure(path string, err error) {
	a, readErr := ReadAttempt(path)
	if readErr != nil {
		return
	}
	a.Error = err.Error()
	_ = WriteAttempt(path, a)
}
