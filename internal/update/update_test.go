package update

import (
	"archive/zip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/henriqqw/animecaos/internal/netx"
	"net/http"
	"net/http/httptest"
)

func TestVersionComparison(t *testing.T) {
	for _, v := range []struct {
		a, b string
		want bool
	}{{"v3.0.0", "3.0.0-dev", true}, {"3.0.1", "3.0.0", true}, {"2.9.9", "3.0.0", false}, {"3.0.0", "3.0.0", false}, {"4.0.0", "3.9.9", true}} {
		if Newer(v.a, v.b) != v.want {
			t.Fatalf("%s %s", v.a, v.b)
		}
	}
}
func TestStageRejectsTraversal(t *testing.T) {
	for _, name := range []string{"../outside", "dir/../../outside"} {
		dir := t.TempDir()
		file := filepath.Join(dir, "package.zip")
		f, _ := os.Create(file)
		z := zip.NewWriter(f)
		w, _ := z.Create(name)
		w.Write([]byte("evil"))
		z.Close()
		f.Close()
		if Stage(file, filepath.Join(dir, "staged")) == nil {
			t.Fatalf("accepted %s", name)
		}
		if _, e := os.Stat(filepath.Join(dir, "outside")); !os.IsNotExist(e) {
			t.Fatal("escaped extraction directory")
		}
	}
}

func TestDownloadChecksReleaseChecksumBeforePublishing(t *testing.T) {
	payload := []byte("signed-by-checksum-release-payload")
	digest := sha256.Sum256(payload)
	artifactName := "AnimeCaos-99.0.0-windows-amd64.zip"
	if runtime.GOOS == "linux" {
		artifactName = "AnimeCaos-99.0.0-x86_64.AppImage"
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/latest":
			json.NewEncoder(w).Encode(map[string]any{"tag_name": "v99.0.0", "assets": []any{
				map[string]string{"name": "SHA256SUMS", "browser_download_url": serverURL(r, "/checksums")},
				map[string]string{"name": artifactName, "browser_download_url": serverURL(r, "/package")},
			}})
		case "/checksums":
			fmt.Fprintf(w, "%s  %s\n", hex.EncodeToString(digest[:]), artifactName)
		case "/package":
			w.Write(payload)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	client := netx.New()
	client.HTTP = server.Client()
	service := New(client)
	service.API = server.URL + "/latest"
	info, err := service.Check(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if !info.Available || info.Name != artifactName {
		t.Fatalf("unexpected release selection: %+v", info)
	}
	path, err := service.Download(context.Background(), info, t.TempDir(), func(int) {})
	if err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(path)
	if err != nil || string(got) != string(payload) {
		t.Fatalf("downloaded payload = %q, err=%v", got, err)
	}
}

func TestDownloadRejectsChecksumMismatch(t *testing.T) {
	payload := []byte("tampered")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/checksums":
			fmt.Fprintln(w, strings.Repeat("0", 64)+"  package.zip")
		case "/package":
			w.Write(payload)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	client := netx.New()
	client.HTTP = server.Client()
	service := New(client)
	info := Info{Available: true, URL: server.URL + "/package", ChecksumURL: server.URL + "/checksums", Name: "package.zip"}
	dir := t.TempDir()
	if _, err := service.Download(context.Background(), info, dir, func(int) {}); err == nil {
		t.Fatal("accepted a package with a mismatched checksum")
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatalf("checksum-failed download left files behind: %v", entries)
	}
}

func TestApplyHelperRunsFromOutsideInstallDirectory(t *testing.T) {
	root := t.TempDir()
	target := filepath.Join(root, "installed")
	cmd := newApplyCommand("updater", filepath.Join(root, "updates", "package.zip"), target, 42)
	if got, want := filepath.Clean(cmd.Dir), filepath.Clean(root); got != want {
		t.Fatalf("helper working directory = %q, want installation parent %q", got, want)
	}
}

func TestUpdateHelperCleansIncompleteStage(t *testing.T) {
	root := t.TempDir()
	target := filepath.Join(root, "installed")
	if err := os.MkdirAll(target, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(target, "AnimeCaos.exe"), []byte("old-app"), 0755); err != nil {
		t.Fatal(err)
	}
	packagePath := writeUpdateZip(t, root, map[string][]byte{"README.txt": []byte("incomplete package")})
	reopen, err := runHelper(packagePath, target, 2147483647, func(string) error { return nil })
	if err == nil {
		t.Fatal("incomplete package was accepted")
	}
	if want := filepath.Join(target, "AnimeCaos.exe"); reopen != want {
		t.Fatalf("reopen = %q, want the untouched previous version %q", reopen, want)
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), ".animecaos-update-") {
			t.Fatalf("failed update left staging directory %q", entry.Name())
		}
	}
}

