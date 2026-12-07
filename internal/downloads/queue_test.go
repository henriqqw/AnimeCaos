package downloads

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/henriqqw/animecaos/internal/domain"
	"github.com/henriqqw/animecaos/internal/store"
)

func TestMangaQueueCancellationKeepsSlotUntilWorkerExits(t *testing.T) {
	db, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	q := New(db, nil, nil, t.TempDir(), 1, func(domain.Download) {})
	started := make(chan string, 4)
	release := make(chan struct{})
	q.SetMangaDownloader(func(ctx context.Context, m domain.Manga, ch domain.Chapter, dir string, p func(int, int)) (string, error) {
		started <- ch.ID
		if ch.ID == "first" {
			<-ctx.Done()
			<-release
			return "", ctx.Err()
		}
		p(1, 1)
		path := filepath.Join(dir, ch.ID+".cbz")
		return path, os.WriteFile(path, []byte("fixture"), 0600)
	})
	defer q.Close()
	m := domain.Manga{ID: "m", Title: "Manga"}
	first, err := q.EnqueueManga(m, domain.Chapter{ID: "first"})
	if err != nil {
		t.Fatal(err)
	}
	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("worker did not start")
	}
	duplicate, err := q.EnqueueManga(m, domain.Chapter{ID: "first"})
	if err != nil || duplicate.ID != first.ID {
		t.Fatal("duplicate queued")
	}
	second, err := q.EnqueueManga(m, domain.Chapter{ID: "second"})
	if err != nil {
		t.Fatal(err)
	}
	q.Cancel(first.ID)
	select {
	case <-started:
		t.Error("cancellation released concurrency slot before worker exit")
	case <-time.After(30 * time.Millisecond):
	}
	close(release)
	select {
	case got := <-started:
		if got != "second" {
			t.Error(got)
		}
	case <-time.After(time.Second):
		t.Fatal("next worker did not start")
	}
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		for _, item := range q.List() {
			if item.ID == second.ID && item.Status == "done" {
				var saved domain.Download
				if e := db.Get("downloads", item.ID, &saved); e != nil {
					t.Fatal(e)
				}
				if saved.Chapter == nil || saved.Chapter.ID != "second" {
					t.Fatal("chapter identity not persisted")
				}
				return
			}
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("chapter did not finish")
}

func TestRestartMarksPendingDownloadsInterrupted(t *testing.T) {
	db, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err = db.Put("downloads", "pending", domain.Download{ID: "pending", Kind: "manga", Status: "downloading", Chapter: &domain.Chapter{ID: "chapter"}}); err != nil {
		t.Fatal(err)
	}
	q := New(db, nil, nil, t.TempDir(), 1, func(domain.Download) {})
	defer q.Close()
	items := q.List()
	if len(items) != 1 || items[0].Status != "interrupted" || items[0].Chapter.ID != "chapter" {
		t.Fatalf("bad recovery: %+v", items)
	}
}

// A restart marks unfinished downloads as interrupted, so the updater waits for them.
func TestQueueActiveReportsOnlyUnfinishedDownloads(t *testing.T) {
	q := &Queue{}
	for _, status := range []string{"done", "error", "failed", "cancelled", "interrupted"} {
		q.items = []domain.Download{{ID: status, Status: status}}
		if q.Active() {
			t.Fatalf("Active() = true with a %q download", status)
		}
	}
	for _, status := range []string{"queued", "resolving", "downloading"} {
		q.items = []domain.Download{{ID: "done", Status: "done"}, {ID: status, Status: status}}
		if !q.Active() {
			t.Fatalf("Active() = false with a %q download", status)
		}
	}
}

// Each published update writes SQLite and becomes a frontend event.
func TestDirectProgressPublishesOncePerPercent(t *testing.T) {
	const size = 1 << 20
	reported, publications := -1, 0
	for read := int64(1000); read <= size+999; read += 1000 {
		total := min(read, size)
		if percent, due := directProgress(total, size, reported, 0); due {
			reported, publications = percent, publications+1
		}
	}
	if publications != 101 || reported != 100 {
		t.Fatalf("%d publications ending at %d%%, want 101 ending at 100%%", publications, reported)
	}
	if _, due := directProgress(5000, 0, -1, time.Second); due {
		t.Fatal("unknown size published before 2 s")
	}
	if _, due := directProgress(5000, 0, -1, 2*time.Second); !due {
		t.Fatal("unknown size did not publish after 2 s")
	}
}

