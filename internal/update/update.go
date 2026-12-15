package update

import (
	"archive/zip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"github.com/henriqqw/animecaos/internal/netx"
	"github.com/henriqqw/animecaos/internal/platform"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

var Version = "3.2.0"

type Info struct {
	Version     string `json:"version"`
	Notes       string `json:"notes"`
	URL         string `json:"url"`
	Name        string `json:"name"`
	ChecksumURL string `json:"checksumUrl"`
	Available   bool   `json:"available"`
	Managed     bool   `json:"managed"`
}
type Service struct {
	Client *netx.Client
	API    string
}

func New(c *netx.Client) *Service {
	return &Service{c, "https://api.github.com/repos/henriqqw/animecaos/releases/latest"}
}
func Newer(latest, current string) bool {
	parse := func(s string) [3]int {
		var v [3]int
		for i, p := range strings.Split(strings.Split(strings.TrimPrefix(s, "v"), "-")[0], ".") {
			if i > 2 {
				break
			}
			v[i], _ = strconv.Atoi(p)
		}
		return v
	}
	a, b := parse(latest), parse(current)
	for i := 0; i < 3; i++ {
		if a[i] != b[i] {
			return a[i] > b[i]
		}
	}
	return strings.Contains(current, "-") && !strings.Contains(latest, "-")
}
func (s *Service) Check(ctx context.Context) (Info, error) {
	out := Info{Version: Version, Managed: os.Getenv("FLATPAK_ID") != ""}
	var r struct {
		Tag    string `json:"tag_name"`
		Body   string `json:"body"`
		Assets []struct {
			Name string `json:"name"`
			URL  string `json:"browser_download_url"`
		} `json:"assets"`
	}
	if e := s.Client.JSON(ctx, "GET", s.API, nil, nil, &r); e != nil {
		return out, e
	}
	out.Version = strings.TrimPrefix(r.Tag, "v")
	out.Notes = r.Body
	for _, a := range r.Assets {
		if a.Name == "SHA256SUMS" {
			out.ChecksumURL = a.URL
		}
		if runtime.GOOS == "windows" && strings.HasSuffix(a.Name, "windows-amd64.zip") || runtime.GOOS == "linux" && strings.HasSuffix(a.Name, "x86_64.AppImage") {
			out.URL = a.URL
			out.Name = a.Name
		}
	}
	out.Available = Newer(out.Version, Version) && out.URL != ""
	return out, nil
}
func (s *Service) Download(ctx context.Context, info Info, dir string, progress func(int)) (string, error) {
	if !info.Available || info.Managed {
		return "", fmt.Errorf("atualização indisponível ou gerenciada pelo Flatpak")
	}
	if info.ChecksumURL == "" {
		return "", fmt.Errorf("release sem SHA256SUMS; atualização não aplicada")
	}
	r, e := s.Client.Do(ctx, "GET", info.ChecksumURL, nil, nil)
	if e != nil {
		return "", e
	}
	checks, e := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	r.Body.Close()
	if e != nil {
		return "", e
	}
	want := ""
	for _, line := range strings.Split(string(checks), "\n") {
		f := strings.Fields(line)
		if len(f) >= 2 && strings.TrimPrefix(f[1], "*") == info.Name {
			want = f[0]
		}
	}
	if len(want) != 64 {
		return "", fmt.Errorf("checksum do pacote não encontrado")
	}
	if e = os.MkdirAll(dir, 0700); e != nil {
		return "", e
	}
	f, e := os.CreateTemp(dir, "update-*.part")
	if e != nil {
		return "", e
	}
	tmp := f.Name()
	defer os.Remove(tmp)
	defer f.Close()
	r, e = s.Client.Stream(ctx, info.URL, nil)
	if e != nil {
		return "", e
	}
	defer r.Body.Close()
	h := sha256.New()
	buf := make([]byte, 128<<10)
	var count int64
	// Each call becomes a frontend event; a network read is often only a few
	// KiB, so report a percentage once, when it changes.
	reported := -1
	for {
		n, err := r.Body.Read(buf)
		if n > 0 {
			if _, e = io.MultiWriter(f, h).Write(buf[:n]); e != nil {
				return "", e
			}
			count += int64(n)
			if count > 2<<30 {
				return "", fmt.Errorf("pacote excede 2 GB")
			}
			if r.ContentLength > 0 {
				if percent := int(count * 100 / r.ContentLength); percent != reported {
					reported = percent
					progress(percent)
				}
			}
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			return "", err
		}
	}
	if !strings.EqualFold(hex.EncodeToString(h.Sum(nil)), want) {
		return "", fmt.Errorf("checksum inválido; pacote descartado")
	}
	if e = f.Sync(); e != nil {
		return "", e
	}
	f.Close()
	dest := filepath.Join(dir, filepath.Base(info.Name))
	if e = os.Rename(tmp, dest); e != nil {
		return "", e
	}
	return dest, nil
}
func Stage(zipPath, dir string) error {
	z, e := zip.OpenReader(zipPath)
	if e != nil {
		return e
	}
	defer z.Close()
	seen := map[string]bool{}
	var total uint64
	for _, f := range z.File {
		if strings.ContainsAny(f.Name, "\\:\x00") {
			return fmt.Errorf("nome inválido no pacote")
		}
		p := filepath.Join(dir, filepath.FromSlash(f.Name))
		if !platform.Within(dir, p) || f.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("caminho inválido no pacote")
		}
		if f.FileInfo().IsDir() {
			if e = os.MkdirAll(p, 0755); e != nil {
				return e
			}
			continue
		}
		canonical := strings.ToLower(filepath.Clean(p))
		if seen[canonical] {
			return fmt.Errorf("arquivo duplicado no pacote")
		}
		seen[canonical] = true
		total += f.UncompressedSize64
		if total > 4<<30 {
			return fmt.Errorf("pacote descompactado excede 4 GB")
		}
		if f.UncompressedSize64 > 2<<30 {
			return fmt.Errorf("arquivo excessivamente grande")
		}
		if e = os.MkdirAll(filepath.Dir(p), 0755); e != nil {
			return e
		}
		r, e := f.Open()
		if e != nil {
			return e
		}
		w, e := os.OpenFile(p, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0755)
		if e != nil {
			r.Close()
			return e
		}
		_, e = io.Copy(w, io.LimitReader(r, 2<<30))
		r.Close()
		ce := w.Close()
		if e != nil {
			return e
		}
		if ce != nil {
			return ce
		}
	}
	return nil
}

