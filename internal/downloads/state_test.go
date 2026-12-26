package downloads

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/henriqqw/animecaos/internal/domain"
	"github.com/henriqqw/animecaos/internal/media"
	"github.com/henriqqw/animecaos/internal/store"
)

// Tests for the queue states in docs/specs/downloads.md (DL-1, DL-5 to DL-8).

var reviewAnime = domain.Anime{Title: "Frieren"}

func reviewEpisode(id string) domain.Episode {
	return domain.Episode{ID: id, Provider: "test", Season: 1, Number: 1}
}

func emitTo(events chan domain.Download) func(domain.Download) {
	return func(d domain.Download) {
		select {
		case events <- d:
		default:
		}
	}
}

func waitStatus(t *testing.T, events <-chan domain.Download, id, status string) domain.Download {
	t.Helper()
	deadline := time.After(5 * time.Second)
	for {
		select {
		case d := <-events:
			if d.ID == id && d.Status == status {
				return d
			}
		case <-deadline:
			t.Fatalf("download %s did not reach %q", id, status)
		}
	}
}

// blockingResolver fails episodes listed in fail at once and holds the others
// until their context ends.
func blockingResolver(fail ...string) (Resolver, *atomic.Int32) {
	calls := &atomic.Int32{}
	return func(ctx context.Context, _ domain.Anime, ep domain.Episode) ([]domain.Stream, error) {
		calls.Add(1)
		for _, id := range fail {
			if ep.ID == id {
				return nil, errors.New("o servidor de vídeo não encontrou o arquivo deste episódio (HTTP 404)")
			}
		}
		<-ctx.Done()
		return nil, ctx.Err()
	}, calls
}

func TestEnqueueReturnsTheItemAlreadyInProgress(t *testing.T) {
	db, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	resolve, _ := blockingResolver()
	events := make(chan domain.Download, 256)
	q := New(db, nil, resolve, t.TempDir(), 1, emitTo(events))
	defer q.Close()
	first, err := q.Enqueue(reviewAnime, reviewEpisode("1"), false)
	if err != nil {
		t.Fatal(err)
	}
	waitStatus(t, events, first.ID, "resolving")
	again, err := q.Enqueue(reviewAnime, reviewEpisode("1"), false)
	if err != nil || again.ID != first.ID || len(q.List()) != 1 {
		t.Fatalf("second request returned %s (err %v) and the list has %d items; want the item %s alone", again.ID, err, len(q.List()), first.ID)
	}
}

func TestCloseMarksRunningDownloadsInterrupted(t *testing.T) {
	db, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	resolve, _ := blockingResolver()
	events := make(chan domain.Download, 256)
	q := New(db, nil, resolve, t.TempDir(), 1, emitTo(events))
	running, _ := q.Enqueue(reviewAnime, reviewEpisode("1"), false)
	queued, _ := q.Enqueue(reviewAnime, reviewEpisode("2"), false)
	waitStatus(t, events, running.ID, "resolving")
	q.Close()
	for _, d := range q.List() {
		if d.Status != "interrupted" || d.Error != "" {
			t.Errorf("after closing, %s is %q with error %q; want interrupted without error", d.ID, d.Status, d.Error)
		}
	}
	reopened := New(db, nil, resolve, t.TempDir(), 1, func(domain.Download) {})
	defer reopened.Close()
	for _, d := range reopened.List() {
		if (d.ID == running.ID || d.ID == queued.ID) && (d.Status != "interrupted" || d.Error != "") {
			t.Errorf("after restart, %s is %q with error %q; want interrupted without error", d.ID, d.Status, d.Error)
		}
	}
}

func TestRetryRequeuesTheSameItem(t *testing.T) {
	db, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	resolve, calls := blockingResolver("1")
	events := make(chan domain.Download, 256)
	q := New(db, nil, resolve, t.TempDir(), 1, emitTo(events))
	defer q.Close()
	item, _ := q.Enqueue(reviewAnime, reviewEpisode("1"), false)
	failed := waitStatus(t, events, item.ID, "failed")
	if failed.Error == "" {
		t.Fatal("failed download has no error")
	}
	retried, err := q.Retry(item.ID)
	if err != nil || retried.ID != item.ID || retried.Status != "queued" || retried.Error != "" || retried.Percent != 0 {
		t.Fatalf("Retry = %+v, %v; want the same item queued with no error", retried, err)
	}
	waitStatus(t, events, item.ID, "failed")
	if calls.Load() != 2 || len(q.List()) != 1 {
		t.Fatalf("%d attempts and %d items; want 2 attempts of one item", calls.Load(), len(q.List()))
	}
	if _, err := q.Retry("missing"); err == nil {
		t.Fatal("retry of an unknown download succeeded")
	}
}

// actOn returns an emit callback that runs act inside the event, the first
// time a download reaches status, and a channel with act's result. Acting
// inside the event is the tightest case of a click as soon as the status shows.
func actOn(status string, act func(domain.Download) error) (func(domain.Download), <-chan error) {
	var once sync.Once
	result := make(chan error, 1)
	return func(d domain.Download) {
		if d.Status == status {
			once.Do(func() { result <- act(d) })
		}
	}, result
}

