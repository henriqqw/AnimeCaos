package mobile

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/henriqqw/animecaos/internal/backup"
	"github.com/henriqqw/animecaos/internal/domain"
	"github.com/henriqqw/animecaos/mobile/bridge"
)

// forDevice replaces the settings that only make sense on a computer.
func (e *Engine) forDevice(v domain.Settings) domain.Settings {
	v.DownloadsDir = filepath.Join(e.dataDir, "downloads")
	v.PlayerPath = ""
	if v.PlayerMode != "system" {
		v.PlayerMode = "mpv"
	}
	if v.Audio != "legendado" && v.Audio != "dublado" {
		v.Audio = "legendado"
	}
	v.Discord = false
	v.Width, v.Height, v.X, v.Y = 0, 0, 0, 0
	return v
}

func (e *Engine) mobileSettings() domain.Settings {
	return e.forDevice(e.store.Defaults())
}

func (e *Engine) getMobileSettings(_ context.Context, _ json.RawMessage) (any, *bridge.BridgeError) {
	return e.mobileSettings(), nil
}

func (e *Engine) saveMobileSettings(ctx context.Context, raw json.RawMessage) (any, *bridge.BridgeError) {
	var settings domain.Settings
	if err := json.Unmarshal(raw, &settings); err != nil {
		return nil, bridgeFailure("invalid_arguments", "configurações inválidas")
	}
	if settings.SkipMode == "" {
		settings.SkipMode = "ask"
	}
	if err := backup.PreferencesOf(settings).Validate(); err != nil {
		return nil, bridgeFailure("invalid_arguments", readableError(err))
	}
	if settings.PlayerMode != "mpv" && settings.PlayerMode != "system" {
		return nil, bridgeFailure("unsupported_capability", "o player personalizado não está disponível no Android")
	}
	if settings.Audio != "legendado" && settings.Audio != "dublado" {
		return nil, bridgeFailure("invalid_arguments", "preferência de áudio inválida")
	}
	if settings.Discord {
		return nil, bridgeFailure("unsupported_capability", "a presença do Discord não está disponível no Android")
	}
	settings = e.forDevice(settings)
	e.settingsMu.Lock()
	defer e.settingsMu.Unlock()
	if ctx.Err() != nil {
		return nil, cancelledError()
	}
	if err := os.MkdirAll(settings.DownloadsDir, 0700); err != nil {
		return nil, bridgeFailure("storage_error", "não foi possível preparar a pasta privada de downloads")
	}
	if err := e.store.Put("settings", "app", settings); err != nil {
		return nil, bridgeFailure("storage_error", "não foi possível salvar as configurações")
	}
	e.emitEvent("settings.updated", map[string]bool{"saved": true})
	return settings, nil
}
