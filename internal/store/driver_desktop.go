//go:build !android

package store

import _ "modernc.org/sqlite"

func sqliteDriverName() string { return "sqlite" }
