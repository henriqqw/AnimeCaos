package integrations

import (
	"context"
	"errors"
	"fmt"
	"math"
	"net/http"
	"net/url"
	"slices"
	"sort"
	"strconv"
	"time"

	"github.com/henriqqw/animecaos/internal/netx"
	"github.com/henriqqw/animecaos/internal/store"
)

const defaultAniSkipURL = "https://api.aniskip.com/v2/skip-times"

// skipTolerance is how many seconds the length of the file a time was marked
// on may differ from the length of the file playing. The same opening starts
// up to two minutes apart between encodes of one episode, and AniSkip answers
// with times marked on files about 15 seconds apart, so its own filter is not
// enough.
const skipTolerance = 3.0

// shortestSkip leaves out stretches too short to be an opening, an ending or
// a recap.
const shortestSkip = 5.0

// skipKinds are the AniSkip types the app asks for, in the order that wins
// when two times overlap: a plain opening or ending wins over one with
// episode scenes mixed in.
var skipKinds = []string{"op", "ed", "recap", "mixed-op", "mixed-ed"}

// SkipTime is a stretch of an episode that can be skipped, in seconds.
type SkipTime struct {
	Kind  string  `json:"kind"`
	Start float64 `json:"start"`
	End   float64 `json:"end"`
}

// AniSkip reads the opening, ending and recap times that viewers send to
// aniskip.com, by MyAnimeList ID and episode number. docs/specs/skip-intro.md
type AniSkip struct {
	Client *netx.Client
	Store  *store.Store
	URL    string
}

func NewAniSkip(client *netx.Client, db *store.Store) *AniSkip {
	return &AniSkip{Client: client, Store: db, URL: defaultAniSkipURL}
}

// aniskipTime is a time as AniSkip sends it. Length is the length of the file
// it was marked on.
type aniskipTime struct {
	Interval struct {
		Start float64 `json:"startTime"`
		End   float64 `json:"endTime"`
	} `json:"interval"`
	Kind   string  `json:"skipType"`
	Length float64 `json:"episodeLength"`
}

// Times returns the stretches of the episode that fit a file of duration
// seconds, ordered by start. An episode without times gives none and no error.
func (a *AniSkip) Times(ctx context.Context, malID, episode int, duration float64) ([]SkipTime, error) {
	if malID <= 0 || episode <= 0 || !(duration > 0) || math.IsInf(duration, 0) {
		return nil, nil
	}
	sent, err := a.sent(ctx, malID, episode, duration)
	if err != nil {
		return nil, err
	}
	return fitting(sent, duration), nil
}

// sent returns the times AniSkip has for the episode near duration, from the
// cache when it has them. AniSkip picks its answer by the length, so the cache
// key carries it, rounded to the second.
func (a *AniSkip) sent(ctx context.Context, malID, episode int, duration float64) ([]aniskipTime, error) {
	key := fmt.Sprintf("aniskip:%d:%d:%d", malID, episode, int(math.Round(duration)))
	var cached []aniskipTime
	found, stale := false, false
	if a.Store != nil {
		found, stale = a.Store.CacheGet(key, &cached)
	}
	if found && !stale {
		return cached, nil
	}
	query := url.Values{"types[]": skipKinds, "episodeLength": {strconv.FormatFloat(duration, 'f', 3, 64)}}
	var body struct {
		Results []aniskipTime `json:"results"`
	}
	err := a.Client.JSON(ctx, http.MethodGet, fmt.Sprintf("%s/%d/%d?%s", a.URL, malID, episode, query.Encode()), nil, nil, &body)
	var status *netx.HTTPError
	switch {
	case err == nil:
		if a.Store != nil {
			_ = a.Store.CachePut(key, body.Results, 7*24*time.Hour, 30*24*time.Hour)
		}
		return body.Results, nil
	case errors.As(err, &status) && status.Status == http.StatusNotFound:
		// Nobody has sent times for the episode yet. A new episode usually
		// gets them within days, so the empty answer is kept for a day.
		if a.Store != nil {
			_ = a.Store.CachePut(key, []aniskipTime{}, 24*time.Hour, 7*24*time.Hour)
		}
		return nil, nil
	case found:
		return cached, nil
	}
	return nil, err
}

// fitting keeps the times marked on a file of about the same length as the
// one playing, ends them at the end of the file and drops a time that
// overlaps one of a kind earlier in skipKinds. The result is ordered by start.
func fitting(sent []aniskipTime, duration float64) []SkipTime {
	rank := func(kind string) int { return slices.Index(skipKinds, kind) }
	candidates := make([]aniskipTime, 0, len(sent))
	for _, t := range sent {
		if rank(t.Kind) < 0 || math.Abs(t.Length-duration) > skipTolerance {
			continue
		}
		t.Interval.End = math.Min(t.Interval.End, duration)
		if t.Interval.Start < 0 || t.Interval.End-t.Interval.Start < shortestSkip {
			continue
		}
		candidates = append(candidates, t)
	}
	sort.SliceStable(candidates, func(i, j int) bool { return rank(candidates[i].Kind) < rank(candidates[j].Kind) })
	var out []SkipTime
	for _, t := range candidates {
		overlaps := slices.ContainsFunc(out, func(kept SkipTime) bool {
			return t.Interval.Start < kept.End && kept.Start < t.Interval.End
		})
		if !overlaps {
			out = append(out, SkipTime{Kind: t.Kind, Start: t.Interval.Start, End: t.Interval.End})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Start < out[j].Start })
	return out
}