// ffmpeg -progress writes total_size, out_time_us and speed on separate
// lines, about twice a second; the queue used to publish each of them.
func TestHLSProgressPublishesOncePerPercentWithTheLatestSpeed(t *testing.T) {
	start := time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC)
	progress := newHLSProgress(1440, start)
	var updates []domain.Download
	for block := 0; block <= 2880; block++ { // a block every half second of a 24-minute episode
		for _, line := range []string{
			fmt.Sprintf("total_size=%d", int64(block)*100_000),
			fmt.Sprintf("out_time_us=%d", int64(block)*500_000),
			fmt.Sprintf("speed=%.1fx", 8+float64(block%3)),
		} {
			if update, ok := progress.line(line, start.Add(time.Duration(block)*time.Second/16)); ok {
				var item domain.Download
				update(&item)
				updates = append(updates, item)
			}
		}
	}
	if len(updates) > 101 {
		t.Fatalf("%d updates for one episode, want at most one per whole percentage", len(updates))
	}
	last := updates[len(updates)-1]
	if last.Percent < 99 || last.Speed == "" {
		t.Fatalf("last update = %+v, want ~99.9%% with the latest speed", last)
	}

	unknown := newHLSProgress(0, start)
	unknown.line("total_size=31457280", start.Add(3*time.Second))
	if _, ok := unknown.line("speed=9.0x", start.Add(3*time.Second)); !ok {
		t.Fatal("first speed of a stream with unknown duration was not published")
	}
	if _, ok := unknown.line("speed=9.1x", start.Add(4*time.Second)); ok {
		t.Fatal("speed of a stream with unknown duration published again within 2 s")
	}
}

// DL-13 and DL-14: ffmpeg's speed= is a multiple of real time ("23x"); the
// card shows megabytes per second, as for direct files, and a readable ETA.
func TestHLSProgressReportsMegabytesPerSecond(t *testing.T) {
	start := time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC)
	progress := newHLSProgress(1440, start)
	if _, ok := progress.line("total_size=N/A", start); ok {
		t.Fatal("published an update without progress")
	}
	at := start.Add(2 * time.Second)
	progress.line("total_size=20971520", at)
	update, ok := progress.line("out_time_us=60000000", at)
	if !ok {
		t.Fatal("no update for 60 s of a 24-minute episode")
	}
	var item domain.Download
	update(&item)
	if item.Speed != "10.0 MB/s" || item.ETA != "46 s" {
		t.Fatalf("speed %q and ETA %q; want 10.0 MB/s and 46 s", item.Speed, item.ETA)
	}
	if _, ok := progress.line("speed=30.0x", at); ok {
		t.Fatal("ffmpeg's speed multiple produced an update")
	}

	unknown := newHLSProgress(0, start)
	unknown.line("total_size=31457280", start.Add(3*time.Second))
	update, ok = unknown.line("speed=9.0x", start.Add(3*time.Second))
	if !ok {
		t.Fatal("stream with unknown duration published no speed")
	}
	item = domain.Download{}
	update(&item)
	if item.Speed != "10.0 MB/s" {
		t.Fatalf("speed %q for 30 MiB in 3 s; want 10.0 MB/s", item.Speed)
	}
}

// DL-13: the first chunk of a direct download arrives a few milliseconds
// after the request; dividing by that showed "+Inf MB/s" and "Restam 0s".
func TestTransferRateWaitsForTheFirstSecond(t *testing.T) {
	for _, c := range []struct {
		total   int64
		elapsed time.Duration
	}{{4096, 0}, {4096, 999 * time.Millisecond}, {0, 2 * time.Second}} {
		if rate, ok := transferRate(c.total, c.elapsed); ok {
			t.Errorf("transferRate(%d, %s) = %v; want no rate yet", c.total, c.elapsed, rate)
		}
	}
	rate, ok := transferRate(10<<20, 2*time.Second)
	if !ok || formatRate(rate) != "5.0 MB/s" {
		t.Fatalf("10 MiB in 2 s = %v (%v); want 5.0 MB/s", formatRate(rate), ok)
	}
}

func TestFormatETA(t *testing.T) {
	for seconds, want := range map[float64]string{
		0: "0 s", 0.4: "0 s", 45: "45 s", 59.6: "1 min", 60: "1 min", 130: "2 min 10 s",
		3599: "59 min 59 s", 3600: "1 h", 3900: "1 h 05 min", 7322: "2 h 02 min",
	} {
		if got := formatETA(seconds); got != want {
			t.Errorf("formatETA(%v) = %q; want %q", seconds, got, want)
		}
	}
}
