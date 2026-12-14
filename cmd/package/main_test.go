package main

import (
	"path/filepath"
	"slices"
	"testing"
)

func TestWailsBuildKeepsTheEvergreenDownloadStrategy(t *testing.T) {
	args := wailsBuildArgs("v2.16.0", "windows/amd64", "desktop,production", "-s -w", "AnimeCaos.exe")
	i := slices.Index(args, "-webview2")
	if i < 0 || i+1 >= len(args) || args[i+1] != "download" {
		t.Fatalf("wails build args = %q, want -webview2 download", args)
	}
	if !slices.Contains(args, "github.com/wailsapp/wails/v2/cmd/wails@v2.16.0") {
		t.Fatalf("wails build args = %q, want the Wails CLI pinned to the module version", args)
	}
}

func TestDistributionRejectsTheWebView2FixedVersion(t *testing.T) {
	for _, relative := range []string{
		filepath.Join("bin", "webview2", "msedgewebview2.exe"),
		filepath.Join("bin", "webview2", "version.txt"),
		filepath.Join("BIN", "WebView2", "msedge.dll"),
		filepath.Join("bin", "msedgewebview2.exe"),
		filepath.Join("Legacy", "main.py"),
		filepath.Join("bin", "yt-dlp.exe"),
	} {
		if !forbiddenInDistribution(relative) {
			t.Errorf("%s was accepted in the package", relative)
		}
	}
	for _, relative := range []string{
		"AnimeCaos.exe",
		filepath.Join("bin", "mpv.exe"),
		filepath.Join("bin", "firefox", "firefox.exe"),
		filepath.Join("licenses", "media", "browser-runtime-versions.txt"),
	} {
		if forbiddenInDistribution(relative) {
			t.Errorf("%s was rejected", relative)
		}
	}
}
