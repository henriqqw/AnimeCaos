package integrations

import (
	"context"
	"io"
	"math"
	"net/http"
	"net/http/httptest"
	"reflect"
	"sync/atomic"
	"testing"
	"time"

	"github.com/henriqqw/animecaos/internal/netx"
	"github.com/henriqqw/animecaos/internal/store"
)

// frierenTimes is what AniSkip answered on 14/12/2026 for Frieren (MAL 52991)
// episode 1 near 1470 seconds: an opening and an ending marked on files of
// 1469.9 and 1470.1 seconds, and a mixed opening 15 seconds later, marked on a
// file of 1470 seconds.
const frierenTimes = `{"found":true,"results":[` +
	`{"interval":{"startTime":43.87,"endTime":133.87},"skipType":"op","skipId":"a","episodeLength":1469.9},` +
	`{"interval":{"startTime":1378.647,"endTime":1470},"skipType":"ed","skipId":"b","episodeLength":1470.1013},` +
	`{"interval":{"startTime":58.713,"endTime":148.713},"skipType":"mixed-op","skipId":"c","episodeLength":1470}` +
	`],"message":"Successfully found skip times","statusCode":200}`

func mark(kind string, start, end, length float64) aniskipTime {
	var t aniskipTime
	t.Kind, t.Interval.Start, t.Interval.End, t.Length = kind, start, end, length
	return t
}

func TestFittingKeepsTimesOfTheSameEncode(t *testing.T) {
	tests := []struct {
		name     string
		sent     []aniskipTime
		duration float64
		want     []SkipTime
	}{
		{
			name:     "a plain opening wins over a mixed one it overlaps",
			sent:     []aniskipTime{mark("mixed-op", 58.713, 148.713, 1470), mark("ed", 1378.647, 1470, 1470.1013), mark("op", 43.87, 133.87, 1469.9)},
			duration: 1470,
			want:     []SkipTime{{"op", 43.87, 133.87}, {"ed", 1378.647, 1470}},
		},
		{
			// AniSkip's answer for a file of 1420 seconds on 14/12/2026.
			name:     "a time marked on a file more than 3 seconds apart is left out",
			sent:     []aniskipTime{mark("op", 34.54, 124.54, 1420.1), mark("ed", 1330.583, 1421.21, 1426.06)},
			duration: 1420,
			want:     []SkipTime{{"op", 34.54, 124.54}},
		},
		{
			name:     "an ending past the end of the file stops at the end",
			sent:     []aniskipTime{mark("ed", 1460, 1560, 1561)},
			duration: 1559.9,
			want:     []SkipTime{{"ed", 1460, 1559.9}},
		},
		{
			name:     "a mixed opening without a plain one stays, after the recap",
			sent:     []aniskipTime{mark("mixed-op", 58.713, 148.713, 1470), mark("recap", 0, 40, 1470)},
			duration: 1470,
			want:     []SkipTime{{"recap", 0, 40}, {"mixed-op", 58.713, 148.713}},
		},
		{
			name:     "unknown kinds, negative starts and stretches under 5 seconds are left out",
			sent:     []aniskipTime{mark("preview", 1400, 1460, 1470), mark("op", -2, 88, 1470), mark("ed", 1460, 1464, 1470)},
			duration: 1470,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := fitting(test.sent, test.duration); !reflect.DeepEqual(got, test.want) {
				t.Fatalf("fitting = %v; want %v", got, test.want)
			}
		})
	}
}

// newTestAniSkip returns a client that asks handler, with a store of its own,
// and the count of requests it made.
func newTestAniSkip(t *testing.T, handler http.HandlerFunc) (*AniSkip, *atomic.Int32) {
	t.Helper()
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		handler(w, r)
	}))
	t.Cleanup(server.Close)
	db, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	a := NewAniSkip(netx.New(), db)
	a.URL = server.URL
	return a, &requests
}

func TestAniSkipAsksByLengthAndKeepsTheAnswer(t *testing.T) {
	a, requests := newTestAniSkip(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/52991/1" {
			t.Errorf("path %s", r.URL.Path)
		}
		query := r.URL.Query()
		if got := query["types[]"]; !reflect.DeepEqual(got, []string{"op", "ed", "recap", "mixed-op", "mixed-ed"}) {
			t.Errorf("types %v", got)
		}
		if got := query.Get("episodeLength"); got != "1469.900" {
			t.Errorf("episodeLength %s", got)
		}
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, frierenTimes)
	})
	times, err := a.Times(context.Background(), 52991, 1, 1469.9)
	if err != nil {
		t.Fatal(err)
	}
	if want := []SkipTime{{"op", 43.87, 133.87}, {"ed", 1378.647, 1469.9}}; !reflect.DeepEqual(times, want) {
		t.Fatalf("times %v; want %v", times, want)
	}
	// Another file of the same length, to the second, uses the answer kept.
	times, err = a.Times(context.Background(), 52991, 1, 1470.2)
	if err != nil {
		t.Fatal(err)
	}
	if want := []SkipTime{{"op", 43.87, 133.87}, {"ed", 1378.647, 1470}}; !reflect.DeepEqual(times, want) {
		t.Fatalf("times from the cache %v; want %v", times, want)
	}
	if n := requests.Load(); n != 1 {
		t.Fatalf("%d requests; want 1", n)
	}
}

func TestAniSkipRemembersEpisodesWithoutTimes(t *testing.T) {
	a, requests := newTestAniSkip(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		io.WriteString(w, `{"found":false,"results":[],"message":"No skip times found","statusCode":404}`)
	})
	for range 2 {
		times, err := a.Times(context.Background(), 21, 1100, 1420)
		if err != nil || times != nil {
			t.Fatalf("times %v, error %v; want neither", times, err)
		}
	}
	if n := requests.Load(); n != 1 {
		t.Fatalf("%d requests; want 1", n)
	}
}

func TestAniSkipDoesNotAskWithoutAnEpisode(t *testing.T) {
	a, requests := newTestAniSkip(t, func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, frierenTimes)
	})
	for _, c := range []struct {
		malID, episode int
		duration       float64
	}{{0, 1, 1470}, {52991, 0, 1470}, {52991, 1, 0}, {52991, 1, math.NaN()}, {52991, 1, math.Inf(1)}} {
		if times, err := a.Times(context.Background(), c.malID, c.episode, c.duration); err != nil || times != nil {
			t.Errorf("%+v: times %v, error %v", c, times, err)
		}
	}
	if n := requests.Load(); n != 0 {
		t.Fatalf("%d requests; want none", n)
	}
}

func TestAniSkipUsesTheOldAnswerWhenItCannotAsk(t *testing.T) {
	a, _ := newTestAniSkip(t, func(http.ResponseWriter, *http.Request) {})
	closed := httptest.NewServer(http.NotFoundHandler())
	a.URL = closed.URL
	closed.Close()
	// An answer past its soft limit: the client asks again and, failing,
	// keeps it.
	old := []aniskipTime{mark("op", 43.87, 133.87, 1469.9)}
	if err := a.Store.CachePut("aniskip:52991:1:1470", old, -time.Hour, time.Hour); err != nil {
		t.Fatal(err)
	}
	times, err := a.Times(context.Background(), 52991, 1, 1470)
	if err != nil {
		t.Fatal(err)
	}
	if want := []SkipTime{{"op", 43.87, 133.87}}; !reflect.DeepEqual(times, want) {
		t.Fatalf("times %v; want %v", times, want)
	}
	if times, err := a.Times(context.Background(), 52991, 2, 1470); err == nil || times != nil {
		t.Fatalf("times %v, error %v; want the connection error", times, err)
	}
}
