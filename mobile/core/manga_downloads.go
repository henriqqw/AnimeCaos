package mobile

import (
	"archive/zip"
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/henriqqw/animecaos/internal/domain"
	"github.com/henriqqw/animecaos/internal/store"
	"github.com/henriqqw/animecaos/mobile/bridge"
)

const mangaDownloadsBucket = "manga_downloads"

// mangaDownload is one chapter kept on the device as a CBZ, the format the
// desktop app uses. File is relative to the private manga folder.
type mangaDownload struct {
	Key       string         `json:"key"`
	Manga     domain.Manga   `json:"manga"`
	Chapter   domain.Chapter `json:"chapter"`
	Status    string         `json:"status"`
	Page      int            `json:"page"`
	Pages     int            `json:"pages"`
	File      string         `json:"file,omitempty"`
	Error     string         `json:"error,omitempty"`
	CreatedAt int64          `json:"createdAt"`
	UpdatedAt int64          `json:"updatedAt"`
}

func (e *Engine) mangaDir() string { return filepath.Join(e.dataDir, "manga") }

func (e *Engine) loadMangaDownloads() ([]mangaDownload, error) {
	items, err := store.DecodeList[mangaDownload](e.store, mangaDownloadsBucket)
	if err != nil {
		return nil, err
	}
	sort.SliceStable(items, func(i, j int) bool {
		if items[i].CreatedAt != items[j].CreatedAt {
			return items[i].CreatedAt < items[j].CreatedAt
		}
		return items[i].Key < items[j].Key
	})
	return items, nil
}

func (e *Engine) mangaDownloadList(_ context.Context, _ json.RawMessage) (any, *bridge.BridgeError) {
	items, err := e.loadMangaDownloads()
	if err != nil {
		return nil, retryable("download_unavailable", "não foi possível ler os capítulos baixados")
	}
	if items == nil {
		items = []mangaDownload{}
	}
	return items, nil
}

func (e *Engine) mangaDownloadEnqueue(ctx context.Context, raw json.RawMessage) (any, *bridge.BridgeError) {
	var args struct {
		Manga    *domain.Manga    `json:"manga"`
		Chapters []domain.Chapter `json:"chapters"`
	}
	if json.Unmarshal(raw, &args) != nil || args.Manga == nil || !validMangaID(args.Manga.ID) || strings.TrimSpace(args.Manga.Title) == "" ||
		len(args.Chapters) == 0 || len(args.Chapters) > maxDownloadEpisodes {
		return nil, bridgeFailure("invalid_arguments", "mangá e lista de capítulos válidos são obrigatórios")
	}
	for _, chapter := range args.Chapters {
		if !validMangaID(chapter.ID) {
			return nil, bridgeFailure("invalid_arguments", "capítulo inválido na lista de downloads")
		}
	}
	now := time.Now()
	e.mangaQueueMu.Lock()
	for i, chapter := range args.Chapters {
		var current mangaDownload
		if e.store.Get(mangaDownloadsBucket, chapter.ID, &current) == nil && current.Status != downloadStatusFailed {
			continue
		}
		// The offset keeps the order of the request in the queue.
		item := mangaDownload{Key: chapter.ID, Manga: *args.Manga, Chapter: chapter, Status: downloadStatusQueued, Pages: chapter.Pages, CreatedAt: now.UnixMilli() + int64(i), UpdatedAt: now.Unix()}
		if err := e.store.Put(mangaDownloadsBucket, item.Key, item); err != nil {
			e.mangaQueueMu.Unlock()
			return nil, retryable("download_write_failed", "não foi possível salvar o download")
		}
	}
	e.mangaQueueMu.Unlock()
	e.runMangaQueue()
	return e.mangaDownloadList(ctx, nil)
}

func (e *Engine) mangaDownloadRemove(ctx context.Context, raw json.RawMessage) (any, *bridge.BridgeError) {
	keys, failure := removalKeys(raw)
	if failure != nil {
		return nil, failure
	}
	e.mangaQueueMu.Lock()
	for _, key := range keys {
		var item mangaDownload
		if e.store.Get(mangaDownloadsBucket, key, &item) != nil {
			continue
		}
		if key == e.mangaActive && e.mangaCancel != nil {
			e.mangaCancel()
		}
		if err := e.store.Delete(mangaDownloadsBucket, key); err != nil {
			e.mangaQueueMu.Unlock()
			return nil, retryable("download_write_failed", "não foi possível remover o capítulo")
		}
		if path, ok := e.mangaFile(item); ok {
			_ = os.Remove(path)
			_ = os.Remove(filepath.Dir(path)) // only goes when it is empty
		}
	}
	e.mangaQueueMu.Unlock()
	return e.mangaDownloadList(ctx, nil)
}

