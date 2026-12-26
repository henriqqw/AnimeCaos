package app

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"github.com/henriqqw/animecaos/internal/update"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"time"
)

const startupAutoUpdateOperationID = "startup-auto-update"

// reopenUpdateInterval spaces out the checks made when the app is opened again
// while it still runs in the tray, so reopening it several times in a row does
// not spend the anonymous GitHub API quota (60 requests per hour per IP).
const reopenUpdateInterval = time.Hour

// updateRetryDelay spaces out automatic attempts at a version that failed to
// install. Each attempt downloads the package again and closes the app, and a
// failure with a lasting cause, such as an antivirus, a folder in use or a full
// disk, would otherwise repeat at every start.
const updateRetryDelay = 6 * time.Hour

// updateInProgress is how long an attempt without a result may still belong to
// a helper at work: the person may open the app again while the helper
// extracts the package.
const updateInProgress = 10 * time.Minute

func startupUpdateTarget(goos, executable, appImage, flatpakID string) (string, bool) {
	switch goos {
	case "windows":
		target := filepath.Dir(executable)
		if _, err := os.Stat(filepath.Join(target, "release-manifest.json")); err != nil {
			return "", false
		}
		return target, true
	case "linux":
		if appImage == "" || flatpakID != "" {
			return "", false
		}
		return appImage, true
	default:
		return "", false
	}
}

func (s *Service) supportsStartupAutoUpdate() bool {
	executable, err := os.Executable()
	if err != nil {
		return false
	}
	_, supported := startupUpdateTarget(runtime.GOOS, executable, os.Getenv("APPIMAGE"), os.Getenv("FLATPAK_ID"))
	return supported
}

// StartStartupAutoUpdate checks for a published release in the background.
// Packaged Windows and AppImage builds download and verify an update while the
// startup splash is visible. Development builds and externally managed Linux
// packages continue starting without checking or replacing files.
func (s *Service) StartStartupAutoUpdate() {
	s.startupUpdateOnce.Do(func() {
		if s.supportsStartupAutoUpdate() && s.beginAutoUpdate(time.Now(), 0) {
			go s.runAutoUpdate(true)
		}
	})
}

// StartReopenAutoUpdate repeats the check when the app is opened again while
// it still runs in the tray. Closing the window only hides it, and a second
// launch only shows the existing window, so the startup check would not run
// again until the process exits. With installWhenIdle, used right before the
// interface reloads into the splash, an update is downloaded and installed as
// at startup. Without it, as when the tray menu shows the window as it was, the
// interface only announces the version. It reports whether a check started.
func (s *Service) StartReopenAutoUpdate(installWhenIdle bool) bool {
	if !s.supportsStartupAutoUpdate() || !s.beginAutoUpdate(time.Now(), reopenUpdateInterval) {
		return false
	}
	go s.runAutoUpdate(installWhenIdle)
	return true
}

// beginAutoUpdate reserves the single update run and publishes "checking"
// before the caller reloads the interface. It refuses while a run is in
// progress and while the last check that found no update is newer than
// minInterval. Failed checks and announced versions are not recorded, so the
// next reopening checks again.
func (s *Service) beginAutoUpdate(now time.Time, minInterval time.Duration) bool {
	s.startupUpdateMu.Lock()
	if s.autoUpdateRunning || (!s.lastUpdateCheck.IsZero() && now.Sub(s.lastUpdateCheck) < minInterval) {
		s.startupUpdateMu.Unlock()
		return false
	}
	s.autoUpdateRunning = true
	s.startupUpdateMu.Unlock()
	s.setStartupUpdateStatus(StartupUpdateStatus{State: "checking", Done: false})
	return true
}

func (s *Service) endAutoUpdate() {
	s.startupUpdateMu.Lock()
	s.autoUpdateRunning = false
	s.startupUpdateMu.Unlock()
}

// updateWouldInterrupt reports activity that installing would cut: installing
// restarts the app, which closes the player, and the queue marks unfinished
// downloads as interrupted when it opens again.
func (s *Service) updateWouldInterrupt() bool {
	if s.player != nil && s.player.State().Playing {
		return true
	}
	return s.queue != nil && s.queue.Active()
}

func (s *Service) runAutoUpdate(install bool) {
	defer s.endAutoUpdate()
	checkCtx, cancelCheck := context.WithTimeout(s.ctx, 8*time.Second)
	info, err := s.updater.Check(checkCtx)
	cancelCheck()
	if err != nil {
		s.setStartupUpdateStatus(StartupUpdateStatus{State: "failed", Done: true})
		return
	}
	if !info.Available || info.Managed {
		s.startupUpdateMu.Lock()
		s.lastUpdateCheck = time.Now()
		s.startupUpdateMu.Unlock()
		s.setStartupUpdateStatus(StartupUpdateStatus{State: "ready", Percent: 100, Done: true})
		return
	}
	message, paused := s.updateFailure(info.Version, time.Now())
	if !install || paused || s.updateWouldInterrupt() {
		s.setStartupUpdateStatus(StartupUpdateStatus{State: "pending", Version: info.Version, Error: message, Done: true})
		return
	}

	s.setStartupUpdateStatus(StartupUpdateStatus{State: "downloading", Version: info.Version, Done: false})
	path, err := s.DownloadUpdate(startupAutoUpdateOperationID, info)
	if err != nil {
		s.setStartupUpdateStatus(StartupUpdateStatus{State: "failed", Version: info.Version, Done: true})
		return
	}
	s.setStartupUpdateStatus(StartupUpdateStatus{State: "installing", Percent: 100, Version: info.Version, Done: false})
	if err := s.InstallUpdate(path); err != nil {
		s.setStartupUpdateStatus(StartupUpdateStatus{State: "failed", Percent: 100, Version: info.Version, Done: true})
	}
}