func TestUpdateHelperReplacesApplicationAndPreservesUserData(t *testing.T) {
	root := t.TempDir()
	target := filepath.Join(root, "installed")
	if err := os.MkdirAll(target, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(target, "AnimeCaos.exe"), []byte("old-app"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(target, "unins000.exe"), []byte("installer-record"), 0755); err != nil {
		t.Fatal(err)
	}
	dataDir := filepath.Join(root, "user-data")
	if err := os.MkdirAll(dataDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dataDir, "state.db"), []byte("user-progress"), 0600); err != nil {
		t.Fatal(err)
	}
	packagePath := writeUpdateZip(t, root, map[string][]byte{
		"AnimeCaos.exe":         []byte("new-app"),
		"release-manifest.json": []byte(`{"version":"3.1.0"}`),
		"bin/mpv.exe":           []byte("new-mpv"),
	})
	if _, err := runHelper(packagePath, target, 2147483647, func(string) error { return nil }); err != nil {
		t.Fatal(err)
	}
	if got, err := os.ReadFile(filepath.Join(target, "AnimeCaos.exe")); err != nil || string(got) != "new-app" {
		t.Fatalf("updated app = %q, err=%v", got, err)
	}
	if got, err := os.ReadFile(filepath.Join(target, "unins000.exe")); err != nil || string(got) != "installer-record" {
		t.Fatalf("uninstaller record was not preserved: %q, err=%v", got, err)
	}
	if got, err := os.ReadFile(filepath.Join(dataDir, "state.db")); err != nil || string(got) != "user-progress" {
		t.Fatalf("user data changed during update: %q, err=%v", got, err)
	}
}

func TestUpdateHelperRollsBackWhenUpdatedAppCannotStart(t *testing.T) {
	root := t.TempDir()
	target := filepath.Join(root, "installed")
	if err := os.MkdirAll(target, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(target, "AnimeCaos.exe"), []byte("old-app"), 0755); err != nil {
		t.Fatal(err)
	}
	packagePath := writeUpdateZip(t, root, map[string][]byte{
		"AnimeCaos.exe":         []byte("new-app"),
		"release-manifest.json": []byte(`{"version":"3.1.0"}`),
	})
	launchErr := errors.New("startup failed")
	reopen, err := runHelper(packagePath, target, 2147483647, func(string) error { return launchErr })
	if !errors.Is(err, launchErr) {
		t.Fatalf("update error = %v, want startup failure", err)
	}
	if got, err := os.ReadFile(filepath.Join(target, "AnimeCaos.exe")); err != nil || string(got) != "old-app" {
		t.Fatalf("previous app was not restored: %q, err=%v", got, err)
	}
	if want := filepath.Join(target, "AnimeCaos.exe"); reopen != want {
		t.Fatalf("reopen = %q, want the restored version %q", reopen, want)
	}
}

// The first failed start left <target>.failed behind. The next failure could
// not move the new version onto that name, the error was ignored, and the
// version that does not open stayed installed.
func TestUpdateHelperRestoresThePreviousVersionAfterRepeatedFailures(t *testing.T) {
	root := t.TempDir()
	target := filepath.Join(root, "installed")
	if err := os.MkdirAll(target, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(target, "AnimeCaos.exe"), []byte("old-app"), 0755); err != nil {
		t.Fatal(err)
	}
	packagePath := writeUpdateZip(t, root, map[string][]byte{
		"AnimeCaos.exe":         []byte("new-app"),
		"release-manifest.json": []byte(`{"version":"3.1.0"}`),
	})
	launchErr := errors.New("o aplicativo atualizado encerrou durante a inicialização")
	for attempt := 1; attempt <= 3; attempt++ {
		_, err := runHelper(packagePath, target, 2147483647, func(string) error { return launchErr })
		if !errors.Is(err, launchErr) {
			t.Fatalf("tentativa %d: erro = %v, want a falha de inicialização", attempt, err)
		}
		if got, err := os.ReadFile(filepath.Join(target, "AnimeCaos.exe")); err != nil || string(got) != "old-app" {
			t.Fatalf("tentativa %d deixou instalada a versão que não abre: %q, err=%v", attempt, got, err)
		}
	}
	// The three attempts ran within the same second, so the names differ only
	// by the -2 and -3 that freePath adds.
	if failed, _ := filepath.Glob(target + ".failed-*"); len(failed) != 3 {
		t.Fatalf("copies that did not open = %v, want one per attempt", failed)
	}
}

