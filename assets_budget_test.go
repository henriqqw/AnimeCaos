package main

import (
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// Vite copies frontend/public into frontend/dist, which main.go embeds in the
// executable: every file there ships to every user and is decoded by the
// WebView. Master art lives in assets/, outside the package; frontend/public
// keeps only derivatives sized for display.
const (
	maxPublicImageBytes = 256 << 10
	maxPublicVideoBytes = 3 << 20
	maxPublicTotalBytes = 4 << 20
)

var publicAssetReference = regexp.MustCompile(`"(/[A-Za-z0-9/_.-]+\.(?:webp|png|jpg|jpeg|gif|webm|mp4|svg|ico))"`)

func TestFrontendPublicShipsOnlyReferencedLightAssets(t *testing.T) {
	referenced := referencedPublicAssets(t)
	var total int64
	err := filepath.WalkDir(filepath.Join("frontend", "public"), func(file string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(filepath.Join("frontend", "public"), file)
		if err != nil {
			return err
		}
		url := "/" + filepath.ToSlash(rel)
		total += info.Size()
		if !referenced[url] {
			t.Errorf("%s is not referenced by the interface; move it to assets/ or remove it", url)
		}
		limit := int64(maxPublicImageBytes)
		if ext := path.Ext(url); ext == ".webm" || ext == ".mp4" {
			limit = maxPublicVideoBytes
		}
		if info.Size() > limit {
			t.Errorf("%s has %d KiB, above the %d KiB budget", url, info.Size()>>10, limit>>10)
		}
		delete(referenced, url)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	for url := range referenced {
		t.Errorf("the interface references %s, which is missing from frontend/public", url)
	}
	if total > maxPublicTotalBytes {
		t.Errorf("frontend/public has %d KiB, above the %d KiB budget", total>>10, maxPublicTotalBytes>>10)
	}
}

// referencedPublicAssets collects the quoted root paths used by the interface
// sources (tests excluded, so a test cannot keep a dead asset alive).
func referencedPublicAssets(t *testing.T) map[string]bool {
	t.Helper()
	sources := []string{filepath.Join("frontend", "index.html")}
	entries, err := os.ReadDir(filepath.Join("frontend", "src"))
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || strings.Contains(name, ".test.") {
			continue
		}
		if ext := filepath.Ext(name); ext == ".ts" || ext == ".tsx" || ext == ".css" {
			sources = append(sources, filepath.Join("frontend", "src", name))
		}
	}
	referenced := map[string]bool{}
	for _, source := range sources {
		data, err := os.ReadFile(source)
		if err != nil {
			t.Fatal(err)
		}
		for _, match := range publicAssetReference.FindAllStringSubmatch(string(data), -1) {
			referenced[match[1]] = true
		}
	}
	return referenced
}