// A copied helper waits for the parent to close; it only replaces files in the
// application directory, preserving user data. Existing binaries are backed up.
func Apply(helper, packagePath, target string, pid int) error {
	cmd := newApplyCommand(helper, packagePath, target, pid)
	return cmd.Start()
}

func newApplyCommand(helper, packagePath, target string, pid int) *exec.Cmd {
	cmd := exec.Command(helper, "--apply-update", packagePath, "--target", target, "--parent", strconv.Itoa(pid))
	// The helper must not inherit the application's working directory. On
	// Windows that directory is the install directory, and keeping it as the
	// helper's current directory prevents renaming the directory during update.
	cmd.Dir = filepath.Dir(filepath.Clean(target))
	platform.HideConsole(cmd)
	return cmd
}

// RunHelper is the helper's entry point (main.go, --apply-update). It replaces
// target with the package once the process pid exits and opens the new
// version. When the update fails, it records the error in updater-error.log
// and in the attempt record, both next to the helper copy, and reopens the
// version left in target: the person is not left without the app, and the
// next start knows that this version failed. When target holds no version
// that it can open, it shows the error instead.
func RunHelper(packagePath, target string, pid int) error {
	reopen, err := runHelper(packagePath, target, pid, launchUpdatedApp)
	if err == nil {
		return nil
	}
	return reportFailure(filepath.Dir(os.Args[0]), reopen, err, startApp, platform.ShowError)
}

// reportFailure records err in dir, the folder of the helper copy, and then
// opens reopen. The record comes first because the reopened app reads it at
// startup. Without a version to reopen, or when it does not start, it shows
// err.
func reportFailure(dir, reopen string, err error, start func(string) error, show func(title, message string)) error {
	_ = os.WriteFile(filepath.Join(dir, "updater-error.log"), []byte(err.Error()), 0600)
	recordFailure(filepath.Join(dir, AttemptFile), err)
	if reopen != "" {
		startErr := start(reopen)
		if startErr == nil {
			return err
		}
		err = fmt.Errorf("%w; não foi possível reabrir a versão anterior: %w", err, startErr)
	}
	show("AnimeCaos", "A atualização do AnimeCaos não foi concluída, e o app não pôde ser reaberto.\n\n"+err.Error())
	return err
}

