//go:build windows

package platform

import "golang.org/x/sys/windows"

// ShowError shows message in a native error box and returns when it is
// closed. The desktop app has no console, so without the box a failure before
// the window exists leaves nothing on screen.
func ShowError(title, message string) {
	t, err := windows.UTF16PtrFromString(title)
	if err != nil {
		return
	}
	m, err := windows.UTF16PtrFromString(message)
	if err != nil {
		return
	}
	_, _ = windows.MessageBox(0, m, t, windows.MB_OK|windows.MB_ICONERROR|windows.MB_SETFOREGROUND|windows.MB_TOPMOST)
}
