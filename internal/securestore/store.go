package securestore

import (
	"errors"
	"fmt"
)

var (
	ErrNotFound    = errors.New("credential not found")
	ErrUnavailable = errors.New("operating-system credential store unavailable")
)

// Store is the small credential-vault contract used by account integrations.
type Store interface {
	Get(key string) (string, error)
	Set(key, value string) error
	Delete(key string) error
}

func IsNotFound(err error) bool { return errors.Is(err, ErrNotFound) }

func unavailable(operation string) error {
	return fmt.Errorf("%w: %s", ErrUnavailable, operation)
}
