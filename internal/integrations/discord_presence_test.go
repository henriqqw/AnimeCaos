package integrations

import (
	"encoding/json"
	"net"
	"reflect"
	"testing"
	"time"
)

// Tests for the presence outside anime playback: the section of the app, the
// manga page being read, the site button and the send limit.

var siteButtons = []any{map[string]any{"label": "Conhecer o AnimeCaos", "url": "https://www.animecaos.xyz/"}}

// fakeDiscordServer answers the handshake and forwards each SET_ACTIVITY
// activity (nil for a cleared presence). reply, when set, answers each frame.
func fakeDiscordServer(d *Discord, reply func(server net.Conn, payload []byte)) <-chan map[string]any {
	activities := make(chan map[string]any, 16)
	d.dial = func() (net.Conn, error) {
		client, server := net.Pipe()
		go func() {
			defer server.Close()
			if op, _, err := discordFrame(server); err != nil || op != 0 {
				return
			}
			if (&Discord{}).write(server, 1, map[string]any{"evt": "READY"}) != nil {
				return
			}
			for {
				op, payload, err := discordFrame(server)
				if err != nil {
					return
				}
				if op != 1 {
					continue
				}
				var frame struct {
					Args struct {
						Activity map[string]any `json:"activity"`
					} `json:"args"`
				}
				if json.Unmarshal(payload, &frame) == nil {
					activities <- frame.Args.Activity
				}
				if reply != nil {
					reply(server, payload)
				}
			}
		}()
		return client, nil
	}
	return activities
}

func nextActivity(t *testing.T, activities <-chan map[string]any) map[string]any {
	t.Helper()
	select {
	case activity := <-activities:
		return activity
	case <-time.After(3 * time.Second):
		t.Fatal("Discord activity update was not sent")
		return nil
	}
}

// asJSON turns a value into what Discord receives, so it compares with the
// activities read from the fake server.
func asJSON(t *testing.T, value any) any {
	t.Helper()
	b, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	var out any
	if err := json.Unmarshal(b, &out); err != nil {
		t.Fatal(err)
	}
	return out
}

// startOf reads timestamps.start from an activity built by Activity() or read
// back from the fake server (where JSON turned it into a float); 0 if absent.
func startOf(activity map[string]any) int64 {
	switch timestamps := activity["timestamps"].(type) {
	case map[string]int64:
		return timestamps["start"]
	case map[string]any:
		if start, ok := timestamps["start"].(float64); ok {
			return int64(start)
		}
	}
	return 0
}

// Outside a player, the presence names the open section with the app logo as
// the only picture, and keeps counting from when the person started browsing.
func TestDiscordShowsTheOpenSectionWithTheLogo(t *testing.T) {
	d := &Discord{minInterval: time.Millisecond}
	activities := fakeDiscordServer(d, nil)
	d.UpdateSection("manga")
	d.Configure(true)
	defer d.Close()

	first := nextActivity(t, activities)
	wantAssets := map[string]any{"large_image": discordLogo, "large_text": "AnimeCaos"}
	if first["details"] != "Explorando mangás" || first["state"] != nil || !reflect.DeepEqual(first["assets"], wantAssets) {
		t.Fatalf("section activity = %+v; want \"Explorando mangás\" with the logo alone", first)
	}
	if !reflect.DeepEqual(first["buttons"], siteButtons) {
		t.Fatalf("buttons = %+v; want the site button", first["buttons"])
	}
	if startOf(first) == 0 {
		t.Fatalf("section activity has no elapsed time: %+v", first)
	}

	d.UpdateSection("downloads")
	second := nextActivity(t, activities)
	if second["details"] != "Nos downloads" || startOf(second) != startOf(first) {
		t.Fatalf("after changing section = %+v; want \"Nos downloads\" with the same start", second)
	}
	d.UpdateSection("rota-desconhecida")
	if third := nextActivity(t, activities); third["details"] != "Navegando no AnimeCaos" {
		t.Fatalf("unknown route = %+v; want the generic phrase", third)
	}
}

