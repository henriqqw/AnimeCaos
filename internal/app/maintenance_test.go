package app

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// A real 1x1 PNG, so readCachedImage accepts it as an image.
var onePixelPNG = []byte("\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR\x00\x00\x00\x01\x00\x00\x00\x01\x08\x06\x00\x00\x00\x1f\x15\xc4\x89\x00\x00\x00\rIDATx\x9cc\xf8\x0f\x00\x00\x01\x01\x00\x05\x18\xd8N\x00\x00\x00\x00IEND\xaeB`\x82")

func writeFile(t *testing.T, path, content string, modified time.Time) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(path, modified, modified); err != nil {
		t.Fatal(err)
	}
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func TestRemoveUpdateLeftoversDeletesOnlyOwnBackupsAndOldPackages(t *testing.T) {
	now := time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC)
	old, fresh := now.Add(-48*time.Hour), now.Add(-5*time.Minute)
	root := t.TempDir()
	target := filepath.Join(root, "AnimeCaos")
	writeFile(t, filepath.Join(target, "AnimeCaos.exe"), "current", old)

	removed := []string{
		filepath.Join(root, "AnimeCaos.previous-20261206-014122"),
		filepath.Join(root, "AnimeCaos.failed"),
		filepath.Join(root, "AnimeCaos.failed-20261214-101500"),
		filepath.Join(root, "AnimeCaos.failed-20261214-101500-2"),
	}
	for _, dir := range removed {
		writeFile(t, filepath.Join(dir, "AnimeCaos.exe"), "old build", old)
	}
	kept := []string{
		filepath.Join(root, "AnimeCaos.previous-20261206-014122-copy"), // not the helper's name
		filepath.Join(root, "AnimeCaos.previous-20261201-000000"),      // no AnimeCaos.exe inside
		filepath.Join(root, "Outro.previous-20261206-014122"),          // another program
	}
	writeFile(t, filepath.Join(kept[0], "AnimeCaos.exe"), "user copy", old)
	writeFile(t, filepath.Join(kept[1], "notes.txt"), "user folder", old)
	writeFile(t, filepath.Join(kept[2], "AnimeCaos.exe"), "other", old)

	updates := filepath.Join(root, "data", "updates")
	writeFile(t, filepath.Join(updates, "animecaos-updater-111.exe"), "old helper", old)
	writeFile(t, filepath.Join(updates, "update-111.part"), "abandoned", old)
	writeFile(t, filepath.Join(updates, "AnimeCaos-3.0.6-windows-amd64.zip"), "installed", fresh)
	writeFile(t, filepath.Join(updates, "AnimeCaos-3.1.0-windows-amd64.zip"), "current", fresh)
	removed = append(removed,
		filepath.Join(updates, "animecaos-updater-111.exe"),
		filepath.Join(updates, "update-111.part"),
		filepath.Join(updates, "AnimeCaos-3.0.6-windows-amd64.zip"),
		filepath.Join(updates, "AnimeCaos-3.1.0-windows-amd64.zip"),
	)
	writeFile(t, filepath.Join(updates, "animecaos-updater-222.exe"), "helper of an update in progress", fresh)
	writeFile(t, filepath.Join(updates, "update-222.part"), "download in progress", fresh)
	writeFile(t, filepath.Join(updates, "AnimeCaos-3.2.0-windows-amd64.zip"), "not installed yet", old)
	writeFile(t, filepath.Join(updates, "updater-error.log"), "diagnostics", old)
	kept = append(kept,
		filepath.Join(updates, "animecaos-updater-222.exe"),
		filepath.Join(updates, "update-222.part"),
		filepath.Join(updates, "AnimeCaos-3.2.0-windows-amd64.zip"),
		filepath.Join(updates, "updater-error.log"),
		target,
	)

	removeUpdateLeftovers(target, updates, "3.1.0", now)

	for _, path := range removed {
		if exists(path) {
			t.Errorf("%s was kept", path)
		}
	}
	for _, path := range kept {
		if !exists(path) {
			t.Errorf("%s was removed", path)
		}
	}
}

