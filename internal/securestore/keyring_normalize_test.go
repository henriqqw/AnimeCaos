//go:build !android

package securestore

import (
	"errors"
	"testing"

	"github.com/zalando/go-keyring"
)

// Callers compare with IsNotFound, so the keyring's own sentinel must map to
// ErrNotFound while every other error passes through unchanged.
func TestNormalizeKeyringError(t *testing.T) {
	if err := normalizeKeyringError(keyring.ErrNotFound); !errors.Is(err, ErrNotFound) || !IsNotFound(err) {
		t.Fatalf("keyring.ErrNotFound normalized to %v", err)
	}
	if err := normalizeKeyringError(nil); err != nil {
		t.Fatalf("nil normalized to %v", err)
	}
	unavailable := errors.New("secret service indisponível")
	if err := normalizeKeyringError(unavailable); !errors.Is(err, unavailable) || IsNotFound(err) {
		t.Fatalf("other error normalized to %v", err)
	}
}
