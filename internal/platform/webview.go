package platform

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/wailsapp/wails/v2/pkg/options/windows"
)

// The Windows package uses the WebView2 Evergreen Runtime installed on the
// system. Up to v3.1.x it shipped the Fixed Version 155.0.4283.62 in
// bin/webview2, so the profile of an upgraded install was last opened by that
// runtime.

// webViewUserDataDir is the folder that Wails hands to WebView2 when
// WebviewUserDataPath is empty: %APPDATA%\<executable name>. Setting it
// explicitly keeps the profile of earlier versions; WebView2 keeps the
// profile itself in the EBWebView subfolder.
func webViewUserDataDir(appData, executable string) string {
	return filepath.Join(appData, filepath.Base(executable))
}

// discardProfileFromNewerRuntime removes the WebView2 profile when the runtime
// that last opened it, recorded by Chromium in "EBWebView/Last Version", is
// newer than the installed one. Microsoft does not document opening a profile
// with an older runtime, and the Fixed Version shipped up to v3.1.x is newer
// than an Evergreen Runtime whose updates were blocked. The profile holds only
// interface preferences and caches; the app data lives in state.db. Without a
// readable version on either side the profile is kept.
func discardProfileFromNewerRuntime(userDataDir, installedVersion string) (bool, error) {
	profile := filepath.Join(userDataDir, "EBWebView")
	discarded := profile + ".discarded"
	// A removal interrupted on an earlier start.
	_ = os.RemoveAll(discarded)
	last, err := os.ReadFile(filepath.Join(profile, "Last Version"))
	if err != nil || !olderRuntime(installedVersion, string(last)) {
		return false, nil
	}
	// Renaming fails while a WebView2 process still has files open, which
	// leaves the profile whole for the next start.
	if err = os.Rename(profile, discarded); err != nil {
		return false, err
	}
	return true, os.RemoveAll(discarded)
}

// olderRuntime reports whether version a is older than version b. Both are
// Chromium versions such as "155.0.4283.62"; the WebView2 loader may append
// the channel name ("... beta"), which is ignored. An unreadable version is
// never older.
func olderRuntime(a, b string) bool {
	x, okA := parseRuntimeVersion(a)
	y, okB := parseRuntimeVersion(b)
	if !okA || !okB {
		return false
	}
	for i := range x {
		if x[i] != y[i] {
			return x[i] < y[i]
		}
	}
	return false
}

func parseRuntimeVersion(value string) ([4]int, bool) {
	var version [4]int
	fields := strings.Fields(value)
	if len(fields) == 0 {
		return version, false
	}
	parts := strings.Split(fields[0], ".")
	if len(parts) != len(version) {
		return version, false
	}
	for i, part := range parts {
		number, err := strconv.Atoi(part)
		if err != nil || number < 0 {
			return version, false
		}
		version[i] = number
	}
	return version, true
}

// webViewMessages translates the dialogs that Wails shows before the window
// exists: the WebView2 Runtime missing or older than the Wails minimum, and a
// WebView2 process that stopped. Wails uses this struct whole, so every field
// needs a text.
func webViewMessages() *windows.Messages {
	return &windows.Messages{
		InstallationRequired: "O AnimeCaos precisa do Microsoft Edge WebView2 Runtime, que não está instalado neste computador. Clique em OK para baixar e instalar. É preciso estar conectado à internet, e a instalação pode levar alguns minutos.",
		UpdateRequired:       "O Microsoft Edge WebView2 Runtime deste computador é antigo demais para o AnimeCaos. Clique em OK para baixar e instalar a versão atual. É preciso estar conectado à internet, e a instalação pode levar alguns minutos.",
		MissingRequirements:  "AnimeCaos: falta um componente do Windows",
		Webview2NotInstalled: "O Microsoft Edge WebView2 Runtime não está instalado.",
		Error:                "AnimeCaos: erro",
		FailedToInstall:      "Não foi possível instalar o Microsoft Edge WebView2 Runtime. Confira a conexão com a internet e abra o AnimeCaos de novo.",
		DownloadPage:         "O AnimeCaos precisa do Microsoft Edge WebView2 Runtime. Clique em OK para abrir a página de download. Versão mínima: ",
		PressOKToInstall:     " Clique em OK para instalar.",
		ContactAdmin:         "O AnimeCaos precisa do Microsoft Edge WebView2 Runtime. Peça a quem administra este computador para instalá-lo.",
		InvalidFixedWebview2: "O runtime do WebView2 indicado para o AnimeCaos não é válido.",
		WebView2ProcessCrash: "O processo do WebView2 parou, e o AnimeCaos precisa ser aberto de novo.",
	}
}
