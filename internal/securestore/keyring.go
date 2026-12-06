//go:build !android

package securestore

import (
	"errors"

	"github.com/zalando/go-keyring"
)

const serviceName = "AnimeCaos"

type System struct{}

func (System) Get(key string) (string, error) {
	value, err := keyring.Get(serviceName, key)
	return value, normalizeKeyringError(err)
}

func (System) Set(key, value string) error {
	return normalizeKeyringError(keyring.Set(serviceName, key, value))
}

func (System) Delete(key string) error {
	return normalizeKeyringError(keyring.Delete(serviceName, key))
}

func normalizeKeyringError(err error) error {
	if errors.Is(err, keyring.ErrNotFound) || IsNotFound(err) {
		return ErrNotFound
	}
	return err
}
