package integrations

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net"
	"net/url"
	"os"
	"reflect"
	"strings"
	"sync"
	"time"
)

type Discord struct {
	configMu       sync.Mutex
	mu             sync.Mutex
	writeMu        sync.Mutex
	conn           net.Conn
	enabled        bool
	title          string
	season         int
	episode        float64
	epTitle        string
	cover          string
	started        int64
	paused         bool
	lastPosition   float64
	lastPositionAt time.Time
	// section is the frontend route on screen; reading is the manga page open
	// in the reader. Watching wins over reading, which wins over browsing.
	section      string
	reading      DiscordReading
	readingStart int64
	browsing     bool
	browseStart  int64
	lastError    string
	wake         chan struct{}
	cancel       context.CancelFunc
	done         chan struct{}
	dial         func() (net.Conn, error)
	// minInterval is the shortest time between two SET_ACTIVITY frames (zero
	// means discordUpdateInterval); now is the clock. Both exist for tests.
	minInterval time.Duration
	now         func() time.Time
}

func (d *Discord) Configure(enabled bool) {
	d.configMu.Lock()
	defer d.configMu.Unlock()
	d.mu.Lock()
	if d.enabled == enabled {
		d.mu.Unlock()
		return
	}
	d.enabled = enabled
	if !enabled {
		d.cancel()
		if d.conn != nil {
			d.conn.Close()
			d.conn = nil
		}
		done := d.done
		d.mu.Unlock()
		<-done
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	d.cancel = cancel
	d.wake = make(chan struct{}, 1)
	d.done = make(chan struct{})
	wake, done := d.wake, d.done
	d.mu.Unlock()
	go d.loop(ctx, wake, done)
}
func (d *Discord) Close()          { d.Configure(false) }
func (d *Discord) Connected() bool { d.mu.Lock(); defer d.mu.Unlock(); return d.conn != nil }

// LastError is the message of the last activity Discord rejected, empty after
// an accepted one. Discord drops a rejected presence without any other sign.
func (d *Discord) LastError() string { d.mu.Lock(); defer d.mu.Unlock(); return d.lastError }

// Update changes desired state; network activity runs independently of playback.
func (d *Discord) Update(title string, episode float64) error {
	d.UpdatePlayback(DiscordPlayback{Title: title, Episode: episode, Playing: title != ""})
	return nil
}

type DiscordPlayback struct {
	Title        string
	Season       int
	Episode      float64
	EpisodeTitle string
	Position     float64
	Playing      bool
	Paused       bool
	// Cover is the anime cover URL. Discord shows it as the large picture,
	// with the app logo in the small circle.
	Cover string
}

// DiscordReading is the manga page open in the reader.
type DiscordReading struct {
	Title   string
	Chapter string
	Cover   string
	Page    int // 0-based, as in domain.MangaProgress
	Pages   int
}

// discordLogo is the app icon in the public repository. The Discord app has no
// uploaded Rich Presence art (its asset list was empty on 07/12/2026), so the
// asset key "logo" showed nothing; Discord also takes https URLs.
const discordLogo = "https://raw.githubusercontent.com/henriqqw/AnimeCaos/main/public/icon.png"

// discordWebsite is the link button on every presence. Discord does not show a
// person their own buttons; other people see it on the profile.
const discordWebsite = "https://www.animecaos.xyz/"

var discordButtons = []map[string]string{{"label": "Conhecer o AnimeCaos", "url": discordWebsite}}

// discordUpdateInterval keeps SET_ACTIVITY within Discord's limit of five
// updates every 20 seconds; page turns can come faster than that.
const discordUpdateInterval = 4 * time.Second

// discordSections names the screen open in the app, by frontend route. The
// phrases never name a title.
var discordSections = map[string]string{
	"home":      "Na tela inicial",
	"search":    "Pesquisando animes",
	"detail":    "Escolhendo um anime",
	"list":      "Na Minha Lista",
	"history":   "No histórico",
	"downloads": "Nos downloads",
	"manga":     "Explorando mangás",
	"chapters":  "Escolhendo um capítulo",
	"reader":    "Lendo mangá",
	"accounts":  "Nas contas",
	"settings":  "Nas configurações",
	"logs":      "No diagnóstico",
}

func discordSection(route string) string {
	if phrase, ok := discordSections[route]; ok {
		return phrase
	}
	return "Navegando no AnimeCaos"
}

// discordAssets puts the anime cover in the large picture and the app logo in
// the small circle, as music apps show the album and their own logo. Discord
// loads only https images and takes up to 256 characters for each; without a
// usable cover (a local file, a data URL), the logo stays as the large picture.
func discordAssets(title, cover string) map[string]string {
	cover = strings.TrimSpace(cover)
	if u, err := url.Parse(cover); err != nil || u.Scheme != "https" || u.Host == "" || len(cover) > 256 {
		return map[string]string{"large_image": discordLogo, "large_text": "AnimeCaos"}
	}
	return map[string]string{"large_image": cover, "large_text": truncateDiscordText(title), "small_image": discordLogo, "small_text": "AnimeCaos"}
}

// UpdatePlayback maps the current MPV position to Discord's elapsed-time
// timestamp. Only a change of item, pause state or a seek changes the activity;
// ordinary position ticks let Discord advance the clock itself.
func (d *Discord) UpdatePlayback(playback DiscordPlayback) {
	d.mu.Lock()
	defer d.mu.Unlock()
	before := d.activityLocked()
	active := strings.TrimSpace(playback.Title) != "" && (playback.Playing || playback.Paused)
	if !active {
		d.title = ""
		d.season = 0
		d.episode = 0
		d.epTitle = ""
		d.cover = ""
		d.started = 0
		d.paused = false
		d.lastPositionAt = time.Time{}
	} else {
		now := d.clock()
		position := math.Max(0, playback.Position)
		sameItem := d.title == playback.Title && d.season == playback.Season && d.episode == playback.Episode && d.epTitle == playback.EpisodeTitle
		if !sameItem {
			d.started = now.Unix() - int64(position)
		} else if playback.Paused != d.paused {
			if playback.Paused {
				d.started = 0
			} else {
				d.started = now.Unix() - int64(position)
			}
		} else if playback.Playing && !playback.Paused && !d.lastPositionAt.IsZero() {
			expected := d.lastPosition + now.Sub(d.lastPositionAt).Seconds()
			if math.Abs(position-expected) > 6 {
				d.started = now.Unix() - int64(position)
			}
		}
		d.title = playback.Title
		d.season = playback.Season
		d.episode = playback.Episode
		d.epTitle = playback.EpisodeTitle
		d.cover = playback.Cover
		d.paused = playback.Paused
		d.lastPosition = position
		d.lastPositionAt = now
	}
	d.changedLocked(before)
}

// UpdateSection records the screen open in the app (a frontend route name).
// Leaving the reader ends the reading: a page reload skips the reader's own
// cleanup, and Wails runs each call on its own goroutine, so the calls can
// arrive out of order.
func (d *Discord) UpdateSection(route string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	before := d.activityLocked()
	d.section = strings.TrimSpace(route)
	if d.section != "reader" {
		d.reading, d.readingStart = DiscordReading{}, 0
	}
	d.changedLocked(before)
}

// UpdateReading records the manga page on screen; an empty title ends the
// reading. A page reported outside the reader route is a late call and is
// ignored. Turning pages or chapters keeps the elapsed time of the manga.
func (d *Discord) UpdateReading(reading DiscordReading) {
	d.mu.Lock()
	defer d.mu.Unlock()
	before := d.activityLocked()
	reading.Title = strings.TrimSpace(reading.Title)
	switch {
	case reading.Title == "":
		d.reading, d.readingStart = DiscordReading{}, 0
	case d.section == "reader":
		if reading.Title != d.reading.Title {
			d.readingStart = d.clock().Unix()
		}
		d.reading = reading
	}
	d.changedLocked(before)
}

// changedLocked restarts the browsing time when the presence falls back to
// browsing and wakes the loop when the activity to send is different.
func (d *Discord) changedLocked(before map[string]any) {
	browsing := d.title == "" && d.reading.Title == "" && d.section != ""
	if browsing && !d.browsing {
		d.browseStart = d.clock().Unix()
	}
	d.browsing = browsing
	if d.enabled && !reflect.DeepEqual(before, d.activityLocked()) {
		select {
		case d.wake <- struct{}{}:
		default:
		}
	}
}

// Activity is what the next SET_ACTIVITY carries; nil clears the presence.
func (d *Discord) Activity() map[string]any {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.activityLocked()
}

func (d *Discord) activityLocked() map[string]any {
	var activity map[string]any
	switch {
	case d.title != "":
		activity = map[string]any{"details": truncateDiscordText(d.title), "state": discordEpisodeState(d.season, d.episode, d.epTitle, d.paused), "assets": discordAssets(d.title, d.cover)}
		if !d.paused && d.started > 0 {
			activity["timestamps"] = map[string]int64{"start": d.started}
		}
	case d.reading.Title != "":
		activity = map[string]any{"details": truncateDiscordText(d.reading.Title), "state": discordReadingState(d.reading.Chapter, d.reading.Page, d.reading.Pages), "assets": discordAssets(d.reading.Title, d.reading.Cover), "timestamps": map[string]int64{"start": d.readingStart}}
	case d.section != "":
		activity = map[string]any{"details": discordSection(d.section), "assets": discordAssets("", ""), "timestamps": map[string]int64{"start": d.browseStart}}
	default:
		return nil
	}
	activity["buttons"] = discordButtons
	return activity
}

func (d *Discord) clock() time.Time {
	if d.now != nil {
		return d.now()
	}
	return time.Now()
}

func (d *Discord) interval() time.Duration {
	if d.minInterval > 0 {
		return d.minInterval
	}
	return discordUpdateInterval
}

func discordFrame(c net.Conn) (uint32, []byte, error) {
	var header [8]byte
	if _, err := io.ReadFull(c, header[:]); err != nil {
		return 0, nil, err
	}
	n := binary.LittleEndian.Uint32(header[4:])
	if n > 1<<20 {
		return 0, nil, fmt.Errorf("resposta Discord inválida")
	}
	b := make([]byte, n)
	_, err := io.ReadFull(c, b)
	return binary.LittleEndian.Uint32(header[:4]), b, err
}
func (d *Discord) write(c net.Conn, op uint32, data any) error {
	b, err := json.Marshal(data)
	if err != nil {
		return err
	}
	var header [8]byte
	binary.LittleEndian.PutUint32(header[:4], op)
	binary.LittleEndian.PutUint32(header[4:], uint32(len(b)))
	d.writeMu.Lock()
	defer d.writeMu.Unlock()
	c.SetWriteDeadline(time.Now().Add(time.Second))
	_, err = io.Copy(c, bytes.NewReader(append(header[:], b...)))
	return err
}
func (d *Discord) drop(c net.Conn) {
	d.mu.Lock()
	if d.conn == c {
		d.conn = nil
	}
	d.mu.Unlock()
	c.Close()
}
func (d *Discord) connect(ctx context.Context) (net.Conn, error) {
	d.mu.Lock()
	c := d.conn
	dial := d.dial
	d.mu.Unlock()
	if c != nil {
		return c, nil
	}
	if dial == nil {
		dial = dialDiscord
	}
	c, err := dial()
	if err != nil {
		return nil, err
	}
	fail := func(e error) (net.Conn, error) { c.Close(); return nil, e }
	if ctx.Err() != nil {
		return fail(ctx.Err())
	}
	if err = d.write(c, 0, map[string]any{"v": 1, "client_id": DiscordClientID}); err != nil {
		return fail(err)
	}
	c.SetReadDeadline(time.Now().Add(2 * time.Second))
	op, b, err := discordFrame(c)
	if err != nil {
		return fail(err)
	}
	var reply struct {
		Event string `json:"evt"`
	}
	if json.Unmarshal(b, &reply) != nil || op != 1 || reply.Event != "READY" {
		return fail(fmt.Errorf("Discord recusou a conexão"))
	}
	c.SetReadDeadline(time.Time{})
	d.mu.Lock()
	if !d.enabled || ctx.Err() != nil {
		d.mu.Unlock()
		return fail(context.Canceled)
	}
	d.conn = c
	d.mu.Unlock()
	go d.read(c)
	return c, nil
}
func (d *Discord) read(c net.Conn) {
	defer d.drop(c)
	for {
		op, b, err := discordFrame(c)
		if err != nil || op == 2 {
			return
		}
		switch op {
		case 1:
			d.recordReply(b)
		case 3:
			if err = d.write(c, 4, json.RawMessage(b)); err != nil {
				return
			}
		}
	}
}

// recordReply keeps the message of a SET_ACTIVITY that Discord rejected.
func (d *Discord) recordReply(b []byte) {
	var reply struct {
		Cmd  string `json:"cmd"`
		Evt  string `json:"evt"`
		Data struct {
			Message string `json:"message"`
		} `json:"data"`
	}
	if json.Unmarshal(b, &reply) != nil || reply.Cmd != "SET_ACTIVITY" {
		return
	}
	d.mu.Lock()
	if reply.Evt == "ERROR" {
		d.lastError = reply.Data.Message
	} else {
		d.lastError = ""
	}
	d.mu.Unlock()
}

func (d *Discord) loop(ctx context.Context, wake <-chan struct{}, done chan<- struct{}) {
	defer close(done)
	ticker := time.NewTicker(15 * time.Second)
	defer ticker.Stop()
	var last time.Time
	for {
		// What changes inside the interval waits and goes in one update with
		// the newest state; failed connections retry at the same pace. The wait
		// selects on ctx because Configure(false) waits for this loop while it
		// holds configMu.
		if wait := d.interval() - time.Since(last); !last.IsZero() && wait > 0 {
			timer := time.NewTimer(wait)
			select {
			case <-ctx.Done():
				timer.Stop()
				return
			case <-timer.C:
			}
		}
		if ctx.Err() != nil {
			return
		}
		select {
		case <-wake:
		default:
		}
		last = time.Now()
		if c, err := d.connect(ctx); err == nil {
			activity := d.Activity()
			if d.write(c, 1, map[string]any{"cmd": "SET_ACTIVITY", "args": map[string]any{"pid": os.Getpid(), "activity": activity}, "nonce": random()}) != nil {
				d.drop(c)
			} else {
				ticker.Reset(15 * time.Second)
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		case <-wake:
		}
	}
}

func discordEpisodeState(season int, episode float64, title string, paused bool) string {
	var parts []string
	if paused {
		parts = append(parts, "Pausado")
	}
	if season > 0 {
		parts = append(parts, fmt.Sprintf("T%d", season))
	}
	if episode > 0 {
		parts = append(parts, fmt.Sprintf("Ep. %g", episode))
	}
	if title = strings.TrimSpace(title); title != "" {
		parts = append(parts, title)
	}
	if len(parts) == 0 {
		return "Assistindo"
	}
	return truncateDiscordText(strings.Join(parts, " · "))
}

// discordReadingState writes the chapter and page as "Cap. 12 · Página 5 de
// 20"; without a total it leaves out "de 20", and without a chapter label it
// starts at the page.
func discordReadingState(chapter string, page, pages int) string {
	text := fmt.Sprintf("Página %d", max(page, 0)+1)
	if pages > 0 {
		text += fmt.Sprintf(" de %d", pages)
	}
	if chapter = strings.TrimSpace(chapter); chapter != "" {
		text = chapter + " · " + text
	}
	return truncateDiscordText(text)
}

func truncateDiscordText(value string) string {
	runes := []rune(strings.TrimSpace(value))
	if len(runes) <= 128 {
		return string(runes)
	}
	return string(runes[:125]) + "…"
}
