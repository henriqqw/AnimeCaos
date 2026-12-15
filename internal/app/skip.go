package app

import (
	"context"
	"math"
	"time"

	"github.com/henriqqw/animecaos/internal/domain"
	"github.com/henriqqw/animecaos/internal/integrations"
	"github.com/henriqqw/animecaos/internal/player"
)

// Skipping openings, endings and recaps with the times sent to AniSkip.
// docs/specs/skip-intro.md

const (
	// skipKey is the MPV key that skips the stretch playing.
	skipKey = "TAB"
	// skipMessage is what MPV sends to the app when skipKey is pressed.
	skipMessage = "animecaos-skip"
	// skipPrompt is the longest the prompt stays over the video. The key
	// keeps working until the stretch ends.
	skipPrompt = 8 * time.Second
)

// skipControls is the part of the player that skipping uses.
type skipControls interface {
	BindKey(session, key, message string) error
	ShowText(session, text string, d time.Duration) error
	SeekTo(session string, position float64) error
}

// skipState holds the skip times of the episode playing in MPV.
type skipState struct {
	session  string
	ready    bool // the lookup ended
	times    []integrations.SkipTime
	skipped  []bool  // stretches "Pular sozinho" already skipped
	inside   int     // the stretch of the last position, or -1
	position float64 // the last position MPV reported
}

// skipEpisode gives the MyAnimeList ID and the episode number AniSkip knows
// the episode by. As in the progress sync, a season after the first needs a
// MyAnimeList ID of its own, and an episode number that is not whole has no
// times.
func skipEpisode(a domain.Anime, ep domain.Episode) (int, int, bool) {
	if a.MALID <= 0 || (ep.Season > 1 && a.Season != ep.Season) {
		return 0, 0, false
	}
	if ep.Number < 1 || ep.Number != math.Trunc(ep.Number) {
		return 0, 0, false
	}
	return a.MALID, int(ep.Number), true
}

// stretchAt returns the stretch that position falls in, or -1. The last
// second of a stretch does not count: there is nothing left to skip.
func stretchAt(times []integrations.SkipTime, position float64) int {
	for i, t := range times {
		if position >= t.Start && position < t.End-1 {
			return i
		}
	}
	return -1
}

// skipsOnItsOwn reports whether "Pular sozinho" skips a stretch of kind. An
// opening or ending with episode scenes mixed in, and a recap, only get the
// prompt.
func skipsOnItsOwn(kind string) bool { return kind == "op" || kind == "ed" }

// skipPromptText is the prompt shown when the position enters a stretch.
func skipPromptText(kind string) string {
	switch kind {
	case "ed", "mixed-ed":
		return "Pular encerramento (Tab)"
	case "recap":
		return "Pular recapitulação (Tab)"
	}
	return "Pular abertura (Tab)"
}

// skippedText is shown after "Pular sozinho" skips a stretch of kind.
func skippedText(kind string) string {
	if kind == "ed" {
		return "Encerramento pulado"
	}
	return "Abertura pulada"
}

// followSkips runs on each state of the player. The first state with the
// length of the file starts the lookup; after it, entering a stretch shows
// the prompt or, with "Pular sozinho", skips it once.
func (s *Service) followSkips(p playback, ep domain.Episode, state player.State) {
	mode := s.Settings().SkipMode
	if mode == "off" || !state.Playing || !(state.Duration > 0) {
		return
	}
	malID, number, ok := skipEpisode(p.Anime, ep)
	if !ok {
		return
	}
	s.skipMu.Lock()
	if s.skip.session != p.ID {
		s.skip = skipState{session: p.ID, inside: -1, position: state.Position}
		s.skipMu.Unlock()
		go s.lookupSkips(p.ID, malID, number, state.Duration)
		return
	}
	s.skip.position = state.Position
	i := stretchAt(s.skip.times, state.Position)
	if !s.skip.ready || i == s.skip.inside {
		s.skipMu.Unlock()
		return
	}
	s.skip.inside = i
	if i < 0 {
		s.skipMu.Unlock()
		return
	}
	t := s.skip.times[i]
	auto := mode == "auto" && skipsOnItsOwn(t.Kind) && !s.skip.skipped[i]
	if auto {
		s.skip.skipped[i] = true
	}
	s.skipMu.Unlock()
	if auto {
		s.skipPlayer.SeekTo(p.ID, t.End)
		s.skipPlayer.ShowText(p.ID, skippedText(t.Kind), 3*time.Second)
		return
	}
	left := time.Duration((t.End - state.Position) * float64(time.Second))
	s.skipPlayer.ShowText(p.ID, skipPromptText(t.Kind), min(skipPrompt, left))
}

// lookupSkips asks AniSkip for the times of the episode playing in session
// and, when there are any, binds the skip key in its MPV. A failed lookup
// leaves the episode without skips and shows no error: it plays as before.
func (s *Service) lookupSkips(session string, malID, episode int, duration float64) {
	ctx, cancel := context.WithTimeout(s.ctx, 15*time.Second)
	defer cancel()
	times, _ := s.aniskip.Times(ctx, malID, episode, duration)
	s.skipMu.Lock()
	if s.skip.session != session {
		s.skipMu.Unlock()
		return
	}
	s.skip.times, s.skip.skipped, s.skip.ready = times, make([]bool, len(times)), true
	s.skipMu.Unlock()
	if len(times) > 0 {
		s.skipPlayer.BindKey(session, skipKey, skipMessage)
	}
}

// onPlayerMessage receives the messages of the keys bound in MPV: skipKey
// jumps to the end of the stretch the position is in.
func (s *Service) onPlayerMessage(session string, args []string) {
	if len(args) == 0 || args[0] != skipMessage || s.Settings().SkipMode == "off" {
		return
	}
	s.skipMu.Lock()
	i, end := -1, 0.0
	if s.skip.session == session && s.skip.ready {
		if i = stretchAt(s.skip.times, s.skip.position); i >= 0 {
			end = s.skip.times[i].End
		}
	}
	s.skipMu.Unlock()
	if i >= 0 {
		s.skipPlayer.SeekTo(session, end)
	}
}
