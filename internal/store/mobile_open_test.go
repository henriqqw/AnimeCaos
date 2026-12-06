package store

import (
	"os"
	"path/filepath"
	"testing"
)

func TestOpenMobileDoesNotImportDesktopLegacyFiles(t *testing.T) {
	dataDir := filepath.Join(t.TempDir(), "app-private", "mobile")
	if err := os.MkdirAll(dataDir, 0700); err != nil {
		t.Fatal(err)
	}
	legacyConfig := filepath.Join(dataDir, "config.json")
	if err := os.WriteFile(legacyConfig, []byte(`{"theme":"light"}`), 0600); err != nil {
		t.Fatal(err)
	}

	s, err := OpenMobile(dataDir)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()

	// ImportLegacy stores config.json keys in the legacy_config bucket.
	var theme string
	if err := s.Get("legacy_config", "theme", &theme); err == nil {
		t.Fatalf("OpenMobile importou configuração desktop sem autorização: %q", theme)
	}
	if _, err := os.Stat(legacyConfig); err != nil {
		t.Fatalf("arquivo de origem foi alterado: %v", err)
	}
	var marker bool
	if err := s.Get("migration", "python-v1", &marker); err == nil {
		t.Fatal("OpenMobile executou a migração de legado")
	}
}
