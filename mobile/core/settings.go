package mobile

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/henriqqw/animecaos/internal/domain"
	"github.com/henriqqw/animecaos/mobile/bridge"
)

func (e *Engine) getMobileSettings(ctx context.Context, _ json.RawMessage) (any, *bridge.BridgeError) {
	if err := ctx.Err(); err != nil {
		return nil, cancelledError()
	}
	e.settingsMu.Lock()
	defer e.settingsMu.Unlock()
	if err := ctx.Err(); err != nil {
		return nil, cancelledError()
	}

	e.mu.Lock()
	dataStore, dataDir := e.store, e.dataDir
	e.mu.Unlock()
	if dataStore == nil {
		return nil, &bridge.BridgeError{Code: "engine_unavailable", Message: "dados mobile não inicializados"}
	}
	settings := dataStore.Defaults()
	settings.DownloadsDir = filepath.Join(dataDir, "downloads")
	settings.PlayerPath = ""
	settings.PlayerMode = mobilePlayerMode(settings.PlayerMode)
	settings.Discord = false
	settings.Width, settings.Height, settings.X, settings.Y = 0, 0, 0, 0
	return settings, nil
}

func (e *Engine) saveMobileSettings(ctx context.Context, raw json.RawMessage) (any, *bridge.BridgeError) {
	if err := ctx.Err(); err != nil {
		return nil, cancelledError()
	}
	var settings domain.Settings
	if err := json.Unmarshal(raw, &settings); err != nil {
		return nil, &bridge.BridgeError{Code: "invalid_arguments", Message: "configurações inválidas"}
	}
	if settings.Theme != "system" && settings.Theme != "light" && settings.Theme != "dark" {
		return nil, &bridge.BridgeError{Code: "invalid_arguments", Message: "tema inválido"}
	}
	if settings.UIScale < 1 || settings.UIScale > 1.5 {
		return nil, &bridge.BridgeError{Code: "invalid_arguments", Message: "escala deve ficar entre 1 e 1,5"}
	}
	if settings.Concurrent < 1 || settings.Concurrent > 5 {
		return nil, &bridge.BridgeError{Code: "invalid_arguments", Message: "downloads simultâneos: 1 a 5"}
	}
	if settings.AutoCloseMS < 0 || settings.AutoCloseMS > 60000 {
		return nil, &bridge.BridgeError{Code: "invalid_arguments", Message: "tempo de fechamento inválido"}
	}
	if settings.PlayerMode != "mpv" && settings.PlayerMode != "system" {
		return nil, &bridge.BridgeError{Code: "unsupported_capability", Message: "o player personalizado não está disponível no Android"}
	}
	if settings.Audio != "legendado" && settings.Audio != "dublado" {
		return nil, &bridge.BridgeError{Code: "invalid_arguments", Message: "preferência de áudio inválida"}
	}
	if settings.Discord {
		return nil, &bridge.BridgeError{Code: "unsupported_capability", Message: "a integração Discord ainda não está disponível no Android"}
	}

	e.settingsMu.Lock()
	defer e.settingsMu.Unlock()
	if err := ctx.Err(); err != nil {
		return nil, cancelledError()
	}
	e.mu.Lock()
	dataStore, dataDir := e.store, e.dataDir
	e.mu.Unlock()
	if dataStore == nil {
		return nil, &bridge.BridgeError{Code: "engine_unavailable", Message: "dados mobile não inicializados"}
	}
	settings.DownloadsDir = filepath.Join(dataDir, "downloads")
	settings.PlayerPath = ""
	settings.Discord = false
	settings.Width, settings.Height, settings.X, settings.Y = 0, 0, 0, 0
	if err := os.MkdirAll(settings.DownloadsDir, 0700); err != nil {
		return nil, &bridge.BridgeError{Code: "storage_error", Message: "não foi possível preparar a pasta privada de downloads"}
	}
	if err := dataStore.Put("settings", "app", settings); err != nil {
		return nil, &bridge.BridgeError{Code: "storage_error", Message: "não foi possível salvar as configurações"}
	}
	e.emitEvent("settings.updated", map[string]bool{"saved": true})
	return settings, nil
}

func mobilePlayerMode(mode string) string {
	if mode == "system" {
		return "system"
	}
	return "mpv"
}

func cancelledError() *bridge.BridgeError {
	return &bridge.BridgeError{Code: "cancelled", Message: "operação cancelada"}
}