// installOldApp creates root/installed with the version being replaced.
func installOldApp(t *testing.T, root string) string {
	t.Helper()
	target := filepath.Join(root, "installed")
	if err := os.MkdirAll(target, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(target, "AnimeCaos.exe"), []byte("old-app"), 0755); err != nil {
		t.Fatal(err)
	}
	return target
}

// failRename makes the renames for which fail returns true fail with err.
func failRename(t *testing.T, err error, fail func(from, to string) bool) {
	t.Helper()
	original := rename
	t.Cleanup(func() { rename = original })
	rename = func(from, to string) error {
		if fail(from, to) {
			return err
		}
		return original(from, to)
	}
}

// When the new version cannot be put in place, the previous one goes back and
// is the version to reopen.
func TestUpdateHelperReopensThePreviousVersionWhenTheNewOneCannotBePutInPlace(t *testing.T) {
	root := t.TempDir()
	target := installOldApp(t, root)
	packagePath := writeUpdateZip(t, root, map[string][]byte{
		"AnimeCaos.exe":         []byte("new-app"),
		"release-manifest.json": []byte(`{"version":"3.1.0"}`),
	})
	lockErr := errors.New("pasta bloqueada")
	failRename(t, lockErr, func(from, _ string) bool { return strings.HasPrefix(filepath.Base(from), ".animecaos-update-") })
	reopen, err := runHelper(packagePath, target, 2147483647, func(string) error {
		t.Fatal("opened a version that was not put in place")
		return nil
	})
	if !errors.Is(err, lockErr) {
		t.Fatalf("update error = %v, want the failed rename", err)
	}
	if got, err := os.ReadFile(filepath.Join(target, "AnimeCaos.exe")); err != nil || string(got) != "old-app" {
		t.Fatalf("previous app was not put back: %q, err=%v", got, err)
	}
	if want := filepath.Join(target, "AnimeCaos.exe"); reopen != want {
		t.Fatalf("reopen = %q, want %q", reopen, want)
	}
}

// When the previous version cannot be moved back, the folder holds no version
// to open: nothing is reopened, and the error says where the previous one is.
func TestUpdateHelperReportsWhereThePreviousVersionIsWhenItCannotBeRestored(t *testing.T) {
	root := t.TempDir()
	target := installOldApp(t, root)
	packagePath := writeUpdateZip(t, root, map[string][]byte{
		"AnimeCaos.exe":         []byte("new-app"),
		"release-manifest.json": []byte(`{"version":"3.1.0"}`),
	})
	lockErr := errors.New("pasta bloqueada")
	failRename(t, lockErr, func(from, _ string) bool { return strings.Contains(filepath.Base(from), ".previous-") })
	launchErr := errors.New("startup failed")
	reopen, err := runHelper(packagePath, target, 2147483647, func(string) error { return launchErr })
	if !errors.Is(err, launchErr) || !errors.Is(err, lockErr) {
		t.Fatalf("update error = %v, want the startup failure and the failed rename", err)
	}
	if reopen != "" {
		t.Fatalf("reopen = %q, but the folder holds no version", reopen)
	}
	backups, _ := filepath.Glob(target + ".previous-*")
	if len(backups) != 1 || !strings.Contains(err.Error(), backups[0]) {
		t.Fatalf("error %q does not name the previous version among %v", err, backups)
	}
	if got, err := os.ReadFile(filepath.Join(backups[0], "AnimeCaos.exe")); err != nil || string(got) != "old-app" {
		t.Fatalf("previous version = %q, err=%v", got, err)
	}
}

// When the new version cannot be moved aside, it stays in the folder: nothing
// is reopened, and the error says where the previous version is.
func TestUpdateHelperReportsWhereThePreviousVersionIsWhenTheNewOneCannotBeMoved(t *testing.T) {
	root := t.TempDir()
	target := installOldApp(t, root)
	packagePath := writeUpdateZip(t, root, map[string][]byte{
		"AnimeCaos.exe":         []byte("new-app"),
		"release-manifest.json": []byte(`{"version":"3.1.0"}`),
	})
	lockErr := errors.New("pasta bloqueada")
	failRename(t, lockErr, func(_, to string) bool { return strings.Contains(filepath.Base(to), ".failed-") })
	launchErr := errors.New("startup failed")
	reopen, err := runHelper(packagePath, target, 2147483647, func(string) error { return launchErr })
	if !errors.Is(err, launchErr) || !errors.Is(err, lockErr) {
		t.Fatalf("update error = %v, want the startup failure and the failed rename", err)
	}
	if reopen != "" {
		t.Fatalf("reopen = %q, but the folder holds the version that does not open", reopen)
	}
	backups, _ := filepath.Glob(target + ".previous-*")
	if len(backups) != 1 || !strings.Contains(err.Error(), backups[0]) {
		t.Fatalf("error %q does not name the previous version among %v", err, backups)
	}
}

