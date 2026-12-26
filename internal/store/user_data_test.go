package store

import (
	"testing"
	"time"
)

// HasUserData tells an install that was used before from a fresh one. Every
// desktop Open writes the migration markers, and app_state holds what the app
// writes about itself, so neither counts as use.
func TestHasUserDataIgnoresWhatEveryInstallWrites(t *testing.T) {
	db, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if used, err := db.HasUserData(); err != nil || used {
		t.Fatalf("fresh store: HasUserData = %v, %v; want false", used, err)
	}
	if err := db.Put("app_state", "whats_new_seen", "3.1.1"); err != nil {
		t.Fatal(err)
	}
	if used, _ := db.HasUserData(); used {
		t.Fatal("app_state counted as use")
	}
	if err := db.Put("history", "animefire:frieren", map[string]string{"title": "Frieren"}); err != nil {
		t.Fatal(err)
	}
	if used, err := db.HasUserData(); err != nil || !used {
		t.Fatalf("with history: HasUserData = %v, %v; want true", used, err)
	}
}

func TestHasUserDataCountsTheCache(t *testing.T) {
	db, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := db.CachePut("discover", map[string]string{"x": "y"}, time.Hour, time.Hour); err != nil {
		t.Fatal(err)
	}
	if used, err := db.HasUserData(); err != nil || !used {
		t.Fatalf("with cache: HasUserData = %v, %v; want true", used, err)
	}
}
