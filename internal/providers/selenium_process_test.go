package providers

import (
	"context"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

// TestMain turns the test binary into a stand-in for GeckoDriver and Firefox.
// ANIMECAOS_FAKE_GECKODRIVER starts a child, records its PID and never answers
// WebDriver, so the session always runs into its deadline with a browser still
// alive. ANIMECAOS_FAKE_WEBDRIVER answers the calls that open a session.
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
	case os.Getenv("ANIMECAOS_FAKE_WEBDRIVER") != "":
		serveFakeWebDriver(os.Args[1:])
		os.Exit(0)
	}
	os.Exit(m.Run())
}

// serveFakeWebDriver listens on the --port that startSeleniumSession passes to
// GeckoDriver and accepts every call, without starting a browser.
func serveFakeWebDriver(args []string) {
	port := ""
	for i, arg := range args {
		if arg == "--port" && i+1 < len(args) {
			port = args[i+1]
		}
	}
	_ = http.ListenAndServe("127.0.0.1:"+port, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Method == http.MethodPost && r.URL.Path == "/session" {
			io.WriteString(w, `{"value":{"sessionId":"fake","capabilities":{}}}`)
			return
		}
		io.WriteString(w, `{"value":null}`)
	}))
}

// The caller owns the browser deadline: renderedPlayerURLs gives the app 12 s,
// and the release smoke test gives the bundled Firefox on a cold CI runner more.
// A second 12 s inside the session cut that smoke test short.
func TestSeleniumSessionKeepsTheCallerDeadline(t *testing.T) {
	t.Setenv("ANIMECAOS_FAKE_WEBDRIVER", "1")
	t.Setenv("ANIMECAOS_FIREFOX_PATH", os.Args[0])
	want := time.Now().Add(time.Hour)
	ctx, cancel := context.WithDeadline(context.Background(), want)
	defer cancel()

	session, err := startSeleniumSession(ctx, "http://127.0.0.1:1/player", os.Args[0], nil)
	if err != nil {
		t.Fatal(err)
	}
	defer session.close()
	if got, ok := session.ctx.Deadline(); !ok || !got.Equal(want) {
		t.Fatalf("session deadline = %v, want the caller's %v", got, want)
	}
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

// With the session keeping the caller's deadline, renderedPlayerURLs is what
// stops the app's browser: a player that never loads must not hold Firefox for
// the rest of the caller's time.
func TestRenderedPlayerURLsStopsTheBrowserAtTheAppBudget(t *testing.T) {
	t.Setenv("ANIMECAOS_FAKE_GECKODRIVER", "1")
	t.Setenv("ANIMECAOS_FAKE_PID_FILE", filepath.Join(t.TempDir(), "firefox.pid"))
	t.Setenv("ANIMECAOS_FIREFOX_PATH", os.Args[0])
	t.Setenv("ANIMECAOS_GECKODRIVER_PATH", os.Args[0])
	previous := renderedPlayerTimeout
	renderedPlayerTimeout = 500 * time.Millisecond
	t.Cleanup(func() { renderedPlayerTimeout = previous })
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	started := time.Now()
	if _, err := renderedPlayerURLs(ctx, "http://127.0.0.1:1/player"); err == nil {
		t.Fatal("lookup succeeded against a driver that never answers")
	}
	if elapsed := time.Since(started); elapsed > 5*time.Second {
		t.Fatalf("browser lookup took %s with an app budget of %s", elapsed, renderedPlayerTimeout)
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
