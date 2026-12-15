package app

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/henriqqw/animecaos/internal/player"
	"github.com/henriqqw/animecaos/internal/update"
)

// openPlayer reports an MPV session that is still open (paused or playing).
type openPlayer struct{}

func (openPlayer) Start(context.Context, string, string, string, float64, string) error { return nil }
func (openPlayer) Stop()                                                                {}
func (openPlayer) Close()                                                               {}
func (openPlayer) State() player.State                                                  { return player.State{Playing: true, Session: "s"} }
func (openPlayer) Command(string, float64) error                                        { return nil }

// newerReleaseServer publishes v99.0.0 with packages for Windows and Linux and
// records every path requested after the release check.
func newerReleaseServer(t *testing.T) (*httptest.Server, func() []string) {
	t.Helper()
	var mu sync.Mutex
	var downloads []string
	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/latest" {
			_ = json.NewEncoder(w).Encode(map[string]any{"tag_name": "v99.0.0", "assets": []map[string]string{
				{"name": "SHA256SUMS", "browser_download_url": server.URL + "/SHA256SUMS"},
				{"name": "AnimeCaos-99.0.0-windows-amd64.zip", "browser_download_url": server.URL + "/package"},
				{"name": "AnimeCaos-99.0.0-x86_64.AppImage", "browser_download_url": server.URL + "/package"},
			}})
			return
		}
		mu.Lock()
		downloads = append(downloads, r.URL.Path)
		mu.Unlock()
		http.NotFound(w, r)
	}))
	t.Cleanup(server.Close)
	return server, func() []string {
		mu.Lock()
		defer mu.Unlock()
		return slices.Clone(downloads)
	}
}

func newUpdateTestService(t *testing.T, server *httptest.Server, api string) *Service {
	t.Helper()
	return newUpdateTestServiceIn(t, t.TempDir(), server, api)
}

func newUpdateTestServiceIn(t *testing.T, dir string, server *httptest.Server, api string) *Service {
	t.Helper()
	s, err := New(context.Background(), dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	s.updater.API = api
	s.updater.Client.HTTP = server.Client()
	return s
}

func TestStartupUpdateTargetOnlyAllowsSupportedPackagedInstalls(t *testing.T) {
	root := t.TempDir()
	executable := filepath.Join(root, "AnimeCaos.exe")
	if _, ok := startupUpdateTarget("windows", executable, "", ""); ok {
		t.Fatal("Windows build without a release manifest is eligible for startup update")
	}
	if err := os.WriteFile(filepath.Join(root, "release-manifest.json"), []byte(`{"version":"3.0.0"}`), 0600); err != nil {
		t.Fatal(err)
	}
	if target, ok := startupUpdateTarget("windows", executable, "", ""); !ok || target != root {
		t.Fatalf("Windows packaged target = %q, supported=%v", target, ok)
	}

	appImage := filepath.Join(root, "AnimeCaos.AppImage")
	if target, ok := startupUpdateTarget("linux", executable, appImage, ""); !ok || target != appImage {
		t.Fatalf("AppImage target = %q, supported=%v", target, ok)
	}
	if _, ok := startupUpdateTarget("linux", executable, appImage, "org.example.AnimeCaos"); ok {
		t.Fatal("Flatpak must remain managed by the system package manager")
	}
	if _, ok := startupUpdateTarget("linux", executable, "", ""); ok {
		t.Fatal("Linux build without APPIMAGE must not replace an arbitrary executable")
	}
	if _, ok := startupUpdateTarget("darwin", executable, appImage, ""); ok {
		t.Fatal("unsupported platform is eligible for startup update")
	}
}

func TestStartupAutoUpdateFinishesWhenCurrentReleaseIsLatest(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"tag_name": "v3.0.0", "assets": []any{}})
	}))
	defer server.Close()

	s, err := New(context.Background(), t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	s.updater.API = server.URL
	s.updater.Client.HTTP = server.Client()

	s.runAutoUpdate(true)
	if status := s.StartupUpdateStatus(); !status.Done || status.State != "ready" || status.Percent != 100 {
		t.Fatalf("startup update status = %+v", status)
	}
}

