package app

import (
	"context"
	"os"
	"testing"

	"github.com/henriqqw/animecaos/internal/integrations"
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
func TestMain(m *testing.M) {
	newAccounts = func(db *store.Store, meta *integrations.Metadata) *integrations.Accounts {
		return integrations.NewAccountsWithCredentials(db, meta, emptyVault{})
	}
	os.Exit(m.Run())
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