func TestDiscordSectionPhrases(t *testing.T) {
	want := map[string]string{
		"home": "Na tela inicial", "search": "Pesquisando animes", "detail": "Escolhendo um anime",
		"list": "Na Minha Lista", "history": "No histórico", "downloads": "Nos downloads",
		"manga": "Explorando mangás", "chapters": "Escolhendo um capítulo", "reader": "Lendo mangá",
		"accounts": "Nas contas", "settings": "Nas configurações", "logs": "No diagnóstico",
	}
	for route, phrase := range want {
		d := &Discord{}
		d.UpdateSection(route)
		if got := d.Activity()["details"]; got != phrase {
			t.Errorf("route %q shows %v; want %q", route, got, phrase)
		}
	}
}

// Reading shows the manga like playback shows the anime: title, chapter and
// page, the cover with the logo in the small circle, and the time since the
// manga was opened, which turning pages does not reset.
func TestDiscordShowsTheMangaPage(t *testing.T) {
	d := &Discord{minInterval: time.Millisecond}
	activities := fakeDiscordServer(d, nil)
	cover := "https://uploads.mangadex.org/covers/a1c7c817-4e59-43b7-9365-09675a149a6f/cover.jpg.256.jpg"
	d.UpdateSection("reader")
	d.UpdateReading(DiscordReading{Title: "Dandadan", Chapter: "Cap. 12", Cover: cover, Page: 4, Pages: 20})
	d.Configure(true)
	defer d.Close()

	first := nextActivity(t, activities)
	wantAssets := map[string]any{"large_image": cover, "large_text": "Dandadan", "small_image": discordLogo, "small_text": "AnimeCaos"}
	if first["details"] != "Dandadan" || first["state"] != "Cap. 12 · Página 5 de 20" || !reflect.DeepEqual(first["assets"], wantAssets) {
		t.Fatalf("reading activity = %+v", first)
	}
	if !reflect.DeepEqual(first["buttons"], siteButtons) || startOf(first) == 0 {
		t.Fatalf("reading activity lacks the site button or the elapsed time: %+v", first)
	}
	d.UpdateReading(DiscordReading{Title: "Dandadan", Chapter: "Cap. 13", Cover: cover, Page: 0, Pages: 18})
	second := nextActivity(t, activities)
	if second["state"] != "Cap. 13 · Página 1 de 18" || startOf(second) != startOf(first) {
		t.Fatalf("next chapter = %+v; want the new page with the same start", second)
	}
}

func TestDiscordReadingState(t *testing.T) {
	for _, tc := range []struct {
		chapter     string
		page, pages int
		want        string
	}{
		{"Cap. 12", 4, 20, "Cap. 12 · Página 5 de 20"},
		{"Cap. 12", 4, 0, "Cap. 12 · Página 5"},
		{"", 0, 3, "Página 1 de 3"},
		{"  ", -2, 3, "Página 1 de 3"},
	} {
		if got := discordReadingState(tc.chapter, tc.page, tc.pages); got != tc.want {
			t.Errorf("discordReadingState(%q, %d, %d) = %q; want %q", tc.chapter, tc.page, tc.pages, got, tc.want)
		}
	}
}

// Wails runs each call on its own goroutine and a page reload skips React's
// cleanup, so the reader cannot be trusted to end the reading itself: leaving
// the reader route ends it, and a page that arrives outside the reader is
// ignored.
func TestDiscordReadingOnlyWhileTheReaderIsOpen(t *testing.T) {
	d := &Discord{}
	page := DiscordReading{Title: "Dandadan", Chapter: "Cap. 12", Page: 1, Pages: 20}
	d.UpdateSection("manga")
	d.UpdateReading(page)
	if got := d.Activity()["details"]; got != "Explorando mangás" {
		t.Fatalf("page outside the reader shows %v; want the section", got)
	}
	d.UpdateSection("reader")
	d.UpdateReading(page)
	if got := d.Activity()["details"]; got != "Dandadan" {
		t.Fatalf("page in the reader shows %v; want the manga", got)
	}
	d.UpdateSection("chapters")
	if got := d.Activity()["details"]; got != "Escolhendo um capítulo" {
		t.Fatalf("after leaving the reader the presence shows %v; want the section", got)
	}
	d.UpdateReading(page)
	if got := d.Activity()["details"]; got != "Escolhendo um capítulo" {
		t.Fatalf("a late page brought the reading back: %v", got)
	}
}