// mangaFile is where the chapter is, refusing a record that points outside the
// private folder.
func (e *Engine) mangaFile(item mangaDownload) (string, bool) {
	if item.File == "" || !filepath.IsLocal(item.File) {
		return "", false
	}
	return filepath.Join(e.mangaDir(), item.File), true
}

// resumeMangaQueue puts back in the queue what the end of the process
// interrupted.
func (e *Engine) resumeMangaQueue() {
	items, err := e.loadMangaDownloads()
	if err != nil {
		return
	}
	pending := false
	for _, item := range items {
		if item.Status == downloadStatusDownloading {
			item.Status, item.Page = downloadStatusQueued, 0
			_ = e.store.Put(mangaDownloadsBucket, item.Key, item)
		}
		pending = pending || item.Status == downloadStatusQueued
	}
	if pending {
		e.runMangaQueue()
	}
}

// runMangaQueue downloads the queued chapters, one at a time to stay within
// the limits of MangaDex. Only one runner exists.
func (e *Engine) runMangaQueue() {
	e.mangaQueueMu.Lock()
	defer e.mangaQueueMu.Unlock()
	if e.mangaRunning {
		return
	}
	e.mangaRunning = true
	e.background(workManga, "mangaDownload.failed", func(ctx context.Context) error {
		for {
			item, itemCtx, done := e.nextMangaDownload(ctx)
			if done {
				return nil
			}
			path, err := e.mangas.Download(itemCtx, item.Manga, item.Chapter, e.mangaDir(), func(page, pages int) {
				item.Page, item.Pages = page, pages
				e.emitEvent("mangaDownload.changed", item)
			})
			e.finishMangaDownload(ctx, item, path, err)
		}
	})
}

func (e *Engine) nextMangaDownload(ctx context.Context) (mangaDownload, context.Context, bool) {
	e.mangaQueueMu.Lock()
	defer e.mangaQueueMu.Unlock()
	items, err := e.loadMangaDownloads()
	if err == nil && ctx.Err() == nil {
		for _, item := range items {
			if item.Status != downloadStatusQueued {
				continue
			}
			item.Status = downloadStatusDownloading
			if e.store.Put(mangaDownloadsBucket, item.Key, item) != nil {
				break
			}
			itemCtx, cancel := context.WithCancel(ctx)
			e.mangaActive, e.mangaCancel = item.Key, cancel
			e.emitEvent("mangaDownload.changed", item)
			return item, itemCtx, false
		}
	}
	e.mangaRunning = false
	return mangaDownload{}, nil, true
}

func (e *Engine) finishMangaDownload(ctx context.Context, item mangaDownload, path string, err error) {
	e.mangaQueueMu.Lock()
	defer e.mangaQueueMu.Unlock()
	e.mangaCancel()
	e.mangaActive, e.mangaCancel = "", nil
	var stored mangaDownload
	if e.store.Get(mangaDownloadsBucket, item.Key, &stored) != nil {
		// Removed while it was downloading.
		if err == nil {
			_ = os.Remove(path)
		}
		return
	}
	if ctx.Err() != nil {
		return // resumeMangaQueue picks it up at the next start
	}
	item.UpdatedAt = time.Now().Unix()
	if err == nil {
		item.File, err = filepath.Rel(e.mangaDir(), path)
	}
	if err == nil {
		// The page count of MangaDex can differ from what the file has.
		var pages []string
		if pages, err = chapterPages(path); err == nil {
			item.Pages, item.Page, item.Status, item.Error = len(pages), len(pages), downloadStatusCompleted, ""
			item.Chapter.Pages = len(pages)
		}
	}
	if err != nil {
		item.Status, item.Error = downloadStatusFailed, readableError(err)
	}
	_ = e.store.Put(mangaDownloadsBucket, item.Key, item)
	e.emitEvent("mangaDownload.changed", item)
}

// offlineChapter gives the file and the page names of a downloaded chapter.
func (e *Engine) offlineChapter(chapterID string) (string, []string, bool) {
	var item mangaDownload
	if e.store.Get(mangaDownloadsBucket, chapterID, &item) != nil || item.Status != downloadStatusCompleted {
		return "", nil, false
	}
	path, ok := e.mangaFile(item)
	if !ok {
		return "", nil, false
	}
	pages, err := chapterPages(path)
	return path, pages, err == nil
}

func chapterPages(path string) ([]string, error) {
	archive, err := zip.OpenReader(path)
	if err != nil {
		return nil, err
	}
	defer archive.Close()
	var names []string
	for _, file := range archive.File {
		if !file.FileInfo().IsDir() && strings.HasPrefix(file.Name, "page_") {
			names = append(names, file.Name)
		}
	}
	if len(names) == 0 {
		return nil, errors.New("capítulo baixado sem páginas")
	}
	sort.Strings(names)
	return names, nil
}
