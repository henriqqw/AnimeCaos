//go:build android

package integrations

import "errors"

func defaultAccountsOpen() func(string) error {
	return func(string) error { return errors.New("host Android não configurou a abertura de navegador OAuth") }
}
