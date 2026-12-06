package providers

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

// TestMain turns the test binary into a stand-in for GeckoDriver and Firefox.
// The fake driver starts a child, records its PID and never answers WebDriver,
// so the session always runs into its deadline with a browser still alive.
func TestMain(m *testing.M) {
	switch {
	case os.Getenv("ANIMECAOS_FAKE_FIREFOX") != "":
		time.Sleep(time.Minute)
		os.Exit(0)
	case os.Getenv("ANIMECAOS_FAKE_GECKODRIVER") != "":
		child := exec.Command(os.Args[0])
		child.Env = append(os.Environ(), "ANIMECAOS_FAKE_FIREFOX=1")
		if err := child.Start(); err != nil {
			os.Exit(2)
		}
		_ = os.WriteFile(os.Getenv("ANIMECAOS_FAKE_PID_FILE"), []byte(strconv.Itoa(child.Process.Pid)), 0600)
		time.Sleep(time.Minute)
		os.Exit(0)
	}
	os.Exit(m.Run())
}

// A browser left behind by a timed-out lookup keeps a whole Firefox in memory;
// a few searches stack them up until the machine swaps.
func TestSeleniumDeadlineStopsTheWholeBrowserTree(t *testing.T) {
	pidFile := filepath.Join(t.TempDir(), "firefox.pid")
	t.Setenv("ANIMECAOS_FAKE_GECKODRIVER", "1")
	t.Setenv("ANIMECAOS_FAKE_PID_FILE", pidFile)
	t.Setenv("ANIMECAOS_FIREFOX_PATH", os.Args[0])

	ctx, cancel := context.WithTimeout(context.Background(), 1500*time.Millisecond)
	defer cancel()
	if _, err := startSeleniumSession(ctx, "http://127.0.0.1:1/player", os.Args[0], nil); err == nil {
		t.Fatal("session started against a driver that never answers")
	}

	var pid int
	for wait := time.Now().Add(3 * time.Second); pid == 0; {
		if data, err := os.ReadFile(pidFile); err == nil {
			pid, _ = strconv.Atoi(strings.TrimSpace(string(data)))
		}
		if pid == 0 && time.Now().After(wait) {
			t.Fatal("fake GeckoDriver never started its browser")
		}
		time.Sleep(20 * time.Millisecond)
	}
	for deadline := time.Now().Add(5 * time.Second); processAlive(pid); {
		if time.Now().After(deadline) {
			killProcess(pid)
			t.Fatalf("browser process %d survived the session deadline", pid)
		}
		time.Sleep(50 * time.Millisecond)
	}
}

func TestBrowserSessionsRunOneAtATime(t *testing.T) {
	release, err := acquireBrowser(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	waiting, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	if second, err := acquireBrowser(waiting); err == nil {
		second()
		t.Fatal("a second browser session started while the first was open")
	}
	release()
	again, err := acquireBrowser(context.Background())
	if err != nil {
		t.Fatalf("browser slot was not released: %v", err)
	}
	again()
}
