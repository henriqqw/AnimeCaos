package mobile

import (
	"context"
	"encoding/json"
	"io/fs"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/henriqqw/animecaos/internal/update"
	"github.com/henriqqw/animecaos/mobile/bridge"
)

const latestReleaseURL = "https://api.github.com/repos/henriqqw/AnimeCaos/releases/latest"

func (e *Engine) health(_ context.Context, _ json.RawMessage) (any, *bridge.BridgeError) {
	e.emitEvent("system.health.checked", map[string]bool{"ready": true})
	return map[string]any{
		"ready":           true,
		"appVersion":      e.appVersion,
		"goVersion":       runtime.Version(),
		"contractVersion": bridge.ContractVersion,
	}, nil
}

type mobileUpdate struct {
	Current   string `json:"current"`
	Version   string `json:"version"`
	Available bool   `json:"available"`
	Notes     string `json:"notes"`
	URL       string `json:"url"`
}

// checkUpdate looks for a newer release that has an APK. The app does not
// install it: the browser downloads the file and Android asks for consent.
func (e *Engine) checkUpdate(ctx context.Context, _ json.RawMessage) (any, *bridge.BridgeError) {
	var release struct {
		Tag    string `json:"tag_name"`
		Notes  string `json:"body"`
		Assets []struct {
			Name string `json:"name"`
			URL  string `json:"browser_download_url"`
		} `json:"assets"`
	}
	if err := e.client.JSON(ctx, "GET", e.releaseURL, nil, nil, &release); err != nil {
		if ctx.Err() != nil {
			return nil, cancelledError()
		}
		return nil, retryable("update_unavailable", "não foi possível consultar as versões publicadas agora")
	}
	out := mobileUpdate{Current: e.appVersion, Version: strings.TrimPrefix(release.Tag, "v"), Notes: release.Notes}
	for _, asset := range release.Assets {
		if strings.HasSuffix(asset.Name, "-android.apk") {
			out.URL = asset.URL
		}
	}
	out.Available = out.URL != "" && e.appVersion != "" && update.Newer(out.Version, e.appVersion)
	return out, nil
}

// openLink opens one of the project's pages in the browser. The opener refuses
// any other address.
func (e *Engine) openLink(_ context.Context, raw json.RawMessage) (any, *bridge.BridgeError) {
	var args struct {
		URL string `json:"url"`
	}
	if json.Unmarshal(raw, &args) != nil || args.URL == "" {
		return nil, bridgeFailure("invalid_arguments", "endereço inválido")
	}
	if err := e.externalOpen.Open(args.URL); err != nil {
		return nil, bridgeFailure("link_unavailable", "não foi possível abrir o navegador")
	}
	return map[string]bool{"opened": true}, nil
}

type storageUsage struct {
	Cache  int64 `json:"cache"`
	Anime  int64 `json:"anime"`
	Manga  int64 `json:"manga"`
	Animes int   `json:"animes"`
	Mangas int   `json:"mangas"`
}

func (e *Engine) storage(_ context.Context, _ json.RawMessage) (any, *bridge.BridgeError) {
	var out storageUsage
	if err := e.store.DB.QueryRow(`SELECT COALESCE(SUM(LENGTH(value)),0) FROM cache`).Scan(&out.Cache); err != nil {
		return nil, retryable("storage_unavailable", "não foi possível medir o armazenamento")
	}
	episodes, err := loadDownloadItems(e.store)
	if err != nil {
		return nil, retryable("storage_unavailable", "não foi possível medir o armazenamento")
	}
	for _, item := range episodes {
		out.Anime += item.BytesDownloaded
		if item.Status == downloadStatusCompleted {
			out.Animes++
		}
	}
	chapters, err := e.loadMangaDownloads()
	if err != nil {
		return nil, retryable("storage_unavailable", "não foi possível medir o armazenamento")
	}
	for _, item := range chapters {
		if item.Status == downloadStatusCompleted {
			out.Mangas++
		}
	}
	_ = filepath.WalkDir(e.mangaDir(), func(_ string, entry fs.DirEntry, err error) error {
		if err == nil && !entry.IsDir() {
			if info, err := entry.Info(); err == nil {
				out.Manga += info.Size()
			}
		}
		return nil
	})
	return out, nil
}

func (e *Engine) clearCache(_ context.Context, _ json.RawMessage) (any, *bridge.BridgeError) {
	if _, err := e.store.DB.Exec(`DELETE FROM cache`); err != nil {
		return nil, retryable("cache_clear_failed", "não foi possível limpar o cache")
	}
	// The space only goes back to the device once the file is rewritten.
	_, _ = e.store.DB.Exec(`VACUUM`)
	e.emitEvent("system.cache.cleared", map[string]bool{"cleared": true})
	return map[string]bool{"cleared": true}, nil
}