func waitResult(t *testing.T, result <-chan error) error {
	t.Helper()
	select {
	case err := <-result:
		return err
	case <-time.After(5 * time.Second):
		t.Fatal("the download did not reach the expected status")
		return nil
	}
}

// The worker frees its slot before it publishes the final status, so a
// "Tentar de novo" right after a failure shows up is accepted. The Windows CI
// of the v3.1.1 merge caught the old order: Retry ran between the "failed"
// event and the release of the slot, and refused the item.
func TestRetryWorksAsSoonAsTheFailureIsPublished(t *testing.T) {
	db, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	resolve, _ := blockingResolver("1")
	var q *Queue
	emit, retried := actOn("failed", func(d domain.Download) error {
		_, err := q.Retry(d.ID)
		return err
	})
	q = New(db, nil, resolve, t.TempDir(), 1, emit)
	defer q.Close()
	if _, err := q.Enqueue(reviewAnime, reviewEpisode("1"), false); err != nil {
		t.Fatal(err)
	}
	if err := waitResult(t, retried); err != nil {
		t.Fatalf("Retry as soon as the failure showed up: %v", err)
	}
}

// The same holds for a finished download: "Remover da lista" right after it
// completes removes it, and the store does not get it back.
func TestRemoveWorksAsSoonAsTheDownloadIsDone(t *testing.T) {
	db, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var q *Queue
	emit, removed := actOn("done", func(d domain.Download) error {
		_, err := q.Remove(d.ID)
		return err
	})
	q = New(db, nil, nil, t.TempDir(), 1, emit)
	defer q.Close()
	q.SetMangaDownloader(func(_ context.Context, _ domain.Manga, ch domain.Chapter, dir string, _ func(int, int)) (string, error) {
		path := filepath.Join(dir, ch.ID+".cbz")
		return path, os.WriteFile(path, []byte("fixture"), 0600)
	})
	if _, err := q.EnqueueManga(domain.Manga{ID: "m", Title: "Manga"}, domain.Chapter{ID: "1"}); err != nil {
		t.Fatal(err)
	}
	if err := waitResult(t, removed); err != nil {
		t.Fatalf("Remove as soon as the download finished: %v", err)
	}
	q.Close()
	stored, err := store.DecodeList[domain.Download](db, "downloads")
	if err != nil {
		t.Fatal(err)
	}
	if len(stored) != 0 || len(q.List()) != 0 {
		t.Fatalf("the store keeps %d downloads and the list %d; want none", len(stored), len(q.List()))
	}
}

func TestRetryReturnsTheItemAlreadyInProgress(t *testing.T) {
	db, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var first atomic.Bool
	resolve := func(ctx context.Context, _ domain.Anime, _ domain.Episode) ([]domain.Stream, error) {
		if !first.Swap(true) {
			return nil, errors.New("fonte indisponível")
		}
		<-ctx.Done()
		return nil, ctx.Err()
	}
	events := make(chan domain.Download, 256)
	q := New(db, nil, resolve, t.TempDir(), 1, emitTo(events))
	defer q.Close()
	old, _ := q.Enqueue(reviewAnime, reviewEpisode("1"), false)
	waitStatus(t, events, old.ID, "failed")
	current, _ := q.Enqueue(reviewAnime, reviewEpisode("1"), false)
	waitStatus(t, events, current.ID, "resolving")
	got, err := q.Retry(old.ID)
	if err != nil || got.ID != current.ID {
		t.Fatalf("Retry of the old item = %s, %v; want the item in progress %s", got.ID, err, current.ID)
	}
}

func TestRemoveDeletesOnlyFinishedItems(t *testing.T) {
	db, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	resolve, _ := blockingResolver("1", "3")
	events := make(chan domain.Download, 256)
	q := New(db, nil, resolve, t.TempDir(), 1, emitTo(events))
	defer q.Close()
	one, _ := q.Enqueue(reviewAnime, reviewEpisode("1"), false)
	waitStatus(t, events, one.ID, "failed")
	three, _ := q.Enqueue(reviewAnime, reviewEpisode("3"), false)
	waitStatus(t, events, three.ID, "failed")
	running, _ := q.Enqueue(reviewAnime, reviewEpisode("2"), false)
	waitStatus(t, events, running.ID, "resolving")

	if _, err := q.Remove(running.ID); err == nil {
		t.Fatal("removed a download in progress")
	}
	left, err := q.Remove(one.ID)
	if err != nil || len(left) != 2 {
		t.Fatalf("Remove = %d items, %v; want 2 items left", len(left), err)
	}
	left, err = q.ClearFinished()
	if err != nil || len(left) != 1 || left[0].ID != running.ID {
		t.Fatalf("ClearFinished = %+v, %v; want only the download in progress", left, err)
	}
	stored, err := store.DecodeList[domain.Download](db, "downloads")
	if err != nil {
		t.Fatal(err)
	}
	if len(stored) != 1 || stored[0].ID != running.ID {
		t.Fatalf("store keeps %d downloads; want only %s", len(stored), running.ID)
	}
}

