package downloads

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/henriqqw/animecaos/internal/domain"
	"github.com/henriqqw/animecaos/internal/media"
	"github.com/henriqqw/animecaos/internal/netx"
	"github.com/henriqqw/animecaos/internal/platform"
	"github.com/henriqqw/animecaos/internal/store"
	"io"
	"math"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Resolver gives the streams of an episode, best first. The queue uses the next
// one when a stream fails.
type Resolver func(context.Context, domain.Anime, domain.Episode) ([]domain.Stream, error)
type MangaDownloader func(context.Context, domain.Manga, domain.Chapter, string, func(int, int)) (string, error)
type Queue struct {
	mu      sync.Mutex
	items   []domain.Download
	active  map[string]context.CancelFunc
	limit   int
	dir     string
	ctx     context.Context
	cancel  context.CancelFunc
	store   *store.Store
	gateway *media.Gateway
	resolve Resolver
	manga   MangaDownloader
	emit    func(domain.Download)
	stream  func(context.Context, string, map[string]string) (*http.Response, error)
	wg      sync.WaitGroup
}

func New(s *store.Store, g *media.Gateway, r Resolver, dir string, n int, emit func(domain.Download)) *Queue {
	ctx, cancel := context.WithCancel(context.Background())
	q := &Queue{active: map[string]context.CancelFunc{}, limit: n, dir: dir, ctx: ctx, cancel: cancel, store: s, gateway: g, resolve: r, emit: emit}
	client := netx.New()
	q.stream = client.Stream
	q.items, _ = store.DecodeList[domain.Download](s, "downloads")
	for i := range q.items {
		if pending(q.items[i].Status) {
			q.items[i].Status = "interrupted"
			s.Put("downloads", q.items[i].ID, q.items[i])
			removePartials(dir, q.items[i].ID)
		}
	}
	return q
}

// removePartials deletes the temporary files a download left when the app
// stopped without closing the queue (run names them .<id>.part<ext>).
func removePartials(dir, id string) {
	matches, _ := filepath.Glob(filepath.Join(dir, "*", "."+id+".part*"))
	for _, path := range matches {
		os.Remove(path)
	}
}
func (q *Queue) SetStreamClient(stream func(context.Context, string, map[string]string) (*http.Response, error)) {
	if stream != nil {
		q.stream = stream
	}
}
func pending(s string) bool { return s == "queued" || s == "resolving" || s == "downloading" }

// Active reports whether a download is queued, resolving or running. New marks
// these as interrupted when the app starts again, so a restart would cut them.
func (q *Queue) Active() bool {
	q.mu.Lock()
	defer q.mu.Unlock()
	for _, item := range q.items {
		if pending(item.Status) {
			return true
		}
	}
	return false
}
func (q *Queue) List() []domain.Download {
	q.mu.Lock()
	defer q.mu.Unlock()
	return append([]domain.Download{}, q.items...)
}
func (q *Queue) Configure(dir string, n int) {
	q.mu.Lock()
	q.dir = dir
	q.limit = max(1, min(5, n))
	q.mu.Unlock()
	q.schedule()
}
func (q *Queue) Enqueue(a domain.Anime, ep domain.Episode, force bool) (domain.Download, error) {
	q.mu.Lock()
	for _, item := range q.items {
		if item.Kind == "anime" && item.Episode.Key() == ep.Key() && pending(item.Status) {
			q.mu.Unlock()
			return item, nil
		}
		if !force && item.Kind == "anime" && item.Episode.Key() == ep.Key() && item.Status == "done" {
			if st, e := os.Stat(item.Path); e == nil && st.Size() > 0 {
				q.mu.Unlock()
				return item, nil
			}
		}
	}
	item := domain.Download{ID: media.ID(), Anime: a, Episode: ep, Status: "queued", Kind: "anime"}
	q.items = append(q.items, item)
	q.mu.Unlock()
	q.changed(item)
	q.schedule()
	return item, nil
}
func (q *Queue) SetMangaDownloader(download MangaDownloader) {
	q.mu.Lock()
	q.manga = download
	q.mu.Unlock()
}

