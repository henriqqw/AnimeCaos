//go:build !windows

package platform

// ShowError has no native box to use outside Windows; the caller's log is the
// only record there.
func ShowError(title, message string) {}
