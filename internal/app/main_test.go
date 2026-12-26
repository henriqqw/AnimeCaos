package app

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/henriqqw/animecaos/internal/integrations"
	"github.com/henriqqw/animecaos/internal/netx"
	"github.com/henriqqw/animecaos/internal/securestore"
	"github.com/henriqqw/animecaos/internal/store"
)

// emptyVault is a credential store with nothing in it.
type emptyVault struct{}

func (emptyVault) Get(string) (string, error) { return "", securestore.ErrNotFound }
func (emptyVault) Set(string, string) error   { return nil }
func (emptyVault) Delete(string) error        { return nil }

// TestMain keeps every test of this package away from the accounts in the
// credential vault of the computer running the tests. A test that ends a
// watched episode starts the AniList and MyAnimeList sync; with that vault,
// the sync would change the real lists of whoever runs the tests.
//
// It also keeps the tests away from aniskip.com: a test that plays an episode
// with a MyAnimeList ID starts the lookup of its skip times. A local server
// with no times answers instead; the skip tests point at their own server.
func TestMain(m *testing.M) {
	newAccounts = func(db *store.Store, meta *integrations.Metadata) *integrations.Accounts {
		return integrations.NewAccountsWithCredentials(db, meta, emptyVault{})
	}
	noTimes := httptest.NewServer(http.NotFoundHandler())
	newAniSkip = func(c *netx.Client, db *store.Store) *integrations.AniSkip {
		a := integrations.NewAniSkip(c, db)
		a.URL = noTimes.URL
		return a
	}
	code := m.Run()
	noTimes.Close()
	os.Exit(code)
}

func TestServiceAniSkipIsLocal(t *testing.T) {
	s, err := New(context.Background(), t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if !strings.HasPrefix(s.aniskip.URL, "http://127.0.0.1:") {
		t.Fatalf("a test service asks AniSkip at %s", s.aniskip.URL)
	}
}

func TestServiceAccountsUseTheEmptyVault(t *testing.T) {
	s, err := New(context.Background(), t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	for _, account := range s.accounts.Profiles() {
		if account.Connected {
			t.Fatalf("a test service reached a connected %s account", account.Provider)
		}
	}
}
