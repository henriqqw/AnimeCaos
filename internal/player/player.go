package player

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net"
	"os/exec"
	"sync"
	"time"

	"github.com/henriqqw/animecaos/internal/media"
	"github.com/henriqqw/animecaos/internal/platform"
)

const watchedEpisodeRatio = 0.8

func episodeWatched(eof bool, position, duration float64) bool {
	if eof {
		return true
	}
	if duration <= 0 || position < 0 || math.IsNaN(position) || math.IsInf(position, 0) || math.IsNaN(duration) || math.IsInf(duration, 0) {
		return false
	}
	return position >= duration*watchedEpisodeRatio
}

type State struct {
	Playing    bool    `json:"playing"`
	Paused     bool    `json:"paused"`
	Position   float64 `json:"position"`
	Duration   float64 `json:"duration"`
	EOF        bool    `json:"eof"`
	Watched    bool    `json:"watched"`
	Error      string  `json:"error"`
	Session    string  `json:"session"`
	VideoCodec string  `json:"videoCodec"`
	AudioCodec string  `json:"audioCodec"`
	Width      int     `json:"width"`
	Height     int     `json:"height"`
}
type Controller struct {
	startMu sync.Mutex
	wg      sync.WaitGroup
	mu      sync.Mutex
	writeMu sync.Mutex
	conn    net.Conn
	cancel  context.CancelFunc
	state   State
	emit    func(State)
	message func(session string, args []string)
}

func New(emit func(State)) *Controller { return &Controller{emit: emit} }
func (c *Controller) State() State     { c.mu.Lock(); defer c.mu.Unlock(); return c.state }
func (c *Controller) Close()           { c.startMu.Lock(); defer c.startMu.Unlock(); c.Stop(); c.wg.Wait() }

// OnMessage sets the function that receives the messages of the keys bound
// with BindKey, with the session of the MPV that sent them. Call it before
// Start.
func (c *Controller) OnMessage(f func(session string, args []string)) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.message = f
}

func (c *Controller) send(args ...any) error { return c.sendTo("", args...) }

// sendTo sends an MPV command when session is the one playing. An empty
// session sends to whatever MPV is open.
func (c *Controller) sendTo(session string, args ...any) error {
	c.writeMu.Lock()
	defer c.writeMu.Unlock()
	c.mu.Lock()
	conn, current := c.conn, c.state.Session
	c.mu.Unlock()
	if conn == nil {
		return fmt.Errorf("player ainda não conectado")
	}
	if session != "" && session != current {
		return fmt.Errorf("outro episódio está no player")
	}
	conn.SetWriteDeadline(time.Now().Add(2 * time.Second))
	return json.NewEncoder(conn).Encode(map[string]any{"command": args})
}

// BindKey makes key, in the MPV of session, send message to the function set
// with OnMessage. The binding replaces what MPV does with the key and lasts
// until that MPV closes.
func (c *Controller) BindKey(session, key, message string) error {
	return c.sendTo(session, "keybind", key, "script-message "+message)
}

// ShowText shows text over the video of session for d.
func (c *Controller) ShowText(session, text string, d time.Duration) error {
	return c.sendTo(session, "show-text", text, d.Milliseconds())
}

// SeekTo moves the playback of session to position, in seconds.
func (c *Controller) SeekTo(session string, position float64) error {
	return c.sendTo(session, "seek", position, "absolute")
}
func (c *Controller) Command(name string, value float64) error {
	switch name {
	case "pause":
		return c.send("cycle", "pause")
	case "seek":
		return c.send("seek", value, "absolute")
	case "volume":
		return c.send("set_property", "volume", value)
	case "stop":
		c.Stop()
		return nil
	}
	return fmt.Errorf("comando de player inválido")
}
func (c *Controller) Stop() {
	c.mu.Lock()
	cancel := c.cancel
	conn := c.conn
	c.cancel = nil
	c.conn = nil
	c.state.EOF = false
	c.mu.Unlock()
	if cancel != nil {
		cancel()
	}
	if conn != nil {
		conn.Close()
	}
}
func (c *Controller) Start(parent context.Context, source media.Source, mode, path string, start float64, session string) error {
	return c.start(parent, source, mode, path, start, session, nil)
}

// mpvArgs builds the MPV command line. The demuxer limits replace mpv's
// network defaults (150 MiB read ahead and 50 MiB kept behind), and
// auto-safe uses hardware decoding only through methods known to work,
// falling back to software otherwise.
func mpvArgs(url, ipc string, start float64) []string {
	return []string{url, "--no-config", "--ytdl=no", "--idle=no", "--force-window=yes", "--ontop", "--autofit=70%", "--hls-bitrate=max",
		"--demuxer-max-bytes=64MiB", "--demuxer-max-back-bytes=16MiB", "--hwdec=auto-safe",
		"--input-ipc-server=" + ipc, "--start=" + fmt.Sprint(start), "--msg-level=all=warn", "--demuxer-lavf-o=allowed_extensions=ALL"}
}