// The reopened app reads the record when it starts, so the error has to be in
// it before the helper opens the app.
func TestHelperFailureIsRecordedBeforeThePreviousVersionReopens(t *testing.T) {
	dir := t.TempDir()
	record := filepath.Join(dir, AttemptFile)
	if err := WriteAttempt(record, Attempt{Version: "3.3.0", From: "3.2.1", Started: time.Now()}); err != nil {
		t.Fatal(err)
	}
	failure := errors.New("pasta em uso")
	var opened string
	err := reportFailure(dir, filepath.Join(dir, "AnimeCaos.exe"), failure, func(path string) error {
		opened = path
		if a, err := ReadAttempt(record); err != nil || a.Error != "pasta em uso" || a.Version != "3.3.0" {
			t.Fatalf("record when the app reopened = %+v, err=%v", a, err)
		}
		return nil
	}, func(string, string) { t.Fatal("showed the error although the previous version reopened") })
	if !errors.Is(err, failure) || opened == "" {
		t.Fatalf("err=%v opened=%q", err, opened)
	}
	if got, err := os.ReadFile(filepath.Join(dir, "updater-error.log")); err != nil || string(got) != "pasta em uso" {
		t.Fatalf("updater-error.log = %q, err=%v", got, err)
	}
}

// Without a version to reopen, or when it does not start, the error box is the
// only thing the person sees.
func TestHelperFailureIsShownWhenNoVersionCanBeReopened(t *testing.T) {
	dir := t.TempDir()
	failure := errors.New("a versão anterior ficou em X")
	var message string
	show := func(_, m string) { message = m }
	_ = reportFailure(dir, "", failure, func(string) error {
		t.Fatal("started an app without a version to reopen")
		return nil
	}, show)
	if !strings.Contains(message, "a versão anterior ficou em X") {
		t.Fatalf("message = %q", message)
	}
	// The release smoke test runs the helper by hand, without a record.
	if _, err := os.Stat(filepath.Join(dir, AttemptFile)); !os.IsNotExist(err) {
		t.Fatalf("the helper created a record: %v", err)
	}
	message = ""
	err := reportFailure(dir, filepath.Join(dir, "AnimeCaos.exe"), failure, func(string) error { return errors.New("arquivo não encontrado") }, show)
	if !errors.Is(err, failure) || !strings.Contains(message, "arquivo não encontrado") {
		t.Fatalf("err=%v message=%q", err, message)
	}
}

func TestStartupErrorSinceOnlyReadsTheNewVersionsLog(t *testing.T) {
	path := filepath.Join(t.TempDir(), "startup-error.log")
	if err := os.WriteFile(path, []byte("WebView2 ausente\n"), 0600); err != nil {
		t.Fatal(err)
	}
	launched := time.Now()
	if got := startupErrorSince(path, launched); got != "WebView2 ausente" {
		t.Fatalf("log written after the launch = %q", got)
	}
	old := launched.Add(-time.Hour)
	if err := os.Chtimes(path, old, old); err != nil {
		t.Fatal(err)
	}
	if got := startupErrorSince(path, launched); got != "" {
		t.Fatalf("log from an earlier run = %q", got)
	}
}

// smallReads hands the response body over in 1000-byte reads, as a slow
// connection does, so progress is exercised once per read.
type smallReads struct{ io.ReadCloser }

func (r smallReads) Read(p []byte) (int, error) {
	if len(p) > 1000 {
		p = p[:1000]
	}
	return r.ReadCloser.Read(p)
}

type smallReadTransport struct{ base http.RoundTripper }

func (t smallReadTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	resp, err := t.base.RoundTrip(req)
	if err == nil {
		resp.Body = smallReads{resp.Body}
	}
	return resp, err
}