func (q *Queue) EnqueueManga(m domain.Manga, ch domain.Chapter) (domain.Download, error) {
	q.mu.Lock()
	if q.manga == nil {
		q.mu.Unlock()
		return domain.Download{}, fmt.Errorf("serviço de mangás indisponível")
	}
	for _, item := range q.items {
		if item.Kind != "manga" || item.Chapter == nil || item.Chapter.ID != ch.ID {
			continue
		}
		if pending(item.Status) {
			q.mu.Unlock()
			return item, nil
		}
		if item.Status == "done" {
			if st, err := os.Stat(item.Path); err == nil && st.Size() > 0 {
				q.mu.Unlock()
				return item, nil
			}
		}
	}
	item := domain.Download{ID: media.ID(), Kind: "manga", Manga: &m, Chapter: &ch, Anime: domain.Anime{Title: m.Title, Cover: m.Cover}, Episode: domain.Episode{ID: ch.ID, Provider: "mangadex", Title: "Cap. " + ch.Number + " · " + ch.Title}, Status: "queued"}
	q.items = append(q.items, item)
	q.mu.Unlock()
	q.changed(item)
	q.schedule()
	return item, nil
}
func (q *Queue) Cancel(id string) {
	q.mu.Lock()
	var item domain.Download
	for i := range q.items {
		if q.items[i].ID == id && pending(q.items[i].Status) {
			q.items[i].Status = "cancelled"
			item = q.items[i]
			if cancel := q.active[id]; cancel != nil {
				cancel()
			}
			break
		}
	}
	q.mu.Unlock()
	if item.ID != "" {
		q.changed(item)
	}
	q.schedule()
}

// Close stops the workers and leaves every unfinished download interrupted:
// the user did not cancel them, and "Tentar de novo" starts them again.
func (q *Queue) Close() {
	q.mu.Lock()
	q.cancel()
	q.mu.Unlock()
	q.wg.Wait()
	q.mu.Lock()
	var stopped []domain.Download
	for i := range q.items {
		if pending(q.items[i].Status) {
			q.items[i].Status = "interrupted"
			stopped = append(stopped, q.items[i])
		}
	}
	q.mu.Unlock()
	for _, item := range stopped {
		q.store.Put("downloads", item.ID, item)
	}
}

// Retry puts a finished download back in the queue with the same record. If
// the same episode or chapter is already pending in another item, it returns
// that item instead, and a completed download whose file exists is returned
// as it is.
func (q *Queue) Retry(id string) (domain.Download, error) {
	q.mu.Lock()
	index := -1
	for i := range q.items {
		if q.items[i].ID == id {
			index = i
			break
		}
	}
	if index < 0 {
		q.mu.Unlock()
		return domain.Download{}, fmt.Errorf("download não encontrado")
	}
	item := q.items[index]
	if pending(item.Status) {
		q.mu.Unlock()
		return item, nil
	}
	if q.active[id] != nil {
		q.mu.Unlock()
		return item, fmt.Errorf("o download anterior ainda está terminando; tente de novo em instantes")
	}
	for _, other := range q.items {
		if other.ID != id && pending(other.Status) && sameWork(other, item) {
			q.mu.Unlock()
			return other, nil
		}
	}
	if item.Status == "done" {
		if st, err := os.Stat(item.Path); err == nil && st.Size() > 0 {
			q.mu.Unlock()
			return item, nil
		}
	}
	x := &q.items[index]
	x.Status, x.Percent, x.Speed, x.ETA, x.Error, x.Path = "queued", 0, "", "", "", ""
	item = *x
	q.mu.Unlock()
	q.changed(item)
	q.schedule()
	return item, nil
}

func sameWork(a, b domain.Download) bool {
	if a.Kind == "manga" || b.Kind == "manga" {
		return a.Kind == b.Kind && a.Chapter != nil && b.Chapter != nil && a.Chapter.ID == b.Chapter.ID
	}
	return a.Episode.Key() == b.Episode.Key()
}

