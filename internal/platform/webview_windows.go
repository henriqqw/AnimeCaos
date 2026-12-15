//go:build windows

package platform

import (
	"fmt"
	"os"

	"github.com/wailsapp/go-webview2/webviewloader"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
)

// WebViewOptions configures Wails for the WebView2 Evergreen Runtime installed
// on the system. When the runtime is missing or older than the Wails minimum,
// Wails asks before the window opens to download Microsoft's bootstrapper and
// install it (the default -webview2 download strategy of cmd/package). The
// installer already tries that during setup.
func WebViewOptions() (*windows.Options, error) {
	executable, err := os.Executable()
	if err != nil {
		return nil, fmt.Errorf("localizar executável do AnimeCaos: %w", err)
	}
	userData := webViewUserDataDir(os.Getenv("APPDATA"), executable)
	if installed, err := webviewloader.GetAvailableCoreWebView2BrowserVersionString(""); err == nil {
		// Best effort: a profile still in use is kept, and the next start
		// tries again.
		_, _ = discardProfileFromNewerRuntime(userData, installed)
	}
	return &windows.Options{WebviewUserDataPath: userData, Messages: webViewMessages()}, nil
}
