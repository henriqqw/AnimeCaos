package integrations

import (
	"encoding/json"
	"net"
	"os"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestDiscordActivityPingClearAndReconnect(t *testing.T) {
	type event struct {
		op   uint32
		data []byte
	}
	events := make(chan event, 32)
	var connections atomic.Int32
	d := &Discord{minInterval: time.Millisecond}
	d.dial = func() (net.Conn, error) {
		client, server := net.Pipe()
		connections.Add(1)
		go func() {
			defer server.Close()
			if op, _, err := discordFrame(server); err != nil || op != 0 {
				return
			}
			writer := &Discord{}
			if writer.write(server, 1, map[string]any{"evt": "READY"}) != nil {
				return
			}
			pinged := false
			for {
				op, b, err := discordFrame(server)
				if err != nil {
					return
				}
				events <- event{op, b}
				if !pinged {
					pinged = true
					if writer.write(server, 3, map[string]int{"ping": 42}) != nil {
						return
					}
				}
			}
		}()
		return client, nil
	}
	d.Update("Anime", 3)
	d.Configure(true)
	defer d.Close()
	wait := func(predicate func(event) bool) {
		t.Helper()
		deadline := time.NewTimer(3 * time.Second)
		defer deadline.Stop()
		for {
			select {
			case ev := <-events:
				if predicate(ev) {
					return
				}
			case <-deadline.C:
				t.Fatal("missing Discord event")
			}
		}
	}
	wait(func(e event) bool { return e.op == 4 && string(e.data) == `{"ping":42}` })
	if !d.Connected() {
		t.Fatal("not connected")
	}
	d.Update("", 0)
	wait(func(e event) bool {
		var payload struct {
			Args struct {
				Activity json.RawMessage `json:"activity"`
			} `json:"args"`
		}
		return e.op == 1 && json.Unmarshal(e.data, &payload) == nil && string(payload.Args.Activity) == "null"
	})
	d.mu.Lock()
	c := d.conn
	d.mu.Unlock()
	d.drop(c)
	d.Update("Another", 4)
	wait(func(e event) bool { return e.op == 4 })
	if connections.Load() != 2 {
		t.Fatal("did not reconnect")
	}
	d.Configure(false)
	if d.Connected() {
		t.Fatal("connection remained after disable")
	}
}

func TestDiscordPresenceShowsAnimeEpisodePauseAndElapsedTime(t *testing.T) {
	activities := make(chan []byte, 8)
	d := &Discord{minInterval: time.Millisecond}
	d.dial = func() (net.Conn, error) {
		client, server := net.Pipe()
		go func() {
			defer server.Close()
			if op, _, err := discordFrame(server); err != nil || op != 0 {
				return
			}
			writer := &Discord{}
			if writer.write(server, 1, map[string]any{"evt": "READY"}) != nil {
				return
			}
			for {
				op, payload, err := discordFrame(server)
				if err != nil {
					return
				}
				if op == 1 {
					activities <- payload
				}
			}
		}()
		return client, nil
	}
	d.UpdatePlayback(DiscordPlayback{Title: "Hunter x Hunter", Season: 2, Episode: 4, EpisodeTitle: "Esperança", Position: 75, Playing: true})
	d.Configure(true)
	defer d.Close()

	read := func() map[string]any {
		t.Helper()
		select {
		case raw := <-activities:
			var payload map[string]any
			if err := json.Unmarshal(raw, &payload); err != nil {
				t.Fatal(err)
			}
			return payload
		case <-time.After(3 * time.Second):
			t.Fatal("Discord activity update was not sent")
			return nil
		}
	}
	activity := func(payload map[string]any) map[string]any {
		t.Helper()
		args, _ := payload["args"].(map[string]any)
		activity, _ := args["activity"].(map[string]any)
		if activity == nil {
			t.Fatalf("missing activity in payload: %+v", payload)
		}
		return activity
	}
	first := activity(read())
	if first["details"] != "Hunter x Hunter" || first["state"] != "T2 · Ep. 4 · Esperança" || first["assets"].(map[string]any)["large_text"] != "AnimeCaos" {
		t.Fatalf("unexpected Discord activity: %+v", first)
	}
	timestamps, ok := first["timestamps"].(map[string]any)
	if !ok || timestamps["start"] == nil {
		t.Fatalf("elapsed-time timestamp missing from activity: %+v", first)
	}
	if got := int64(timestamps["start"].(float64)); got > time.Now().Unix()-70 || got < time.Now().Unix()-80 {
		t.Fatalf("timestamp does not reflect the MPV position: start=%d", got)
	}

	d.UpdatePlayback(DiscordPlayback{Title: "Hunter x Hunter", Season: 2, Episode: 4, EpisodeTitle: "Esperança", Position: 80, Playing: true, Paused: true})
	paused := activity(read())
	if paused["state"] != "Pausado · T2 · Ep. 4 · Esperança" || paused["timestamps"] != nil {
		t.Fatalf("paused Discord activity should freeze the timer: %+v", paused)
	}

	d.UpdatePlayback(DiscordPlayback{Title: "Hunter x Hunter", Season: 2, Episode: 4, EpisodeTitle: "Esperança", Position: 82, Playing: true})
	resumed := activity(read())
	if resumed["state"] != "T2 · Ep. 4 · Esperança" || resumed["timestamps"] == nil {
		t.Fatalf("resumed Discord activity did not restart its timer: %+v", resumed)
	}
}

// The presence shows the anime cover as the large picture and the app logo in
// the small circle, as music apps show the album and their own logo. Discord
// only loads https images; anything else keeps the logo as the large picture.
func TestDiscordAssetsShowTheCoverWithTheAppLogo(t *testing.T) {
	cover := "https://s4.anilist.co/file/anilistcdn/media/anime/cover/large/bx154587-qQTzQnEJJ3oB.jpg"
	got := discordAssets("Sousou no Frieren", cover)
	want := map[string]string{"large_image": cover, "large_text": "Sousou no Frieren", "small_image": discordLogo, "small_text": "AnimeCaos"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("assets = %v; want %v", got, want)
	}
	logo := map[string]string{"large_image": discordLogo, "large_text": "AnimeCaos"}
	for _, unusable := range []string{"", "http://example.com/cover.jpg", "data:image/jpeg;base64,AAAA", `D:\AnimeCaos\covers\frieren.jpg`, "https://example.com/" + strings.Repeat("a", 260) + ".jpg"} {
		if got := discordAssets("Sousou no Frieren", unusable); !reflect.DeepEqual(got, logo) {
			t.Errorf("assets for cover %.40q = %v; want the logo alone", unusable, got)
		}
	}
}

func TestDiscordPresenceSendsTheAnimeCover(t *testing.T) {
	activities := make(chan map[string]any, 8)
	d := &Discord{minInterval: time.Millisecond}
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
				var frame struct {
					Args struct {
						Activity map[string]any `json:"activity"`
					} `json:"args"`
				}
				if op == 1 && json.Unmarshal(payload, &frame) == nil && frame.Args.Activity != nil {
					activities <- frame.Args.Activity
				}
			}
		}()
		return client, nil
	}
	assets := func() map[string]any {
		t.Helper()
		select {
		case activity := <-activities:
			assets, _ := activity["assets"].(map[string]any)
			return assets
		case <-time.After(3 * time.Second):
			t.Fatal("Discord activity update was not sent")
			return nil
		}
	}
	first := "https://cdn.example.com/frieren.jpg"
	d.UpdatePlayback(DiscordPlayback{Title: "Sousou no Frieren", Season: 1, Episode: 1, Cover: first, Playing: true})
	d.Configure(true)
	defer d.Close()
	if got := assets(); got["large_image"] != first || got["small_image"] != discordLogo || got["large_text"] != "Sousou no Frieren" {
		t.Fatalf("assets = %v; want the cover with the app logo", got)
	}
	// The cover can arrive after playback starts (a title opened from history).
	second := "https://cdn.example.com/frieren-large.jpg"
	d.UpdatePlayback(DiscordPlayback{Title: "Sousou no Frieren", Season: 1, Episode: 1, Cover: second, Position: 1, Playing: true})
	if got := assets(); got["large_image"] != second {
		t.Fatalf("assets after the cover changed = %v; want %s", got, second)
	}
}

// The Discord app has no uploaded Rich Presence art (its asset list was empty
// on 07/12/2026), so the logo is a URL to the icon in this repository. Moving
// or deleting the file would leave the small circle empty.
func TestDiscordLogoPointsToTheRepositoryIcon(t *testing.T) {
	const prefix = "https://raw.githubusercontent.com/henriqqw/AnimeCaos/main/"
	if !strings.HasPrefix(discordLogo, prefix) {
		t.Fatalf("discordLogo = %q; want a file of the repository's main branch", discordLogo)
	}
	path := "../../" + strings.TrimPrefix(discordLogo, prefix)
	info, err := os.Stat(path)
	if err != nil || info.Size() == 0 {
		t.Fatalf("%s is missing from the repository: %v", path, err)
	}
}
