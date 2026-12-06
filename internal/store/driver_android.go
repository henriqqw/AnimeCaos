//go:build android

package store

import _ "github.com/mattn/go-sqlite3"

func sqliteDriverName() string { return "sqlite3" }
