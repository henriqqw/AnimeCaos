//go:build !android

package integrations

import "github.com/henriqqw/animecaos/internal/platform"

func defaultAccountsOpen() func(string) error { return platform.Open }