func TestRemoveUpdateLeftoversDeletesTheWebView2RuntimeOfOlderPackages(t *testing.T) {
	now := time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC)
	old := now.Add(-48 * time.Hour)
	root := t.TempDir()
	// A setup over v3.1.x, or the portable ZIP extracted over it, keeps the
	// Fixed Version runtime that the package no longer carries.
	target := filepath.Join(root, "AnimeCaos")
	writeFile(t, filepath.Join(target, "AnimeCaos.exe"), "current", old)
	writeFile(t, filepath.Join(target, "bin", "mpv.exe"), "player", old)
	writeFile(t, filepath.Join(target, "bin", "webview2", "msedgewebview2.exe"), "fixed runtime", old)
	writeFile(t, filepath.Join(target, "bin", "webview2", "msedge.dll"), "fixed runtime", old)

	removeUpdateLeftovers(target, filepath.Join(root, "updates"), "3.2.0", now)

	if exists(filepath.Join(target, "bin", "webview2")) {
		t.Error("the WebView2 runtime of the older package was kept")
	}
	for _, path := range []string{filepath.Join(target, "AnimeCaos.exe"), filepath.Join(target, "bin", "mpv.exe")} {
		if !exists(path) {
			t.Errorf("%s was removed", path)
		}
	}

	// Without the runtime's executable, bin/webview2 is not the folder the
	// older packages shipped.
	other := filepath.Join(root, "Outra")
	writeFile(t, filepath.Join(other, "AnimeCaos.exe"), "current", old)
	writeFile(t, filepath.Join(other, "bin", "webview2", "notes.txt"), "user file", old)

	removeUpdateLeftovers(other, filepath.Join(root, "updates"), "3.2.0", now)

	if !exists(filepath.Join(other, "bin", "webview2", "notes.txt")) {
		t.Error("a bin/webview2 folder without the runtime was removed")
	}
}

func TestRemoveUpdateLeftoversHandlesAppImageBackups(t *testing.T) {
	now := time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC)
	old := now.Add(-48 * time.Hour)
	root := t.TempDir()
	target := filepath.Join(root, "AnimeCaos.AppImage")
	writeFile(t, target, "\x7fELF-current", old)
	backup := target + ".previous-20261206-014122"
	writeFile(t, backup, "\x7fELF-previous", old)
	notOurs := target + ".previous-20261205-101010"
	writeFile(t, notOurs, "not an executable", old)
	folder := target + ".failed"
	writeFile(t, filepath.Join(folder, "AnimeCaos.exe"), "a folder, while the target is a file", old)

	removeUpdateLeftovers(target, filepath.Join(root, "updates"), "3.1.0", now)

	if exists(backup) {
		t.Error("previous AppImage was kept")
	}
	for _, path := range []string{target, notOurs, folder} {
		if !exists(path) {
			t.Errorf("%s was removed", path)
		}
	}
}

func TestPruneImageCacheRemovesLeastRecentlyUsedFirst(t *testing.T) {
	now := time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC)
	dir := t.TempDir()
	block := strings.Repeat("x", 100)
	for i, name := range []string{"oldest", "older", "recent", "newest"} {
		writeFile(t, filepath.Join(dir, name), block, now.Add(time.Duration(i-4)*time.Hour))
	}
	writeFile(t, filepath.Join(dir, "image-1.part"), "abandoned", now.Add(-2*time.Hour))
	writeFile(t, filepath.Join(dir, "image-2.part"), "being written", now.Add(-time.Minute))

	pruneImageCache(dir, 300, 200, now)

	for name, want := range map[string]bool{"oldest": false, "older": false, "recent": true, "newest": true, "image-1.part": false, "image-2.part": true} {
		if got := exists(filepath.Join(dir, name)); got != want {
			t.Errorf("%s exists=%v, want %v", name, got, want)
		}
	}

	// Under the cap nothing is removed.
	pruneImageCache(dir, 300, 200, now)
	if !exists(filepath.Join(dir, "recent")) || !exists(filepath.Join(dir, "newest")) {
		t.Fatal("a cache under the cap lost files")
	}
}

// Pruning removes the least recently used images, so reading one from the
// cache must count as a use.
func TestImageCacheHitRefreshesUseTime(t *testing.T) {
	s, err := New(context.Background(), t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	source := "https://images.example.invalid/cover.png"
	sum := sha256.Sum256([]byte(source))
	file := filepath.Join(s.db.Dir, "images", hex.EncodeToString(sum[:]))
	weekAgo := time.Now().Add(-7 * 24 * time.Hour)
	writeFile(t, file, string(onePixelPNG), weekAgo)

	value, err := s.Image(source)
	if err != nil || !strings.HasPrefix(value, "data:image/png;base64,") {
		t.Fatalf("cached image = %.40q, err=%v", value, err)
	}
	info, err := os.Stat(file)
	if err != nil {
		t.Fatal(err)
	}
	if !info.ModTime().After(weekAgo.Add(time.Hour)) {
		t.Fatalf("cache hit kept the use time at %v", info.ModTime())
	}
}