func TestStartupAutoUpdateFailsOpenWhenReleaseCheckFails(t *testing.T) {
	server := httptest.NewServer(http.NotFoundHandler())
	defer server.Close()

	s, err := New(context.Background(), t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	s.updater.API = server.URL
	s.updater.Client.HTTP = server.Client()

	s.runAutoUpdate(true)
	if status := s.StartupUpdateStatus(); !status.Done || status.State != "failed" {
		t.Fatalf("failed update check kept startup blocked: %+v", status)
	}
	if !s.beginAutoUpdate(time.Now().Add(time.Minute), reopenUpdateInterval) {
		t.Fatal("a failed check made the next reopening wait for the interval")
	}
}

// Installing restarts the app, which would close an episode the user is watching.
func TestUpdateIsOnlyAnnouncedWhileThePlayerIsOpen(t *testing.T) {
	server, downloads := newerReleaseServer(t)
	s := newUpdateTestService(t, server, server.URL+"/latest")
	s.player = openPlayer{}

	s.runAutoUpdate(true)
	if status := s.StartupUpdateStatus(); status.State != "pending" || status.Version != "99.0.0" || !status.Done {
		t.Fatalf("status with the player open = %+v", status)
	}
	if got := downloads(); len(got) != 0 {
		t.Fatalf("downloaded %v while the player was open", got)
	}
	if !s.beginAutoUpdate(time.Now().Add(time.Minute), reopenUpdateInterval) {
		t.Fatal("an announced version made the next reopening wait for the interval")
	}
}

// The tray menu shows the window as it was, without the splash that follows an install.
func TestTrayReopeningOnlyAnnouncesTheUpdate(t *testing.T) {
	server, downloads := newerReleaseServer(t)
	s := newUpdateTestService(t, server, server.URL+"/latest")

	s.runAutoUpdate(false)
	if status := s.StartupUpdateStatus(); status.State != "pending" || status.Version != "99.0.0" || !status.Done {
		t.Fatalf("status after the tray reopening = %+v", status)
	}
	if got := downloads(); len(got) != 0 {
		t.Fatalf("downloaded %v after the tray reopening", got)
	}
}

func TestReopenAutoUpdateWaitsAnHourAfterACheckWithoutUpdate(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"tag_name": "v3.0.0", "assets": []any{}})
	}))
	defer server.Close()
	s := newUpdateTestService(t, server, server.URL)

	start := time.Now()
	if !s.beginAutoUpdate(start, reopenUpdateInterval) {
		t.Fatal("the first reopening did not check for updates")
	}
	if s.beginAutoUpdate(start, reopenUpdateInterval) {
		t.Fatal("a second check started while the first one was running")
	}
	s.runAutoUpdate(true)
	if s.beginAutoUpdate(start.Add(30*time.Minute), reopenUpdateInterval) {
		t.Fatal("reopening 30 minutes after a check without update checked again")
	}
	if !s.beginAutoUpdate(start.Add(61*time.Minute), reopenUpdateInterval) {
		t.Fatal("reopening after the interval did not check again")
	}
	if status := s.StartupUpdateStatus(); status.State != "checking" || status.Done {
		t.Fatalf("status published before the reload = %+v", status)
	}
}