func TestRestartRemovesPartialFilesOfInterruptedDownloads(t *testing.T) {
	db, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	dir := t.TempDir()
	item := domain.Download{ID: "abc123", Anime: reviewAnime, Episode: reviewEpisode("1"), Status: "downloading", Kind: "anime"}
	if err := db.Put("downloads", item.ID, item); err != nil {
		t.Fatal(err)
	}
	folder := filepath.Join(dir, "Frieren")
	if err := os.MkdirAll(folder, 0755); err != nil {
		t.Fatal(err)
	}
	partial := filepath.Join(folder, ".abc123.part.mkv")
	unknown := filepath.Join(folder, ".other.part.mkv")
	episode := filepath.Join(folder, "Frieren - S01E1-legendado.mkv")
	for _, path := range []string{partial, unknown, episode} {
		if err := os.WriteFile(path, []byte("data"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	q := New(db, nil, nil, dir, 1, func(domain.Download) {})
	defer q.Close()
	if _, err := os.Stat(partial); !os.IsNotExist(err) {
		t.Errorf("partial file of the interrupted download is still there (%v)", err)
	}
	for _, path := range []string{unknown, episode} {
		if _, err := os.Stat(path); err != nil {
			t.Errorf("%s was removed: %v", filepath.Base(path), err)
		}
	}
}

// One source that breaks in the middle must not end the download while another
// one has the episode.
func TestDownloadUsesTheNextSourceWhenOneFails(t *testing.T) {
	video := bytes.Repeat([]byte("v"), 4096)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "video/mp4")
		if r.URL.Path == "/broken" && r.Header.Get("Range") == "" {
			w.Header().Set("Content-Length", "9999")
			_, _ = w.Write(video)
			return
		}
		_, _ = w.Write(video)
	}))
	defer server.Close()
	for _, tc := range []struct {
		name, status string
		paths        []string
	}{
		{"second works", "done", []string{"/broken", "/good"}},
		{"none works", "failed", []string{"/broken", "/broken"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db, err := store.Open(t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			gateway, err := media.NewGateway()
			if err != nil {
				t.Fatal(err)
			}
			defer gateway.Close()
			resolve := func(context.Context, domain.Anime, domain.Episode) ([]domain.Stream, error) {
				var streams []domain.Stream
				for _, path := range tc.paths {
					streams = append(streams, domain.Stream{URL: server.URL + path, Kind: "file", Audio: "legendado"})
				}
				return streams, nil
			}
			finished := make(chan domain.Download, 4)
			q := New(db, gateway, resolve, t.TempDir(), 1, func(d domain.Download) {
				if !pending(d.Status) {
					finished <- d
				}
			})
			defer q.Close()
			if _, err = q.Enqueue(domain.Anime{ID: "a", Provider: "p", Title: "A"}, domain.Episode{ID: "e", Provider: "p", Season: 1, Number: 1}, false); err != nil {
				t.Fatal(err)
			}
			select {
			case d := <-finished:
				if d.Status != tc.status {
					t.Fatalf("status = %q (%s), want %q", d.Status, d.Error, tc.status)
				}
				if tc.status == "done" {
					if saved, err := os.ReadFile(d.Path); err != nil || !bytes.Equal(saved, video) {
						t.Fatalf("saved %d bytes, err=%v", len(saved), err)
					}
				}
			case <-time.After(10 * time.Second):
				t.Fatal("the download did not finish")
			}
		})
	}
}

// A computer can discard the connections the app makes to itself. The download
// must not depend on them, and its error must not carry a signed address.
func TestDirectDownloadWorksWithTheGatewayBlocked(t *testing.T) {
	video := []byte("video bytes")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Referer") != "https://source.test/" {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		_, _ = w.Write(video)
	}))
	defer server.Close()
	db, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	gateway, err := media.NewGateway()
	if err != nil {
		t.Fatal(err)
	}
	gateway.Close()
	q := New(db, gateway, nil, t.TempDir(), 1, func(domain.Download) {})
	defer q.Close()
	path := t.TempDir() + "/episode.mp4"
	stream := domain.Stream{URL: server.URL + "/a.mp4?token=secret", Kind: "file", Headers: map[string]string{"Referer": "https://source.test/"}}
	if err = q.direct(context.Background(), "id", stream, path); err != nil {
		t.Fatal(err)
	}
	if saved, _ := os.ReadFile(path); !bytes.Equal(saved, video) {
		t.Fatalf("saved %q", saved)
	}
	server.Close()
	if err = q.direct(context.Background(), "id", stream, path); err == nil || strings.Contains(err.Error(), "secret") {
		t.Fatalf("error = %v, want one without the address", err)
	}
}