// lastUpdateAttempt reads the record of the last installation in updatesDir.
// Once the version it installed, or a newer one, runs, it removes the record
// and reports nothing; an unreadable record is removed too.
func lastUpdateAttempt(updatesDir, current string) (update.Attempt, bool) {
	path := filepath.Join(updatesDir, update.AttemptFile)
	a, err := update.ReadAttempt(path)
	if err != nil {
		if !errors.Is(err, fs.ErrNotExist) {
			_ = os.Remove(path)
		}
		return update.Attempt{}, false
	}
	if !update.Newer(a.Version, current) {
		_ = os.Remove(path)
		return update.Attempt{}, false
	}
	return a, true
}

// updateFailure reports whether a recent attempt that did not install version
// pauses its automatic installation, and the error to show while it does. An
// attempt without an error may belong to a helper still at work, so it has
// none to show until updateInProgress passes.
func (s *Service) updateFailure(version string, now time.Time) (message string, paused bool) {
	s.startupUpdateMu.RLock()
	a, ok := s.lastAttempt, s.hasLastAttempt
	s.startupUpdateMu.RUnlock()
	if !ok || update.Newer(a.Version, version) || update.Newer(version, a.Version) {
		return "", false
	}
	age := now.Sub(a.Started)
	if age >= updateRetryDelay {
		return "", false
	}
	message = a.Error
	if message == "" && age >= updateInProgress {
		message = "a instalação não terminou"
	}
	return message, true
}

// ClearUpdateFailure forgets the last installation that failed, so that the
// next start installs that version again. Desktop.RestartApp calls it: the
// banner's restart button is the person asking for the installation.
func (s *Service) ClearUpdateFailure() error {
	s.startupUpdateMu.Lock()
	s.lastAttempt, s.hasLastAttempt = update.Attempt{}, false
	s.startupUpdateMu.Unlock()
	err := os.Remove(filepath.Join(s.db.Dir, "updates", update.AttemptFile))
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	return err
}

// recordUpdateAttempt saves, in updatesDir, the installation of the package at
// packagePath that is about to start. The version comes from the package name
// that the release gives it (updatePackageName); it reports false when the name
// has none.
func recordUpdateAttempt(updatesDir, packagePath string, now time.Time) bool {
	match := updatePackageName.FindStringSubmatch(filepath.Base(packagePath))
	if match == nil {
		return false
	}
	attempt := update.Attempt{Version: match[1], From: update.Version, Started: now}
	return update.WriteAttempt(filepath.Join(updatesDir, update.AttemptFile), attempt) == nil
}

func (s *Service) StartupUpdateStatus() StartupUpdateStatus {
	s.startupUpdateMu.RLock()
	defer s.startupUpdateMu.RUnlock()
	return s.startupUpdate
}

func (s *Service) setStartupUpdateStatus(status StartupUpdateStatus) {
	s.startupUpdateMu.Lock()
	s.startupUpdate = status
	s.startupUpdateMu.Unlock()
	s.emit("startup-update", status)
}

func digestFile(path string) (string, error) {
	f, e := os.Open(path)
	if e != nil {
		return "", e
	}
	defer f.Close()
	h := sha256.New()
	if _, e = io.Copy(h, f); e != nil {
		return "", e
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}
func (s *Service) InstallUpdate(path string) error {
	var expected string
	if s.db.Get("verified_updates", path, &expected) != nil {
		return fmt.Errorf("baixe e verifique o pacote antes de instalar")
	}
	actual, e := digestFile(path)
	if e != nil || actual != expected {
		return fmt.Errorf("pacote modificado após verificação")
	}
	exe, e := os.Executable()
	if e != nil {
		return e
	}
	target := os.Getenv("APPIMAGE")
	if runtime.GOOS == "windows" {
		target = filepath.Dir(exe)
		if _, e = os.Stat(filepath.Join(target, "release-manifest.json")); e != nil {
			return fmt.Errorf("esta é uma compilação de desenvolvimento; instale um pacote de distribuição primeiro")
		}
	} else if target == "" {
		return fmt.Errorf("atualização automática disponível em AppImage; use o gerenciador para Flatpak")
	}
	dir := filepath.Join(s.db.Dir, "updates")
	if e = os.MkdirAll(dir, 0700); e != nil {
		return e
	}
	suffix := ""
	if runtime.GOOS == "windows" {
		suffix = ".exe"
	}
	helper, e := os.CreateTemp(dir, "animecaos-updater-*"+suffix)
	if e != nil {
		return e
	}
	source, e := os.Open(exe)
	if e != nil {
		helper.Close()
		return e
	}
	_, e = io.Copy(helper, source)
	source.Close()
	ce := helper.Close()
	if e != nil {
		return e
	}
	if ce != nil {
		return ce
	}
	if e = os.Chmod(helper.Name(), 0700); e != nil {
		return e
	}
	// Before the helper starts: it adds its error to this record, and the next
	// start reads it to pause a version that does not install.
	recorded := recordUpdateAttempt(dir, path, time.Now())
	if e = update.Apply(helper.Name(), path, target, os.Getpid()); e != nil {
		if recorded {
			_ = os.Remove(filepath.Join(dir, update.AttemptFile))
		}
		return e
	}
	s.emit("quit", nil)
	return nil
}