// Remove takes a finished download out of the list and returns the list left.
// The downloaded file stays in the folder and in the library.
func (q *Queue) Remove(id string) ([]domain.Download, error) {
	q.mu.Lock()
	defer q.mu.Unlock()
	for i, item := range q.items {
		if item.ID != id {
			continue
		}
		if pending(item.Status) || q.active[id] != nil {
			return nil, fmt.Errorf("o download ainda está em andamento")
		}
		if err := q.store.Delete("downloads", id); err != nil {
			return nil, err
		}
		q.items = append(q.items[:i:i], q.items[i+1:]...)
		return append([]domain.Download{}, q.items...), nil
	}
	return nil, fmt.Errorf("download não encontrado")
}

// ClearFinished removes every finished download from the list and returns the
// downloads still queued or running.
func (q *Queue) ClearFinished() ([]domain.Download, error) {
	q.mu.Lock()
	defer q.mu.Unlock()
	var kept []domain.Download
	var failure error
	for _, item := range q.items {
		if failure == nil && !pending(item.Status) && q.active[item.ID] == nil {
			if failure = q.store.Delete("downloads", item.ID); failure == nil {
				continue
			}
		}
		kept = append(kept, item)
	}
	q.items = kept
	return append([]domain.Download{}, kept...), failure
}
func (q *Queue) changed(item domain.Download) {
	q.mu.Lock()
	for _, v := range q.items {
		if v.ID == item.ID {
			item = v
			break
		}
	}
	q.store.Put("downloads", item.ID, item)
	q.mu.Unlock()
	q.emit(item)
}
func (q *Queue) update(id string, fn func(*domain.Download)) {
	q.mu.Lock()
	var out domain.Download
	for i := range q.items {
		if q.items[i].ID == id && q.items[i].Status != "cancelled" {
			fn(&q.items[i])
			out = q.items[i]
			break
		}
	}
	q.mu.Unlock()
	if out.ID != "" {
		q.changed(out)
	}
}
func (q *Queue) schedule() {
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.ctx.Err() != nil {
		return
	}
	for len(q.active) < q.limit {
		idx := -1
		for i := range q.items {
			if q.items[i].Status == "queued" {
				idx = i
				break
			}
		}
		if idx < 0 {
			return
		}
		item := q.items[idx]
		q.items[idx].Status = "resolving"
		ctx, cancel := context.WithCancel(q.ctx)
		q.active[item.ID] = cancel
		dir := q.dir
		q.wg.Add(1)
		go func() {
			defer q.wg.Done()
			defer cancel()
			q.update(item.ID, func(x *domain.Download) { x.Status = "resolving" })
			path, e := q.run(ctx, item, dir)
			q.finish(ctx, item.ID, path, e)
			q.schedule()
		}()
	}
}

