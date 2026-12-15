package app

import (
	"io"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"time"

	"github.com/henriqqw/animecaos/internal/update"
)

// Disk housekeeping runs once per start, well after the update helper's
// rollback window: the helper waits three seconds after opening the new
// version and restores the previous install if it exits, so the backup must
// survive that long. It removes what earlier updates left behind and keeps the
// image cache under its cap.
const (
	maintenanceDelay      = 2 * time.Minute
	imageCacheMaxBytes    = 150 << 20
	imageCacheTargetBytes = 120 << 20
	// Helper copies and partial downloads younger than this may belong to an
	// update in progress, so they are kept until a later start.
	abandonedFileAge = time.Hour
	imageUseRefresh  = 24 * time.Hour
)

var (
	updateBackupSuffix = regexp.MustCompile(`^\.((previous|failed)-\d{8}-\d{6}(-\d+)?|failed)$`)
	updatePackageName  = regexp.MustCompile(`^AnimeCaos-(.+)-(windows-amd64\.zip|x86_64\.AppImage)$`)
)

// StartMaintenance schedules the disk housekeeping for this process.
func (s *Service) StartMaintenance() {
	go func() {
		timer := time.NewTimer(maintenanceDelay)
		defer timer.Stop()
		select {
		case <-timer.C:
			s.runMaintenance(time.Now())
		case <-s.ctx.Done():
		}
	}()
}

func (s *Service) runMaintenance(now time.Time) {
	if executable, err := os.Executable(); err == nil {
		if target, ok := startupUpdateTarget(runtime.GOOS, executable, os.Getenv("APPIMAGE"), os.Getenv("FLATPAK_ID")); ok {
			removeUpdateLeftovers(target, filepath.Join(s.db.Dir, "updates"), update.Version, now)
		}
	}
	pruneImageCache(filepath.Join(s.db.Dir, "images"), imageCacheMaxBytes, imageCacheTargetBytes, now)
}

// removeUpdateLeftovers deletes what updateLeftovers finds. Errors are
// ignored: a file still in use is retried on the next start.
func removeUpdateLeftovers(target, updatesDir, version string, now time.Time) {
	for _, path := range updateLeftovers(target, updatesDir, version, now) {
		_ = os.RemoveAll(path)
	}
}

// updateLeftovers lists, next to target, the previous install and the failed
// copy that the update helper names <target>.previous-<timestamp> and
// <target>.failed-<timestamp> (<target>.failed up to v3.2.0), but only when they look like an AnimeCaos install of the
// same kind as target. Inside a Windows install it lists the WebView2 runtime
// that packages up to v3.1.x carried. In updatesDir it lists abandoned helper
// copies and partial downloads, and packages that are not newer than version.
func updateLeftovers(target, updatesDir, version string, now time.Time) []string {
	var leftovers []string
	if info, err := os.Stat(target); err == nil {
		base, parent := filepath.Base(target), filepath.Dir(target)
		entries, _ := os.ReadDir(parent)
		for _, entry := range entries {
			name := entry.Name()
			if !strings.HasPrefix(name, base) || !updateBackupSuffix.MatchString(name[len(base):]) {
				continue
			}
			if path := filepath.Join(parent, name); looksLikeInstall(path, info.IsDir()) {
				leftovers = append(leftovers, path)
			}
		}
		if info.IsDir() {
			if path, ok := bundledWebView2Leftover(target); ok {
				leftovers = append(leftovers, path)
			}
		}
	}
	entries, _ := os.ReadDir(updatesDir)
	for _, entry := range entries {
		if !entry.Type().IsRegular() {
			continue
		}
		name, path := entry.Name(), filepath.Join(updatesDir, entry.Name())
		switch {
		case strings.HasPrefix(name, "animecaos-updater-"),
			strings.HasPrefix(name, "update-") && strings.HasSuffix(name, ".part"):
			if olderThan(entry, now, abandonedFileAge) {
				leftovers = append(leftovers, path)
			}
		default:
			if match := updatePackageName.FindStringSubmatch(name); match != nil && !update.Newer(match[1], version) {
				leftovers = append(leftovers, path)
			}
		}
	}
	return leftovers
}

// looksLikeInstall reports whether path is an AnimeCaos folder (with
// AnimeCaos.exe) when dir is true, or an ELF executable when dir is false.
func looksLikeInstall(path string, dir bool) bool {
	info, err := os.Lstat(path)
	if err != nil || info.Mode()&os.ModeSymlink != 0 || info.IsDir() != dir {
		return false
	}
	if dir {
		_, err = os.Stat(filepath.Join(path, "AnimeCaos.exe"))
		return err == nil
	}
	f, err := os.Open(path)
	if err != nil {
		return false
	}
	defer f.Close()
	header := make([]byte, 4)
	_, err = io.ReadFull(f, header)
	return err == nil && string(header) == "\x7fELF"
}

// bundledWebView2Leftover finds bin/webview2, the WebView2 Fixed Version
// (672 MB) that the Windows package carried up to v3.1.x. The app now uses the
// system's Evergreen Runtime and never starts that copy. The auto-update
// replaces the whole folder, so the copy only remains after a setup over an
// older install that could not delete it, or after the portable ZIP was
// extracted over an older folder. A link is never followed.
func bundledWebView2Leftover(install string) (string, bool) {
	dir := filepath.Join(install, "bin", "webview2")
	info, err := os.Lstat(dir)
	if err != nil || !info.IsDir() {
		return "", false
	}
	browser, err := os.Lstat(filepath.Join(dir, "msedgewebview2.exe"))
	if err != nil || !browser.Mode().IsRegular() {
		return "", false
	}
	return dir, true
}

func olderThan(entry os.DirEntry, now time.Time, age time.Duration) bool {
	info, err := entry.Info()
	return err == nil && now.Sub(info.ModTime()) > age
}

// pruneImageCache removes abandoned partial writes and, when the cache passes
// maxBytes, the least recently used images until it fits targetBytes. Image
// refreshes the modification time on each cache hit, so it marks use.
func pruneImageCache(dir string, maxBytes, targetBytes int64, now time.Time) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	type cachedImage struct {
		path string
		size int64
		used time.Time
	}
	var images []cachedImage
	var total int64
	for _, entry := range entries {
		if !entry.Type().IsRegular() {
			continue
		}
		info, err := entry.Info()
		if err != nil {
			continue
		}
		path := filepath.Join(dir, entry.Name())
		if strings.HasSuffix(entry.Name(), ".part") {
			if now.Sub(info.ModTime()) > abandonedFileAge {
				_ = os.Remove(path)
			}
			continue
		}
		images = append(images, cachedImage{path, info.Size(), info.ModTime()})
		total += info.Size()
	}
	if total <= maxBytes {
		return
	}
	sort.Slice(images, func(i, j int) bool { return images[i].used.Before(images[j].used) })
	for _, image := range images {
		if total <= targetBytes {
			return
		}
		if os.Remove(image.path) == nil {
			total -= image.size
		}
	}
}