// startApp opens the version left in the install without waiting for it. It
// inherits the helper's working directory, outside the install.
func startApp(path string) error {
	cmd := exec.Command(path)
	platform.HideConsole(cmd)
	if err := cmd.Start(); err != nil {
		return err
	}
	return cmd.Process.Release()
}

// launchUpdatedApp opens the new version and waits three seconds: an exit in
// that window means that the version cannot open. The process gets
// LaunchedByUpdaterEnv, so a startup failure in that window ends it at once
// instead of waiting on a message box (main.go). The error carries what the
// new version wrote to startup-error.log.
func launchUpdatedApp(path string) error {
	cmd := exec.Command(path)
	cmd.Env = append(os.Environ(), platform.LaunchedByUpdaterEnv+"=1")
	platform.HideConsole(cmd)
	started := time.Now()
	if err := cmd.Start(); err != nil {
		return err
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	timer := time.NewTimer(3 * time.Second)
	defer timer.Stop()
	select {
	case err := <-done:
		failure := errors.New("o aplicativo atualizado encerrou durante a inicialização")
		if err != nil {
			failure = fmt.Errorf("%w: %w", failure, err)
		}
		if detail := startupErrorSince(platform.StartupErrorPath(), started); detail != "" {
			failure = fmt.Errorf("%w: %s", failure, detail)
		}
		return failure
	case <-timer.C:
		return nil
	}
}

// startupErrorSince returns the startup error written to path since t. A
// second of tolerance covers file systems that keep coarse times.
func startupErrorSince(path string, t time.Time) string {
	info, err := os.Stat(path)
	if err != nil || info.ModTime().Before(t.Add(-time.Second)) {
		return ""
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(data))
}

// rename is os.Rename; tests replace it to make one step of the swap fail.
var rename = os.Rename

// renameRetries and renameRetryDelay let a rename outlast a short lock: on
// Windows an antivirus or the search indexer may still hold a freshly
// extracted file when the swap starts (transientRenameError).
var (
	renameRetries    = 20
	renameRetryDelay = 500 * time.Millisecond
)

func renameWithRetry(from, to string) error {
	err := rename(from, to)
	for attempt := 1; err != nil && attempt < renameRetries && transientRenameError(err); attempt++ {
		time.Sleep(renameRetryDelay)
		err = rename(from, to)
	}
	return err
}

// freePath returns path, or path with -2, -3… when that name is taken: the
// names carry the time to the second, and two failures in the same second
// must not collide.
func freePath(path string) string {
	candidate := path
	for n := 2; n <= 100; n++ {
		if _, err := os.Lstat(candidate); os.IsNotExist(err) {
			return candidate
		}
		candidate = fmt.Sprintf("%s-%d", path, n)
	}
	return candidate
}

// swapInstall moves target aside, puts next in its place and opens exe. When
// the new version does not open, it moves it to <target>.failed-<time> and
// puts the previous version back. Every rename is checked: the helper up to
// v3.2.0 ignored them and used one fixed .failed name, so the second failed
// update left the version that does not open installed. After a failure,
// reopen is exe when target holds the previous version again, and empty when
// it holds the new version or nothing.
func swapInstall(target, next, exe string, launch func(string) error) (reopen string, err error) {
	stamp := time.Now().Format("20060102-150405")
	backup := freePath(target + ".previous-" + stamp)
	if err := renameWithRetry(target, backup); err != nil {
		return exe, err
	}
	if err := renameWithRetry(next, target); err != nil {
		if restoreErr := renameWithRetry(backup, target); restoreErr != nil {
			return "", fmt.Errorf("%w; a versão anterior ficou em %s: %w", err, backup, restoreErr)
		}
		return exe, err
	}
	launchErr := launch(exe)
	if launchErr == nil {
		return "", nil
	}
	failed := freePath(target + ".failed-" + stamp)
	if err := renameWithRetry(target, failed); err != nil {
		return "", fmt.Errorf("%w; a versão nova continua em %s porque não pôde ser movida, e a anterior ficou em %s: %w", launchErr, target, backup, err)
	}
	if err := renameWithRetry(backup, target); err != nil {
		return "", fmt.Errorf("%w; a versão anterior ficou em %s: %w", launchErr, backup, err)
	}
	return exe, launchErr
}

// runHelper waits for the process pid to exit, replaces target with the
// package and opens the new version. After a failure, reopen names the
// executable of the version left in target, the previous one. It is empty
// when the parent is still running or when target does not hold that version.
func runHelper(packagePath, target string, pid int, launch func(string) error) (reopen string, err error) {
	if !filepath.IsAbs(target) || filepath.Clean(target) == filepath.VolumeName(target)+string(os.PathSeparator) {
		return "", fmt.Errorf("destino de atualização inválido")
	}
	if e := waitParent(pid, 60*time.Second); e != nil {
		return "", e
	}
	if strings.HasSuffix(packagePath, ".AppImage") {
		return replaceAppImage(packagePath, target, launch)
	}
	return replaceInstallFolder(packagePath, target, launch)
}

func replaceAppImage(packagePath, target string, launch func(string) error) (reopen string, err error) {
	// Stream the copy: an AppImage has hundreds of MB, and reading it whole
	// would hold all of it in memory during the update.
	src, e := os.Open(packagePath)
	if e != nil {
		return target, e
	}
	defer src.Close()
	header := make([]byte, 4)
	if _, e = io.ReadFull(src, header); e != nil || string(header) != "\x7fELF" {
		return target, fmt.Errorf("AppImage inválido")
	}
	if _, e = src.Seek(0, io.SeekStart); e != nil {
		return target, e
	}
	f, e := os.CreateTemp(filepath.Dir(target), ".animecaos-new-*")
	if e != nil {
		return target, e
	}
	tmp := f.Name()
	defer os.Remove(tmp)
	if _, e = io.Copy(f, src); e != nil {
		f.Close()
		return target, e
	}
	if e = f.Close(); e != nil {
		return target, e
	}
	if e = os.Chmod(tmp, 0755); e != nil {
		return target, e
	}
	if e = prepareInstallDirectory(target); e != nil {
		return target, e
	}
	return swapInstall(target, tmp, target, launch)
}

func replaceInstallFolder(packagePath, target string, launch func(string) error) (reopen string, err error) {
	exe := filepath.Join(target, "AnimeCaos.exe")
	if _, e := os.Stat(exe); e != nil {
		return "", fmt.Errorf("pasta de aplicativo não reconhecida: %w", e)
	}
	stage, e := os.MkdirTemp(filepath.Dir(target), ".animecaos-update-*")
	if e != nil {
		return exe, e
	}
	defer os.RemoveAll(stage)
	if e = Stage(packagePath, stage); e != nil {
		return exe, e
	}
	for _, name := range []string{"AnimeCaos.exe", "release-manifest.json"} {
		if _, e = os.Stat(filepath.Join(stage, name)); e != nil {
			return exe, fmt.Errorf("pacote incompleto: %s", name)
		}
	}
	// Preserve Inno Setup's uninstall records when updating an installed copy.
	entries, e := os.ReadDir(target)
	if e != nil {
		return exe, e
	}
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasPrefix(strings.ToLower(name), "unins") || (filepath.Ext(name) != ".exe" && filepath.Ext(name) != ".dat" && filepath.Ext(name) != ".msg") {
			continue
		}
		src, e := os.Open(filepath.Join(target, name))
		if e != nil {
			return exe, e
		}
		dst, e := os.OpenFile(filepath.Join(stage, name), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0755)
		if e != nil {
			src.Close()
			return exe, e
		}
		_, e = io.Copy(dst, src)
		src.Close()
		ce := dst.Close()
		if e != nil {
			return exe, e
		}
		if ce != nil {
			return exe, ce
		}
	}
	// Right before the swap, not before the extraction: extracting can take a
	// minute, and the person may open the app again in the meantime.
	if e = prepareInstallDirectory(target); e != nil {
		return exe, e
	}
	return swapInstall(target, stage, exe, launch)
}
