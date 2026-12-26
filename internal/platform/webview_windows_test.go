//go:build windows

package platform

import (
	"os"
	"path/filepath"
	"testing"
)

func TestWebViewOptionsIgnoreAFixedRuntimeNextToTheExecutable(t *testing.T) {
	appData := t.TempDir()
	t.Setenv("APPDATA", appData)
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	// What a setup over v3.1.x, or the portable ZIP extracted over it, leaves.
	bin := filepath.Join(filepath.Dir(executable), "bin")
	if _, err := os.Stat(bin); err == nil {
		t.Skipf("%s already exists next to the test binary", bin)
	}
	t.Cleanup(func() { _ = os.RemoveAll(bin) })
	if err := os.MkdirAll(filepath.Join(bin, "webview2"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(bin, "webview2", "msedgewebview2.exe"), []byte("fixed runtime"), 0644); err != nil {
		t.Fatal(err)
	}

	options, err := WebViewOptions()
	if err != nil {
		t.Fatal(err)
	}
	if options == nil || options.WebviewBrowserPath != "" {
		t.Fatalf("options = %+v, want the system's Evergreen Runtime (no WebviewBrowserPath)", options)
	}
	if want := filepath.Join(appData, filepath.Base(executable)); options.WebviewUserDataPath != want {
		t.Errorf("WebviewUserDataPath = %q, want %q", options.WebviewUserDataPath, want)
	}
	if options.Messages == nil || options.Messages.InstallationRequired != webViewMessages().InstallationRequired {
		t.Errorf("Messages = %+v, want the Portuguese dialogs", options.Messages)
	}
}

func TestKeepsWebViewProfileWhileAFileInItIsOpen(t *testing.T) {
	userData := filepath.Join(t.TempDir(), "AnimeCaos.exe")
	profile := writeWebViewProfile(t, userData, "155.0.4283.62")
	// A WebView2 process of the previous instance can still be closing.
	open, err := os.Open(filepath.Join(profile, "Default", "Local Storage", "leveldb", "000003.log"))
	if err != nil {
		t.Fatal(err)
	}
	defer open.Close()

	discarded, err := discardProfileFromNewerRuntime(userData, "154.0.4235.10")
	if err == nil || discarded {
		t.Fatalf("discarded=%v err=%v, want the rename refused while the profile is in use", discarded, err)
	}
	if _, err := os.Stat(filepath.Join(profile, "Last Version")); err != nil {
		t.Errorf("profile in use was changed: %v", err)
	}
}
