package app

import (
	"context"
	"strings"
	"testing"

	"github.com/henriqqw/animecaos/internal/domain"
	"github.com/henriqqw/animecaos/internal/store"
	"github.com/henriqqw/animecaos/internal/update"
)

// Tests for the "O que há de novo" state: it shows once after the installed
// version changes, never on a fresh install.

func openService(t *testing.T, dir string) *Service {
	t.Helper()
	s, err := New(context.Background(), dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func seedStore(t *testing.T, dir, bucket, key string, value any) {
	t.Helper()
	db, err := store.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := db.Put(bucket, key, value); err != nil {
		t.Fatal(err)
	}
}

func seenVersion(t *testing.T, s *Service) string {
	t.Helper()
	var seen string
	if err := s.db.Get("app_state", "whats_new_seen", &seen); err != nil {
		return ""
	}
	return seen
}

func TestWhatsNewStaysQuietOnAFreshInstall(t *testing.T) {
	s := openService(t, t.TempDir())
	defer s.Close()
	if got := s.Initial().WhatsNew; got != nil {
		t.Fatalf("fresh install shows %+v; want nothing", got)
	}
	if seen := seenVersion(t, s); seen != update.Version {
		t.Fatalf("fresh install recorded %q; want %q", seen, update.Version)
	}
}

// v3.1.1 and older have no record of the dialog: an install with any use
// came from one of them.
func TestWhatsNewShowsAfterUpdatingFromAVersionWithoutIt(t *testing.T) {
	dir := t.TempDir()
	seedStore(t, dir, "history", "animefire:frieren", domain.History{Anime: domain.Anime{Title: "Frieren"}})
	s := openService(t, dir)
	defer s.Close()
	got := s.Initial().WhatsNew
	if got == nil || got.Version != update.Version || got.Since != "" {
		t.Fatalf("WhatsNew = %+v; want version %s with no previous version", got, update.Version)
	}
	if seen := seenVersion(t, s); seen != "" {
		t.Fatalf("recorded %q before the person closed the dialog", seen)
	}
}

func TestWhatsNewShowsWhatChangedSinceTheLastSeenVersion(t *testing.T) {
	dir := t.TempDir()
	seedStore(t, dir, "app_state", "whats_new_seen", "3.0.0")
	s := openService(t, dir)
	defer s.Close()
	if got := s.Initial().WhatsNew; got == nil || got.Version != update.Version || got.Since != "3.0.0" {
		t.Fatalf("WhatsNew = %+v; want since 3.0.0", got)
	}
}

// Going from 3.2.0-rc1 to 3.2.0 is the same version for the person, and a
// downgrade has nothing new to show.
func TestWhatsNewIgnoresARehearsalOfTheSameVersionAndADowngrade(t *testing.T) {
	base := strings.SplitN(update.Version, "-", 2)[0]
	dir := t.TempDir()
	seedStore(t, dir, "app_state", "whats_new_seen", base+"-rc1")
	s := openService(t, dir)
	if got := s.Initial().WhatsNew; got != nil {
		t.Fatalf("after the rc the app shows %+v; want nothing", got)
	}
	if seen := seenVersion(t, s); seen != update.Version {
		t.Fatalf("after the rc the app recorded %q; want %q", seen, update.Version)
	}
	s.Close()

	older := t.TempDir()
	seedStore(t, older, "app_state", "whats_new_seen", "99.0.0")
	s = openService(t, older)
	defer s.Close()
	if got := s.Initial().WhatsNew; got != nil || seenVersion(t, s) != "99.0.0" {
		t.Fatalf("after a downgrade WhatsNew = %+v and seen = %q; want nothing and 99.0.0 kept", got, seenVersion(t, s))
	}
}

// Closing the dialog records the version. Initial is fetched again when the
// page reloads (a second instance reloads it), so the state clears at once.
func TestMarkWhatsNewSeenRecordsTheVersion(t *testing.T) {
	dir := t.TempDir()
	seedStore(t, dir, "app_state", "whats_new_seen", "3.0.0")
	s := openService(t, dir)
	if err := s.MarkWhatsNewSeen(); err != nil {
		t.Fatal(err)
	}
	if got := s.Initial().WhatsNew; got != nil {
		t.Fatalf("after closing, Initial still shows %+v", got)
	}
	if seen := seenVersion(t, s); seen != update.Version {
		t.Fatalf("recorded %q; want %q", seen, update.Version)
	}
	s.Close()
	again := openService(t, dir)
	defer again.Close()
	if got := again.Initial().WhatsNew; got != nil {
		t.Fatalf("next launch shows %+v; want nothing", got)
	}
}

// The release workflow hashes state.db after a first launch, applies an update
// of the same version and compares the hash after the second launch
// (deploy/go/verify-windows-install.ps1, verify-appimage.sh). Only the first
// launch of a version may write.
func TestSecondLaunchOfTheSameVersionWritesNothing(t *testing.T) {
	dir := t.TempDir()
	openService(t, dir).Close()
	db, err := store.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.DB.Exec(`UPDATE records SET updated = 0`); err != nil {
		t.Fatal(err)
	}
	db.Close()
	second := openService(t, dir)
	defer second.Close()
	rows, err := second.db.DB.Query(`SELECT bucket, key FROM records WHERE updated <> 0`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	for rows.Next() {
		var bucket, key string
		rows.Scan(&bucket, &key)
		t.Errorf("second launch wrote %s/%s", bucket, key)
	}
}
