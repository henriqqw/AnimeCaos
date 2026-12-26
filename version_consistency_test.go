package main

import (
	"encoding/json"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/henriqqw/animecaos/internal/update"
)

// The release workflow injects the tag version into update.Version and the
// installer, and checks the tag against wails.json. Local builds, dev runs and
// installers built without an explicit version fall back to the defaults
// below; a stale default makes a build report an old version, which the
// updater would treat as outdated. Bump them together with wails.json.
func TestVersionDefaultsMatchWailsJSON(t *testing.T) {
	var wails struct {
		Info struct {
			ProductVersion string `json:"productVersion"`
		} `json:"info"`
	}
	readJSONFile(t, "wails.json", &wails)
	want := wails.Info.ProductVersion
	if want == "" {
		t.Fatal("wails.json has no info.productVersion")
	}
	var frontend struct {
		Version string `json:"version"`
	}
	readJSONFile(t, "frontend/package.json", &frontend)
	var lock struct {
		Version  string `json:"version"`
		Packages map[string]struct {
			Version string `json:"version"`
		} `json:"packages"`
	}
	readJSONFile(t, "frontend/package-lock.json", &lock)
	installer, err := os.ReadFile("deploy/go/windows.iss")
	if err != nil {
		t.Fatal(err)
	}
	installerVersion := ""
	if match := regexp.MustCompile(`#define AppVersion "([^"]+)"`).FindSubmatch(installer); match != nil {
		installerVersion = string(match[1])
	}
	for source, got := range map[string]string{
		"internal/update.Version":                  update.Version,
		"frontend/package.json version":            frontend.Version,
		"frontend/package-lock.json version":       lock.Version,
		`frontend/package-lock.json packages[""]`:  lock.Packages[""].Version,
		"deploy/go/windows.iss AppVersion default": installerVersion,
	} {
		if got != want {
			t.Errorf("%s = %q, want %q from wails.json", source, got, want)
		}
	}
}

// The "O que há de novo" dialog opens after an update with the entry of the
// installed version; a release without one would open nothing. Write the entry
// when bumping the version (CONTRIBUTING.md, release step 1).
func TestWhatsNewCoversTheCurrentVersion(t *testing.T) {
	var wails struct {
		Info struct {
			ProductVersion string `json:"productVersion"`
		} `json:"info"`
	}
	readJSONFile(t, "wails.json", &wails)
	base := strings.SplitN(wails.Info.ProductVersion, "-", 2)[0]
	content, err := os.ReadFile("frontend/src/whatsNew.ts")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(content), `version: "`+base+`"`) {
		t.Fatalf("frontend/src/whatsNew.ts has no entry for %s", base)
	}
}

func readJSONFile(t *testing.T, path string, out any) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, out); err != nil {
		t.Fatalf("%s: %v", path, err)
	}
}
