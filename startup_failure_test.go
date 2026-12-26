package main

import (
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/henriqqw/animecaos/internal/platform"
)

// replaceErrorBox records the messages that reportStartupFailure would show.
func replaceErrorBox(t *testing.T) *[]string {
	t.Helper()
	var shown []string
	original := showStartupError
	t.Cleanup(func() { showStartupError = original })
	showStartupError = func(_, message string) { shown = append(shown, message) }
	return &shown
}

// The desktop app has no console: a failure while opening the data folder
// used to leave nothing on screen or on disk.
func TestStartupFailureIsRecordedAndShown(t *testing.T) {
	t.Setenv("ANIMECAOS_DATA_DIR", t.TempDir())
	shown := replaceErrorBox(t)

	reportStartupFailure(errors.New("banco de dados de uma versão mais nova"), false, time.Second)
	if got, err := os.ReadFile(platform.StartupErrorPath()); err != nil || string(got) != "banco de dados de uma versão mais nova" {
		t.Fatalf("startup-error.log = %q, err=%v", got, err)
	}
	if len(*shown) != 1 || !strings.Contains((*shown)[0], "banco de dados de uma versão mais nova") || !strings.Contains((*shown)[0], platform.StartupErrorPath()) {
		t.Fatalf("error box = %q", *shown)
	}
}

// The helper restores the previous version when the new one exits within
// three seconds. A message box would keep it alive past that window, so it
// waits until the window has passed.
func TestStartupFailureOpenedByTheUpdaterSkipsTheBoxOnlyInsideItsWindow(t *testing.T) {
	t.Setenv("ANIMECAOS_DATA_DIR", t.TempDir())
	shown := replaceErrorBox(t)

	reportStartupFailure(errors.New("WebView2 ausente"), true, time.Second)
	if len(*shown) != 0 {
		t.Fatalf("showed %q while the helper still waits for the exit", *shown)
	}
	if got, err := os.ReadFile(platform.StartupErrorPath()); err != nil || string(got) != "WebView2 ausente" {
		t.Fatalf("startup-error.log = %q, err=%v; the helper reads it to explain the failure", got, err)
	}
	reportStartupFailure(errors.New("WebView2 ausente"), true, 5*time.Second)
	if len(*shown) != 1 {
		t.Fatalf("error box after the helper kept this version = %q", *shown)
	}
}

func TestLaunchedByUpdaterClearsTheMark(t *testing.T) {
	t.Setenv(platform.LaunchedByUpdaterEnv, "1")
	if !launchedByUpdater() {
		t.Fatal("the mark set by the helper was not seen")
	}
	if _, set := os.LookupEnv(platform.LaunchedByUpdaterEnv); set {
		t.Fatal("a restart or the next helper would inherit the mark")
	}
	if launchedByUpdater() {
		t.Fatal("a process without the mark counts as opened by the helper")
	}
}