// Watching wins over reading, which wins over browsing. Coming back from a
// player starts the browsing time again.
func TestDiscordStatePriority(t *testing.T) {
	now := time.Unix(1_800_000_000, 0)
	d := &Discord{now: func() time.Time { return now }}
	d.UpdateSection("reader")
	d.UpdateReading(DiscordReading{Title: "Dandadan", Chapter: "Cap. 12", Page: 1, Pages: 20})
	d.UpdatePlayback(DiscordPlayback{Title: "Frieren", Season: 1, Episode: 3, Playing: true})
	if got := d.Activity(); got["details"] != "Frieren" || !reflect.DeepEqual(asJSON(t, got["buttons"]), siteButtons) {
		t.Fatalf("while watching the presence shows %+v; want the anime with the site button", got)
	}
	d.Update("", 0)
	if got := d.Activity()["details"]; got != "Dandadan" {
		t.Fatalf("after the player closed the presence shows %v; want the manga", got)
	}

	d.UpdateSection("home")
	browsing := d.Activity()
	if browsing["details"] != "Na tela inicial" || startOf(browsing) != now.Unix() {
		t.Fatalf("browsing = %+v; want the home phrase starting now", browsing)
	}
	now = now.Add(10 * time.Minute)
	d.UpdatePlayback(DiscordPlayback{Title: "Frieren", Season: 1, Episode: 4, Playing: true})
	now = now.Add(25 * time.Minute)
	d.Update("", 0)
	if got := startOf(d.Activity()); got != now.Unix() {
		t.Fatalf("browsing after the player starts at %v; want %d", got, now.Unix())
	}

	d.UpdateSection("")
	if got := d.Activity(); got != nil {
		t.Fatalf("with no section and nothing playing the presence is %+v; want none", got)
	}
}

// Page turns can come faster than Discord accepts (5 updates in 20 s). Updates
// inside the interval are merged, and the one sent carries the newest state.
func TestDiscordMergesUpdatesInsideTheInterval(t *testing.T) {
	const interval = 400 * time.Millisecond
	d := &Discord{minInterval: interval}
	activities := fakeDiscordServer(d, nil)
	d.UpdateSection("reader")
	d.Configure(true)
	defer d.Close()

	nextActivity(t, activities)
	sent := time.Now()
	for page := 1; page <= 3; page++ {
		d.UpdateReading(DiscordReading{Title: "Dandadan", Chapter: "Cap. 12", Page: page, Pages: 20})
	}
	merged := nextActivity(t, activities)
	if elapsed := time.Since(sent); elapsed < interval-50*time.Millisecond {
		t.Fatalf("second update after %v; want it held for the %v interval", elapsed, interval)
	}
	if merged["state"] != "Cap. 12 · Página 4 de 20" {
		t.Fatalf("merged update = %+v; want the last page", merged)
	}
	select {
	case extra := <-activities:
		t.Fatalf("an extra update was sent: %+v", extra)
	case <-time.After(interval + 200*time.Millisecond):
	}
}

// Discord answers an activity it rejects with an ERROR event and drops the
// presence. The message is kept for the Diagnostics screen.
func TestDiscordKeepsTheErrorDiscordReturns(t *testing.T) {
	d := &Discord{minInterval: time.Millisecond}
	answered := make(chan struct{}, 4)
	activities := fakeDiscordServer(d, func(server net.Conn, payload []byte) {
		var frame struct {
			Nonce string `json:"nonce"`
		}
		json.Unmarshal(payload, &frame)
		(&Discord{}).write(server, 1, map[string]any{"cmd": "SET_ACTIVITY", "evt": "ERROR", "nonce": frame.Nonce, "data": map[string]any{"code": 4000, "message": "child \"activity\" fails because [\"buttons\" is not allowed]"}})
		answered <- struct{}{}
	})
	d.UpdateSection("home")
	d.Configure(true)
	defer d.Close()
	nextActivity(t, activities)
	select {
	case <-answered:
	case <-time.After(3 * time.Second):
		t.Fatal("fake Discord did not answer")
	}
	deadline := time.Now().Add(2 * time.Second)
	for d.LastError() == "" && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if got := d.LastError(); got != "child \"activity\" fails because [\"buttons\" is not allowed]" {
		t.Fatalf("LastError() = %q", got)
	}
}