// finish frees the worker's slot and records how the attempt ended in one
// step, after run and its deferred cleanup have returned. Whoever sees the
// final status can then retry or remove the item at once; when the slot was
// freed after the event, a Retry in between was refused (Windows CI, v3.1.1).
// An item the user cancelled keeps "cancelled": Cancel already published it,
// and the slot held until here is what made Retry wait for the old worker.
func (q *Queue) finish(ctx context.Context, id, path string, err error) {
	q.mu.Lock()
	delete(q.active, id)
	var out domain.Download
	for i := range q.items {
		if q.items[i].ID != id {
			continue
		}
		x := &q.items[i]
		if x.Status != "cancelled" {
			switch {
			case err == nil:
				x.Status, x.Percent, x.Path = "done", 100, path
			case q.ctx.Err() != nil:
				// A cancelled queue context means the app is closing.
				x.Status, x.Error = "interrupted", ""
			case ctx.Err() != nil:
				x.Status, x.Error = "cancelled", ""
			default:
				x.Status, x.Error = "failed", err.Error()
			}
			out = *x
			q.store.Put("downloads", id, out)
		}
		break
	}
	q.mu.Unlock()
	if out.ID != "" {
		q.emit(out)
	}
}
func (q *Queue) run(ctx context.Context, item domain.Download, dir string) (string, error) {
	if item.Kind == "manga" {
		q.mu.Lock()
		download := q.manga
		q.mu.Unlock()
		if download == nil || item.Manga == nil || item.Chapter == nil {
			return "", fmt.Errorf("metadados do capítulo indisponíveis")
		}
		q.update(item.ID, func(x *domain.Download) { x.Status = "downloading" })
		started := time.Now()
		path, err := download(ctx, *item.Manga, *item.Chapter, dir, func(n, total int) {
			q.update(item.ID, func(x *domain.Download) {
				if total > 0 {
					x.Percent = float64(n) * 100 / float64(total)
				}
				x.Speed = fmt.Sprintf("%d/%d páginas", n, total)
				if n > 0 {
					x.ETA = formatETA(time.Since(started).Seconds() * float64(total-n) / float64(n))
				}
			})
		})
		if err != nil {
			return "", err
		}
		st, err := os.Stat(path)
		if err != nil {
			return "", err
		}
		if err = q.store.Put("local", path, domain.LocalFile{Path: path, Title: item.Manga.Title + " / " + item.Episode.Title, Cover: item.Manga.Cover, Kind: "manga", Size: st.Size()}); err != nil {
			return "", err
		}
		return path, nil
	}
	streams, err := q.resolve(ctx, item.Anime, item.Episode)
	if err != nil {
		return "", err
	}
	// The first failure is the one of the best source, and the one to show.
	failure := fmt.Errorf("nenhuma fonte de vídeo disponível para este episódio")
	for i, stream := range streams {
		path, err := q.episode(ctx, item, stream, dir)
		if err == nil || ctx.Err() != nil {
			return path, err
		}
		if i == 0 {
			failure = err
		}
		q.update(item.ID, func(x *domain.Download) { x.Percent, x.Speed, x.ETA = 0, "", "" })
	}
	return "", failure
}