// start accepts extra MPV options for package integration tests. Production
// callers use Start and always keep the normal visible-window arguments.
func (c *Controller) start(parent context.Context, source media.Source, mode, path string, start float64, session string, testMPVArgs []string) error {
	c.startMu.Lock()
	defer c.startMu.Unlock()
	c.Stop()
	if mode == "system" {
		return platform.Open(source.URL)
	}
	if mode == "mpv" {
		var e error
		path, e = platform.Binary("mpv")
		if e != nil {
			return e
		}
	}
	if path == "" {
		return fmt.Errorf("selecione o executável do player")
	}
	ctx, cancel := context.WithCancel(parent)
	ipc := ipcPath(media.ID())
	args := []string{source.URL}
	if mode == "mpv" {
		args = append(append(mpvArgs(source.URL, ipc, start), source.MPVArgs()...), testMPVArgs...)
	}
	cmd := exec.CommandContext(ctx, path, args...)
	platform.HideConsole(cmd)
	if e := cmd.Start(); e != nil {
		cancel()
		return e
	}
	c.mu.Lock()
	c.cancel = cancel
	c.state = State{Playing: true, Session: session}
	c.mu.Unlock()
	c.emit(c.State())
	c.wg.Add(1)
	go func() {
		defer c.wg.Done()
		defer cancel()
		defer cleanIPC(ipc)
		started := time.Now()
		done := make(chan error, 1)
		readDone := make(chan struct{})
		reading := false
		go func() { done <- cmd.Wait() }()
		if mode == "mpv" {
			var conn net.Conn
			for i := 0; i < 100; i++ {
				if ctx.Err() != nil {
					break
				}
				dialctx, dc := context.WithTimeout(ctx, 100*time.Millisecond)
				x, e := dialIPC(dialctx, ipc)
				dc()
				if e == nil {
					conn = x
					break
				}
				select {
				case <-ctx.Done():
				case <-time.After(50 * time.Millisecond):
				}
			}
			if conn != nil {
				c.mu.Lock()
				if c.state.Session == session {
					c.conn = conn
				}
				c.mu.Unlock()
				for i, p := range []string{"time-pos", "duration", "pause", "video-codec", "audio-codec-name", "video-params/w", "video-params/h"} {
					c.send("observe_property", i+1, p)
				}
				reading = true
				go func() { defer close(readDone); c.read(conn, session, started) }()
			} else if ctx.Err() == nil {
				cancel()
				c.mu.Lock()
				if c.state.Session == session {
					c.state.Error = "Não foi possível conectar ao MPV por IPC"
				}
				c.mu.Unlock()
			}
		}
		err := <-done
		// Drain end-file from IPC before publishing the terminal state. Wait()
		// can return before the reader observes natural EOF on fast media.
		if reading {
			select {
			case <-readDone:
			case <-time.After(time.Second):
			}
		}
		c.mu.Lock()
		if c.state.Session != session {
			c.mu.Unlock()
			return
		}
		conn := c.conn
		c.conn = nil
		c.cancel = nil
		c.state.Playing = false
		if ctx.Err() != nil {
			c.state.EOF = false
		}
		c.state.Watched = episodeWatched(c.state.EOF, c.state.Position, c.state.Duration)
		if err != nil && ctx.Err() == nil {
			c.state.Error = "Player encerrou com erro: " + err.Error()
		}
		state := c.state
		c.mu.Unlock()
		if conn != nil {
			conn.Close()
		}
		c.emit(state)
	}()
	return nil
}

// worthPublishing reports whether next differs from the last published state
// in something the interface shows. mpv reports time-pos about once per frame,
// and the interface shows whole seconds, so a position change counts only when
// the whole second changes; any other field counts on every change.
func worthPublishing(last, next State, published bool) bool {
	if !published {
		return true
	}
	lastSecond, nextSecond := math.Floor(last.Position), math.Floor(next.Position)
	last.Position, next.Position = 0, 0
	return last != next || lastSecond != nextSecond
}

func (c *Controller) read(conn net.Conn, session string, started time.Time) {
	defer conn.Close()
	scanner := bufio.NewScanner(conn)
	var last State
	published := false
	for scanner.Scan() {
		var ev struct {
			Event  string          `json:"event"`
			Name   string          `json:"name"`
			Data   json.RawMessage `json:"data"`
			Reason string          `json:"reason"`
			Args   []string        `json:"args"`
		}
		if json.Unmarshal(scanner.Bytes(), &ev) != nil {
			continue
		}
		c.mu.Lock()
		if c.state.Session != session {
			c.mu.Unlock()
			return
		}
		if ev.Event == "client-message" {
			// A key bound with BindKey; the state does not change.
			message := c.message
			c.mu.Unlock()
			if message != nil {
				message(session, ev.Args)
			}
			continue
		}
		if ev.Event == "property-change" {
			switch ev.Name {
			case "time-pos":
				json.Unmarshal(ev.Data, &c.state.Position)
			case "duration":
				json.Unmarshal(ev.Data, &c.state.Duration)
			case "pause":
				json.Unmarshal(ev.Data, &c.state.Paused)
			case "video-codec":
				json.Unmarshal(ev.Data, &c.state.VideoCodec)
			case "audio-codec-name":
				json.Unmarshal(ev.Data, &c.state.AudioCodec)
			case "video-params/w":
				json.Unmarshal(ev.Data, &c.state.Width)
			case "video-params/h":
				json.Unmarshal(ev.Data, &c.state.Height)
			}
		}
		if ev.Event == "end-file" {
			c.state.EOF = ev.Reason == "eof"
			if ev.Reason == "error" {
				c.state.Error = "Falha ao reproduzir o vídeo"
			}
		}
		s := c.state
		c.mu.Unlock()
		if worthPublishing(last, s, published) {
			last, published = s, true
			c.emit(s)
		}
	}
}