// Each progress call becomes a startup-update event and a frontend render, so
// a 670 MB package must not report thousands of identical percentages.
func TestDownloadReportsProgressOncePerPercent(t *testing.T) {
	payload := make([]byte, 1<<20)
	for i := range payload {
		payload[i] = byte(i)
	}
	digest := sha256.Sum256(payload)
	artifactName := "AnimeCaos-3.1.0-windows-amd64.zip"
	if runtime.GOOS == "linux" {
		artifactName = "AnimeCaos-3.1.0-x86_64.AppImage"
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/checksums":
			fmt.Fprintf(w, "%s  %s\n", hex.EncodeToString(digest[:]), artifactName)
		case "/package":
			w.Header().Set("Content-Length", strconv.Itoa(len(payload)))
			w.Write(payload)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	client := netx.New()
	client.HTTP = &http.Client{Transport: smallReadTransport{server.Client().Transport}}
	info := Info{Available: true, Name: artifactName, URL: server.URL + "/package", ChecksumURL: server.URL + "/checksums"}
	var reported []int
	if _, err := New(client).Download(context.Background(), info, t.TempDir(), func(percent int) { reported = append(reported, percent) }); err != nil {
		t.Fatal(err)
	}
	if len(reported) == 0 || len(reported) > 101 {
		t.Fatalf("progress reported %d times, want between 1 and 101", len(reported))
	}
	for i := 1; i < len(reported); i++ {
		if reported[i] <= reported[i-1] {
			t.Fatalf("progress repeated or went back: %v", reported[i-1:i+1])
		}
	}
	if last := reported[len(reported)-1]; last != 100 {
		t.Fatalf("last progress = %d, want 100", last)
	}
}

func TestUpdateHelperReplacesAppImage(t *testing.T) {
	root := t.TempDir()
	target := filepath.Join(root, "AnimeCaos.AppImage")
	if err := os.WriteFile(target, []byte("\x7fELF-old-build"), 0755); err != nil {
		t.Fatal(err)
	}
	packagePath := filepath.Join(root, "AnimeCaos-3.1.0-x86_64.AppImage")
	if err := os.WriteFile(packagePath, []byte("\x7fELF-new-build"), 0644); err != nil {
		t.Fatal(err)
	}
	var launched string
	if _, err := runHelper(packagePath, target, 2147483647, func(path string) error { launched = path; return nil }); err != nil {
		t.Fatal(err)
	}
	if got, err := os.ReadFile(target); err != nil || string(got) != "\x7fELF-new-build" {
		t.Fatalf("updated AppImage = %q, err=%v", got, err)
	}
	if launched != target {
		t.Fatalf("launched %q, want %q", launched, target)
	}
	if runtime.GOOS != "windows" {
		if info, err := os.Stat(target); err != nil || info.Mode().Perm()&0100 == 0 {
			t.Fatalf("updated AppImage is not executable: %v, err=%v", info.Mode(), err)
		}
	}
	backups, _ := filepath.Glob(target + ".previous-*")
	if len(backups) != 1 {
		t.Fatalf("backups = %v, want the previous build kept for the rollback window", backups)
	}
	if got, err := os.ReadFile(backups[0]); err != nil || string(got) != "\x7fELF-old-build" {
		t.Fatalf("backup = %q, err=%v", got, err)
	}
}

func TestUpdateHelperRejectsPackageThatIsNotAnAppImage(t *testing.T) {
	root := t.TempDir()
	target := filepath.Join(root, "AnimeCaos.AppImage")
	if err := os.WriteFile(target, []byte("\x7fELF-old-build"), 0755); err != nil {
		t.Fatal(err)
	}
	packagePath := filepath.Join(root, "AnimeCaos-3.1.0-x86_64.AppImage")
	if err := os.WriteFile(packagePath, []byte("<html>not a build</html>"), 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := runHelper(packagePath, target, 2147483647, func(string) error { return nil }); err == nil {
		t.Fatal("helper accepted a package without an ELF header")
	}
	if got, err := os.ReadFile(target); err != nil || string(got) != "\x7fELF-old-build" {
		t.Fatalf("target changed after a rejected package: %q, err=%v", got, err)
	}
}

func writeUpdateZip(t *testing.T, dir string, files map[string][]byte) string {
	t.Helper()
	path := filepath.Join(dir, "update.zip")
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	archive := zip.NewWriter(file)
	for name, content := range files {
		entry, err := archive.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = entry.Write(content); err != nil {
			t.Fatal(err)
		}
	}
	if err := archive.Close(); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
	return path
}

func serverURL(r *http.Request, path string) string {
	return "http://" + r.Host + path
}