// episode downloads item from one stream.
func (q *Queue) episode(ctx context.Context, item domain.Download, s domain.Stream, dir string) (string, error) {
	e := media.Validate(ctx, s)
	if e != nil {
		return "", e
	}
	s, e = media.Best(ctx, s)
	if e != nil {
		return "", e
	}
	folder := filepath.Join(dir, platform.SafeName(item.Anime.Title))
	if e = os.MkdirAll(folder, 0755); e != nil {
		return "", e
	}
	ext := ".mp4"
	if s.Kind == "hls" {
		ext = ".mkv"
	}
	name := fmt.Sprintf("%s - S%02dE%s-%s%s", platform.SafeName(item.Anime.Title), item.Episode.Season, strconv.FormatFloat(item.Episode.Number, 'f', -1, 64), platform.SafeName(s.Audio), ext)
	if item.Episode.Season <= 0 || item.Episode.Number <= 0 {
		seasonTag, episodeTag := "??", "??"
		if item.Episode.Season > 0 {
			seasonTag = fmt.Sprintf("%02d", item.Episode.Season)
		}
		if item.Episode.Number > 0 {
			episodeTag = strconv.FormatFloat(item.Episode.Number, 'f', -1, 64)
		}
		identity := sha256.Sum256([]byte(item.Episode.Key()))
		name = fmt.Sprintf("%s - S%sE%s-%x-%s%s", platform.SafeName(item.Anime.Title), seasonTag, episodeTag, identity[:4], platform.SafeName(s.Audio), ext)
	}
	dest := filepath.Join(folder, name)
	if existing, statErr := os.Stat(dest); statErr == nil {
		if existing.Size() > 0 {
			return dest, nil
		}
		if err := os.Remove(dest); err != nil {
			return "", fmt.Errorf("não foi possível substituir um arquivo vazio existente: %w", err)
		}
	}
	tmp := filepath.Join(folder, "."+item.ID+".part"+ext)
	defer os.Remove(tmp)
	q.update(item.ID, func(x *domain.Download) { x.Status = "downloading" })
	if s.Kind == "hls" {
		source, release := q.gateway.Open(s)
		e = q.hls(ctx, item.ID, source, tmp)
		release()
	} else {
		e = q.direct(ctx, item.ID, s, tmp)
	}
	if e != nil {
		return "", e
	}
	if ctx.Err() != nil {
		return "", ctx.Err()
	}
	st, e := os.Stat(tmp)
	if e != nil || st.Size() == 0 {
		return "", fmt.Errorf("download sem conteúdo")
	}
	if e = platform.Publish(tmp, dest); e != nil {
		return "", e
	}
	meta := domain.LocalFile{Path: dest, Title: item.Anime.Title, Episode: item.Episode.Number, Size: st.Size(), Cover: item.Anime.Cover, Kind: "anime"}
	q.store.Put("local", dest, meta)
	if b, err := json.Marshal(map[string]string{"anime": meta.Title, "cover_path": meta.Cover}); err == nil {
		os.WriteFile(filepath.Join(folder, platform.SafeName(meta.Title)+".meta.json"), b, 0600)
	}
	return dest, nil
}
func (q *Queue) direct(ctx context.Context, id string, s domain.Stream, path string) error {
	r, e := q.stream(ctx, s.URL, s.Headers)
	if e != nil {
		// The address can be signed, and the error is saved with the download.
		var failed *url.Error
		if errors.As(e, &failed) {
			return fmt.Errorf("falha de conexão: %w", failed.Err)
		}
		return e
	}
	defer r.Body.Close()
	if r.StatusCode != 200 {
		return fmt.Errorf("download HTTP %d", r.StatusCode)
	}
	f, e := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if e != nil {
		return e
	}
	defer f.Close()
	var total int64
	start := time.Now()
	last := start
	reported := -1
	buf := make([]byte, 128<<10)
	for {
		n, err := r.Body.Read(buf)
		if n > 0 {
			written, e := f.Write(buf[:n])
			if e != nil {
				return e
			}
			if written != n {
				return io.ErrShortWrite
			}
			total += int64(n)
			if percent, due := directProgress(total, r.ContentLength, reported, time.Since(last)); due {
				reported, last = percent, time.Now()
				q.update(id, func(x *domain.Download) {
					if r.ContentLength > 0 {
						x.Percent = float64(total) * 100 / float64(r.ContentLength)
					}
					if speed, ok := transferRate(total, time.Since(start)); ok {
						x.Speed = formatRate(speed)
						if r.ContentLength > 0 {
							x.ETA = formatETA(float64(r.ContentLength-total) / speed)
						}
					}
				})
			}
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
	}
	if r.ContentLength >= 0 && total != r.ContentLength {
		return io.ErrUnexpectedEOF
	}
	return f.Sync()
}
func (q *Queue) hls(ctx context.Context, id string, source media.Source, path string) error {
	bin, e := platform.Binary("ffmpeg")
	if e != nil {
		return e
	}
	duration := 0.0
	if probe, err := platform.Binary("ffprobe"); err == nil {
		pc, done := context.WithTimeout(ctx, 20*time.Second)
		command := exec.CommandContext(pc, probe, append(append([]string{"-v", "error"}, source.FFmpegArgs(probe)...), "-show_entries", "format=duration", "-of", "default=noprint_wrappers=1:nokey=1", source.URL)...)
		platform.HideConsole(command)
		if b, err := command.Output(); err == nil {
			duration, _ = strconv.ParseFloat(strings.TrimSpace(string(b)), 64)
		}
		done()
	}
	args := append([]string{"-nostdin", "-hide_banner", "-loglevel", "error", "-xerror"}, source.FFmpegArgs(bin)...)
	args = append(args, "-i", source.URL, "-map", "0:v:0?", "-map", "0:a:0?", "-c", "copy", "-progress", "pipe:1", "-n", path)
	cmd := exec.CommandContext(ctx, bin, args...)
	platform.HideConsole(cmd)
	out, e := cmd.StdoutPipe()
	if e != nil {
		return e
	}
	var errout strings.Builder
	cmd.Stderr = &errout
	if e = cmd.Start(); e != nil {
		return e
	}
	scanner := bufio.NewScanner(out)
	progress := newHLSProgress(duration, time.Now())
	for scanner.Scan() {
		if update, ok := progress.line(scanner.Text(), time.Now()); ok {
			q.update(id, update)
		}
	}
	if e = cmd.Wait(); e != nil {
		return fmt.Errorf("FFmpeg: %s (%w)", strings.TrimSpace(errout.String()), e)
	}
	return scanner.Err()
}

// Each published update writes SQLite and becomes a frontend event.
const unknownSizeProgressInterval = 2 * time.Second

// directProgress decides when a direct download publishes progress: once per
// whole percentage, or every unknownSizeProgressInterval while the size is
// unknown. It returns the whole percentage to remember (-1 when unknown).
func directProgress(total, length int64, reported int, sinceLast time.Duration) (int, bool) {
	if length <= 0 {
		return -1, sinceLast >= unknownSizeProgressInterval
	}
	percent := int(total * 100 / length)
	return percent, percent != reported
}

// transferRate is the average speed in bytes per second. The first chunk
// arrives milliseconds after the request, and dividing by that showed
// "+Inf MB/s", so there is no rate before a second of transfer.
func transferRate(total int64, elapsed time.Duration) (float64, bool) {
	if total <= 0 || elapsed < time.Second {
		return 0, false
	}
	return float64(total) / elapsed.Seconds(), true
}

func formatRate(bytesPerSecond float64) string {
	return fmt.Sprintf("%.1f MB/s", bytesPerSecond/(1<<20))
}

// formatETA writes the time left as the card shows it: "45 s", "2 min 10 s",
// "1 h 05 min".
func formatETA(seconds float64) string {
	total := int(math.Round(max(0, seconds)))
	switch {
	case total < 60:
		return fmt.Sprintf("%d s", total)
	case total < 3600:
		if total%60 == 0 {
			return fmt.Sprintf("%d min", total/60)
		}
		return fmt.Sprintf("%d min %d s", total/60, total%60)
	}
	if minutes := total % 3600 / 60; minutes > 0 {
		return fmt.Sprintf("%d h %02d min", total/3600, minutes)
	}
	return fmt.Sprintf("%d h", total/3600)
}

// hlsProgress turns ffmpeg -progress output into download updates. ffmpeg
// writes a block about twice a second, with total_size, out_time_us and speed
// on separate lines. The queue publishes once per whole percentage, or every
// unknownSizeProgressInterval when the duration is unknown. The speed comes
// from total_size: ffmpeg's own speed= is a multiple of real time ("23x"), not
// the MB/s that direct downloads show.
type hlsProgress struct {
	duration    float64
	started     time.Time
	bytes       int64
	reported    int
	speedShown  time.Time
	speedPosted bool
}

func newHLSProgress(duration float64, started time.Time) *hlsProgress {
	return &hlsProgress{duration: duration, started: started, reported: -1}
}

func (p *hlsProgress) rate(now time.Time) string {
	if speed, ok := transferRate(p.bytes, now.Sub(p.started)); ok {
		return formatRate(speed)
	}
	return ""
}

func (p *hlsProgress) line(text string, now time.Time) (func(*domain.Download), bool) {
	switch {
	case strings.HasPrefix(text, "total_size="):
		if n, err := strconv.ParseInt(strings.TrimPrefix(text, "total_size="), 10, 64); err == nil {
			p.bytes = n
		}
	case strings.HasPrefix(text, "speed="):
		if p.duration > 0 || (p.speedPosted && now.Sub(p.speedShown) < unknownSizeProgressInterval) {
			return nil, false
		}
		speed := p.rate(now)
		if speed == "" {
			return nil, false
		}
		p.speedShown, p.speedPosted = now, true
		return func(x *domain.Download) { x.Speed = speed }, true
	case strings.HasPrefix(text, "out_time_us=") && p.duration > 0:
		micros, _ := strconv.ParseFloat(strings.TrimPrefix(text, "out_time_us="), 64)
		seconds := micros / 1e6
		percent := min(99.9, seconds*100/p.duration)
		if int(percent) == p.reported {
			return nil, false
		}
		p.reported = int(percent)
		speed, elapsed, duration := p.rate(now), now.Sub(p.started).Seconds(), p.duration
		return func(x *domain.Download) {
			x.Percent = percent
			if speed != "" {
				x.Speed = speed
			}
			if seconds > 0 && elapsed >= 1 {
				x.ETA = formatETA(max(0, duration-seconds) * elapsed / seconds)
			}
		}, true
	}
	return nil, false
}