func TestInitialOffersRestartOnlyOnWindows(t *testing.T) {
	s, err := New(context.Background(), t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if got, want := s.Initial().Restartable, runtime.GOOS == "windows"; got != want {
		t.Fatalf("Initial().Restartable = %v on %s", got, runtime.GOOS)
	}
}

// The interface turns off effects that WebKitGTK paints on the CPU.
func TestInitialReportsThePlatform(t *testing.T) {
	s, err := New(context.Background(), t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if got := s.Initial().Platform; got != runtime.GOOS {
		t.Fatalf("Initial().Platform = %q, want %q", got, runtime.GOOS)
	}
}

// writeAttempt leaves, in the data folder dir, the record of an installation
// that an earlier run started.
func writeAttempt(t *testing.T, dir string, a update.Attempt) string {
	t.Helper()
	updates := filepath.Join(dir, "updates")
	if err := os.MkdirAll(updates, 0700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(updates, update.AttemptFile)
	if err := update.WriteAttempt(path, a); err != nil {
		t.Fatal(err)
	}
	return path
}

// A version that failed to install is not downloaded and installed again at
// every start: the app announces it with the error for updateRetryDelay.
func TestFailedUpdateIsAnnouncedWithItsErrorInsteadOfInstalled(t *testing.T) {
	server, downloads := newerReleaseServer(t)
	dir := t.TempDir()
	writeAttempt(t, dir, update.Attempt{Version: "99.0.0", From: update.Version, Started: time.Now().Add(-time.Minute), Error: "pasta em uso"})
	s := newUpdateTestServiceIn(t, dir, server, server.URL+"/latest")

	s.runAutoUpdate(true)
	if status := s.StartupUpdateStatus(); status.State != "pending" || status.Version != "99.0.0" || status.Error != "pasta em uso" || !status.Done {
		t.Fatalf("status after a failed installation = %+v", status)
	}
	if got := downloads(); len(got) != 0 {
		t.Fatalf("downloaded %v again right after the failure", got)
	}
}

func TestFailedUpdateIsInstalledAgainAfterTheRetryDelay(t *testing.T) {
	server, downloads := newerReleaseServer(t)
	dir := t.TempDir()
	writeAttempt(t, dir, update.Attempt{Version: "99.0.0", Started: time.Now().Add(-updateRetryDelay - time.Minute), Error: "pasta em uso"})
	s := newUpdateTestServiceIn(t, dir, server, server.URL+"/latest")

	s.runAutoUpdate(true)
	if got := downloads(); len(got) == 0 {
		t.Fatal("the installation stayed paused after the retry delay")
	}
	if status := s.StartupUpdateStatus(); status.Error != "" {
		t.Fatalf("status kept the old error: %+v", status)
	}
}

// A failure of an older version does not hold back a newer release.
func TestFailureOfAnotherVersionDoesNotPauseTheUpdate(t *testing.T) {
	server, downloads := newerReleaseServer(t)
	dir := t.TempDir()
	writeAttempt(t, dir, update.Attempt{Version: "98.0.0", Started: time.Now().Add(-time.Minute), Error: "pasta em uso"})
	s := newUpdateTestServiceIn(t, dir, server, server.URL+"/latest")

	s.runAutoUpdate(true)
	if got := downloads(); len(got) == 0 {
		t.Fatal("the failure of 98.0.0 paused the installation of 99.0.0")
	}
}

// The helper may still be extracting the package when the person opens the
// app again: the version waits, with no error to show until
// updateInProgress passes.
func TestUnfinishedAttemptPausesTheVersionWithoutAnErrorAtFirst(t *testing.T) {
	server, downloads := newerReleaseServer(t)
	dir := t.TempDir()
	started := time.Now().Add(-time.Minute)
	writeAttempt(t, dir, update.Attempt{Version: "99.0.0", Started: started})
	s := newUpdateTestServiceIn(t, dir, server, server.URL+"/latest")

	if message, paused := s.updateFailure("99.0.0", started.Add(2*time.Minute)); !paused || message != "" {
		t.Fatalf("two minutes in: message=%q paused=%v", message, paused)
	}
	if message, paused := s.updateFailure("99.0.0", started.Add(30*time.Minute)); !paused || message != "a instalação não terminou" {
		t.Fatalf("thirty minutes in: message=%q paused=%v", message, paused)
	}
	s.runAutoUpdate(true)
	if got := downloads(); len(got) != 0 {
		t.Fatalf("downloaded %v while the helper may still be at work", got)
	}
}

// Once the version that the record names runs, the record has served.
func TestRunningTheInstalledVersionRemovesTheAttemptRecord(t *testing.T) {
	dir := t.TempDir()
	path := writeAttempt(t, dir, update.Attempt{Version: update.Version, Started: time.Now(), Error: "pasta em uso"})
	s, err := New(context.Background(), dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("record kept after the update installed: %v", err)
	}
	if _, paused := s.updateFailure(update.Version, time.Now()); paused {
		t.Fatal("the installed version is still paused")
	}
}

// The banner's restart button asks for the installation, so the next start
// installs at once.
func TestClearUpdateFailureLetsTheNextStartInstall(t *testing.T) {
	server, downloads := newerReleaseServer(t)
	dir := t.TempDir()
	path := writeAttempt(t, dir, update.Attempt{Version: "99.0.0", Started: time.Now(), Error: "pasta em uso"})
	s := newUpdateTestServiceIn(t, dir, server, server.URL+"/latest")

	if err := s.ClearUpdateFailure(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("record kept: %v", err)
	}
	s.runAutoUpdate(true)
	if got := downloads(); len(got) == 0 {
		t.Fatal("the installation stayed paused after the person asked for it")
	}
	if err := s.ClearUpdateFailure(); err != nil {
		t.Fatalf("clearing without a record: %v", err)
	}
}

func TestInstallationRecordTakesTheVersionFromThePackageName(t *testing.T) {
	dir := t.TempDir()
	now := time.Date(2026, 12, 15, 10, 0, 0, 0, time.UTC)
	if !recordUpdateAttempt(dir, filepath.Join(dir, "AnimeCaos-3.3.0-windows-amd64.zip"), now) {
		t.Fatal("the attempt was not recorded")
	}
	a, err := update.ReadAttempt(filepath.Join(dir, update.AttemptFile))
	if err != nil || a.Version != "3.3.0" || a.From != update.Version || !a.Started.Equal(now) || a.Error != "" {
		t.Fatalf("record = %+v, err=%v", a, err)
	}
	if recordUpdateAttempt(dir, filepath.Join(dir, "pacote.zip"), now) {
		t.Fatal("recorded a package whose name has no version")
	}
}
