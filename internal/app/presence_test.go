package app

import (
	"context"
	"testing"

	"github.com/henriqqw/animecaos/internal/domain"
)

// The frontend reports routes through SetSection and the reader's page through
// SetReading; the Discord presence follows the reader only while it is open.
func TestReadingPresenceFollowsTheReader(t *testing.T) {
	s, err := New(context.Background(), t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	s.SetSection("reader")
	s.SetReading(&domain.ReadingActivity{Title: "Dandadan", Chapter: "Cap. 12", Cover: "https://uploads.mangadex.org/covers/a1/cover.jpg.256.jpg", Page: 4, Pages: 20})
	if got := s.discord.Activity(); got["details"] != "Dandadan" || got["state"] != "Cap. 12 · Página 5 de 20" {
		t.Fatalf("reading presence = %+v", got)
	}
	s.SetReading(nil)
	if got := s.discord.Activity(); got["details"] != "Lendo mangá" {
		t.Fatalf("after SetReading(nil) the presence is %+v; want the reader section", got)
	}
	s.SetReading(&domain.ReadingActivity{Title: "Dandadan", Page: 1, Pages: 20})
	s.SetSection("chapters")
	if got := s.discord.Activity(); got["details"] != "Escolhendo um capítulo" {
		t.Fatalf("after leaving the reader the presence is %+v; want the chapters section", got)
	}
}
