package integrations

import (
	"context"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/henriqqw/animecaos/internal/netx"
	"github.com/henriqqw/animecaos/internal/securestore"
	"github.com/henriqqw/animecaos/internal/store"
)

type testCredentials struct {
	mu     sync.Mutex
	values map[string]string
	getErr error
	setErr error
}

func newTestCredentials() *testCredentials {
	return &testCredentials{values: map[string]string{}}
}

func (c *testCredentials) Get(key string) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.getErr != nil {
		return "", c.getErr
	}
	value, ok := c.values[key]
	if !ok {
		return "", securestore.ErrNotFound
	}
	return value, nil
}

func (c *testCredentials) Set(key, value string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.setErr != nil {
		return c.setErr
	}
	c.values[key] = value
	return nil
}

func (c *testCredentials) Delete(key string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if _, ok := c.values[key]; !ok {
		return securestore.ErrNotFound
	}
	delete(c.values, key)
	return nil
}

func newTestAccounts(db *store.Store, meta *Metadata) *Accounts {
	return NewAccountsWithCredentials(db, meta, newTestCredentials())
}

func TestSyncUpdatesMALListAtWatchThreshold(t *testing.T) {
	requests := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		if r.Method == http.MethodGet {
			if r.URL.Path != "/v2/anime/21" || r.URL.Query().Get("fields") != "my_list_status" {
				t.Errorf("unexpected progress lookup: %s %s", r.Method, r.URL.String())
			}
			json.NewEncoder(w).Encode(map[string]any{"my_list_status": map[string]any{"status": "watching", "num_episodes_watched": 6}})
			return
		}
		if r.Method != http.MethodPatch || r.URL.Path != "/v2/anime/21/my_list_status" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer access-token" {
			t.Errorf("authorization header = %q", got)
		}
		if got := r.Header.Get("X-MAL-CLIENT-ID"); got != "public-client" {
			t.Errorf("client id header = %q", got)
		}
		body, _ := io.ReadAll(r.Body)
		form, err := url.ParseQuery(string(body))
		if err != nil {
			t.Errorf("invalid form body: %v", err)
		}
		if form.Get("num_watched_episodes") != "7" || form.Get("status") != "watching" {
			t.Errorf("unexpected watching update: %v", form)
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	db, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := db.Put("auth", "mal", Token{Access: "access-token"}); err != nil {
		t.Fatal(err)
	}
	meta := NewMetadata(netx.New(), db)
	defer meta.Close()
	accounts := newTestAccounts(db, meta)
	accounts.Client.HTTP = server.Client()
	accounts.MALAPIBase = server.URL + "/v2/"
	accounts.MALGate.Interval = 0

	if err := accounts.Sync(context.Background(), "mal", "public-client", 21, 7, 24); err != nil {
		t.Fatal(err)
	}
	if requests != 2 {
		t.Fatalf("got %d requests, want a progress lookup and update", requests)
	}
}

func TestSyncMarksAniListCompleteOnlyAtFinalEpisode(t *testing.T) {
	requests := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		if r.Method != http.MethodPost || r.URL.Path != "/graphql" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer ani-token" {
			t.Errorf("authorization header = %q", got)
		}
		var body struct {
			Query     string         `json:"query"`
			Variables map[string]any `json:"variables"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("decode GraphQL request: %v", err)
		}
		if strings.Contains(body.Query, "SaveMediaListEntry") {
			if body.Variables["id"] != float64(11061) || body.Variables["ep"] != float64(148) || body.Variables["status"] != "COMPLETED" {
				t.Errorf("unexpected final-episode update: %+v", body)
			}
			json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{"SaveMediaListEntry": map[string]any{"id": 1, "progress": 148}}})
			return
		}
		if !strings.Contains(body.Query, "mediaListEntry") || body.Variables["id"] != float64(11061) {
			t.Errorf("unexpected current-progress query: %+v", body)
		}
		json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{"Media": map[string]any{"mediaListEntry": map[string]any{"progress": 147, "status": "CURRENT"}}}})
	}))
	defer server.Close()

	db, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := db.Put("auth", "anilist", Token{Access: "ani-token"}); err != nil {
		t.Fatal(err)
	}
	meta := NewMetadata(netx.New(), db)
	meta.URL = server.URL + "/graphql"
	meta.Gate.Interval = 0
	defer meta.Close()
	accounts := newTestAccounts(db, meta)

	if err := accounts.Sync(context.Background(), "anilist", "", 11061, 148, 148); err != nil {
		t.Fatal(err)
	}
	if requests != 2 {
		t.Fatalf("got %d requests, want a progress lookup and mutation", requests)
	}
}

func TestSyncDoesNotMoveMALProgressBackwards(t *testing.T) {
	requests := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		if r.Method != http.MethodGet {
			t.Errorf("progress must not be overwritten: %s %s", r.Method, r.URL.Path)
		}
		json.NewEncoder(w).Encode(map[string]any{"my_list_status": map[string]any{"status": "watching", "num_episodes_watched": 12}})
	}))
	defer server.Close()
	db, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := db.Put("auth", "mal", Token{Access: "access-token"}); err != nil {
		t.Fatal(err)
	}
	meta := NewMetadata(netx.New(), db)
	defer meta.Close()
	accounts := newTestAccounts(db, meta)
	accounts.Client.HTTP = server.Client()
	accounts.MALAPIBase = server.URL + "/v2"
	accounts.MALGate.Interval = 0
	if err := accounts.Sync(context.Background(), "mal", "public-client", 21, 7, 24); err != nil {
		t.Fatal(err)
	}
	if requests != 1 {
		t.Fatalf("got %d requests, want a lookup only", requests)
	}
}

func TestMALTokenExchangeUsesBasicClientAuthentication(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		want := "Basic " + base64.StdEncoding.EncodeToString([]byte("client-id:client-secret"))
		if got := r.Header.Get("Authorization"); got != want {
			t.Errorf("Authorization = %q, want %q", got, want)
		}
		body, _ := io.ReadAll(r.Body)
		form, err := url.ParseQuery(string(body))
		if err != nil {
			t.Errorf("invalid token form: %v", err)
		}
		if form.Get("client_id") != "client-id" || form.Get("code_verifier") != "pkce-verifier" || form.Get("grant_type") != "authorization_code" {
			t.Errorf("token exchange form is incomplete: %v", form)
		}
		json.NewEncoder(w).Encode(map[string]any{"access_token": "access", "refresh_token": "refresh", "expires_in": 3600})
	}))
	defer server.Close()
	db, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	meta := NewMetadata(netx.New(), db)
	defer meta.Close()
	meta.Client.HTTP = server.Client()
	accounts := newTestAccounts(db, meta)
	accounts.MALOAuthBase = server.URL
	if err := accounts.SetMALClientSecret("client-secret"); err != nil {
		t.Fatal(err)
	}
	configured, err := accounts.MALClientSecretConfigured()
	if err != nil || !configured {
		t.Fatal("stored MAL secret was not reported as configured")
	}
	var plainSecret string
	if err := db.Get("auth", malClientSecretKey, &plainSecret); !errors.Is(err, sql.ErrNoRows) {
		t.Fatal("MAL secret was written to SQLite instead of the credential vault")
	}
	token, err := accounts.exchange(context.Background(), url.Values{
		"client_id":     {"client-id"},
		"grant_type":    {"authorization_code"},
		"code":          {"authorization-code"},
		"code_verifier": {"pkce-verifier"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if token.Access != "access" || token.Refresh != "refresh" {
		t.Fatalf("unexpected token response: %+v", token)
	}
	if err := accounts.SetMALClientSecret(""); err != nil {
		t.Fatal(err)
	}
	configured, err = accounts.MALClientSecretConfigured()
	if err != nil || configured {
		t.Fatal("removed MAL secret still appears configured")
	}
}

func TestMALRefreshUsesBasicAuthenticationAndPreservesRefreshToken(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		want := "Basic " + base64.StdEncoding.EncodeToString([]byte("client-id:client-secret"))
		if got := r.Header.Get("Authorization"); got != want {
			t.Errorf("Authorization = %q, want %q", got, want)
		}
		body, _ := io.ReadAll(r.Body)
		form, err := url.ParseQuery(string(body))
		if err != nil {
			t.Errorf("invalid refresh form: %v", err)
		}
		if form.Get("client_id") != "client-id" || form.Get("grant_type") != "refresh_token" || form.Get("refresh_token") != "old-refresh" {
			t.Errorf("refresh form is incomplete: %v", form)
		}
		json.NewEncoder(w).Encode(map[string]any{"access_token": "new-access", "expires_in": 3600})
	}))
	defer server.Close()
	db, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := db.Put("auth", "mal", Token{Access: "old-access", Refresh: "old-refresh", Expires: 1}); err != nil {
		t.Fatal(err)
	}
	meta := NewMetadata(netx.New(), db)
	defer meta.Close()
	meta.Client.HTTP = server.Client()
	accounts := newTestAccounts(db, meta)
	accounts.MALOAuthBase = server.URL
	accounts.MALGate.Interval = 0
	if err := accounts.SetMALClientSecret("client-secret"); err != nil {
		t.Fatal(err)
	}

	token, err := accounts.token(context.Background(), "mal", "client-id")
	if err != nil {
		t.Fatal(err)
	}
	if token.Access != "new-access" || token.Refresh != "old-refresh" {
		t.Fatalf("unexpected refreshed token: %+v", token)
	}
}

func TestLegacyAccountCredentialsMigrateToVault(t *testing.T) {
	db, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	legacyToken := Token{Access: "migration-access", Refresh: "migration-refresh", Expires: 12345}
	if err := db.Put("auth", "mal", legacyToken); err != nil {
		t.Fatal(err)
	}
	if err := db.Put("auth", malClientSecretKey, "migration-secret"); err != nil {
		t.Fatal(err)
	}
	meta := NewMetadata(netx.New(), db)
	defer meta.Close()
	vault := newTestCredentials()
	accounts := NewAccountsWithCredentials(db, meta, vault)

	profiles := accounts.Profiles()
	if len(profiles) != 3 || !profiles[1].Connected {
		t.Fatalf("legacy MAL token was not migrated: %+v", profiles)
	}
	configured, err := accounts.MALClientSecretConfigured()
	if err != nil || !configured {
		t.Fatalf("legacy MAL secret migration status = %v, %v", configured, err)
	}
	var got Token
	if err := accounts.readCredential("oauth:mal", "mal", &got); err != nil || got != legacyToken {
		t.Fatalf("vault token = %+v, err=%v", got, err)
	}
	var storedSecret string
	if err := accounts.readCredential("mal-client-secret", malClientSecretKey, &storedSecret); err != nil || storedSecret != "migration-secret" {
		t.Fatalf("vault secret migration failed: configured value missing")
	}
	for _, key := range []string{"mal", malClientSecretKey} {
		var value json.RawMessage
		if err := db.Get("auth", key, &value); !errors.Is(err, sql.ErrNoRows) {
			t.Errorf("legacy credential %q remains in SQLite: %v", key, err)
		}
	}
}

func TestOAuthReturnToAppAcceptsOnlyTheFixedMobileCallback(t *testing.T) {
	accounts := &Accounts{ReturnToAppURL: "animecaos://oauth/complete"}
	if got := accounts.oauthReturnToApp(); got != "animecaos://oauth/complete" {
		t.Fatalf("valid app return URL rejected: %q", got)
	}
	for _, invalid := range []string{
		"https://example.org/",
		"animecaos://oauth/complete?token=secret",
		"animecaos://oauth.evil/complete",
		"animecaos://oauth/other",
		"animecaos://user@oauth/complete",
	} {
		accounts.ReturnToAppURL = invalid
		if got := accounts.oauthReturnToApp(); got != "" {
			t.Errorf("unsafe return URL accepted: %q", got)
		}
	}
}

func TestDiscordLoginUsesPKCEAndStoresProfile(t *testing.T) {
	var tokenRequests int
	var expectedChallenge atomic.Value
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/oauth2/token":
			tokenRequests++
			if err := r.ParseForm(); err != nil {
				t.Errorf("parse token form: %v", err)
			}
			if r.Form.Get("grant_type") != "authorization_code" || r.Form.Get("client_id") != DiscordClientID || r.Form.Get("code") != "discord-code" {
				t.Errorf("unexpected Discord token request: %v", r.Form)
			}
			challenge, _ := expectedChallenge.Load().(string)
			if r.Form.Get("code_verifier") == "" || pkceChallenge(r.Form.Get("code_verifier")) != challenge {
				t.Errorf("Discord token exchange did not prove the PKCE verifier")
			}
			json.NewEncoder(w).Encode(map[string]any{"access_token": "discord-access", "refresh_token": "discord-refresh", "expires_in": 3600})
		case r.Method == http.MethodGet && r.URL.Path == "/api/v10/users/@me":
			if r.Header.Get("Authorization") != "Bearer discord-access" {
				t.Errorf("Discord profile authorization = %q", r.Header.Get("Authorization"))
			}
			json.NewEncoder(w).Encode(map[string]any{"id": "123456789012345678", "username": "caosdev", "global_name": "Caos Dev", "avatar": "avatar-hash"})
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	addrProbe, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := addrProbe.Addr().(*net.TCPAddr).Port
	addrProbe.Close()
	redirect := fmt.Sprintf("http://127.0.0.1:%d/", port)

	db, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	meta := NewMetadata(netx.New(), db)
	defer meta.Close()
	accounts := newTestAccounts(db, meta)
	accounts.Client.HTTP = server.Client()
	accounts.DiscordOAuthBase = server.URL + "/oauth2"
	accounts.DiscordAuthorizeURL = server.URL + "/authorize"
	accounts.DiscordAPIBase = server.URL + "/api/v10"
	accounts.DiscordListenAddr = fmt.Sprintf("127.0.0.1:%d", port)
	accounts.DiscordRedirectURI = redirect
	accounts.ReturnToAppURL = "animecaos://oauth/complete"
	callbackPage := make(chan string, 1)
	accounts.Open = func(raw string) error {
		authorize, parseErr := url.Parse(raw)
		if parseErr != nil {
			return parseErr
		}
		query := authorize.Query()
		if query.Get("client_id") != DiscordClientID || query.Get("scope") != "identify" || query.Get("response_type") != "code" || query.Get("redirect_uri") != redirect || query.Get("code_challenge_method") != "S256" {
			t.Errorf("unexpected Discord authorization URL: %s", raw)
		}
		if len(query.Get("code_challenge")) != 43 {
			t.Errorf("invalid PKCE challenge length: %q", query.Get("code_challenge"))
		}
		expectedChallenge.Store(query.Get("code_challenge"))
		go func() {
			callback := redirect + "?" + url.Values{"code": {"discord-code"}, "state": {query.Get("state")}, "iss": {"https://discord.com"}}.Encode()
			client := &http.Client{Timeout: 5 * time.Second}
			response, requestErr := client.Get(callback)
			if requestErr != nil {
				t.Errorf("Discord callback request failed: %v", requestErr)
				return
			}
			body, readErr := io.ReadAll(response.Body)
			response.Body.Close()
			if readErr != nil {
				t.Errorf("read Discord callback page: %v", readErr)
				return
			}
			callbackPage <- string(body)
		}()
		return nil
	}

	profile, err := func() (Account, error) {
		err := accounts.Login(context.Background(), "discord", "")
		if err != nil {
			return Account{}, err
		}
		return accounts.Profile(context.Background(), "discord", "")
	}()
	if err != nil {
		t.Fatal(err)
	}
	select {
	case page := <-callbackPage:
		if !strings.Contains(page, `location.replace("animecaos://oauth/complete")`) {
			t.Fatalf("successful callback did not return to the app: %s", page)
		}
	case <-time.After(time.Second):
		t.Fatal("Discord callback page did not complete")
	}
	if tokenRequests != 1 || !profile.Connected || profile.ExternalID != "123456789012345678" || profile.Name != "Caos Dev" {
		t.Fatalf("Discord login/profile = %+v; token requests=%d", profile, tokenRequests)
	}
	if profile.Avatar != "https://cdn.discordapp.com/avatars/123456789012345678/avatar-hash.png?size=128" {
		t.Fatalf("Discord avatar = %q", profile.Avatar)
	}
	var stored Token
	if err := accounts.readCredential("oauth:discord", "discord", &stored); err != nil || stored.Access != "discord-access" || stored.Refresh != "discord-refresh" {
		t.Fatalf("Discord credential was not saved securely: %+v, %v", stored, err)
	}
}

func TestDiscordLoginReturnsPromptlyWhenUserDenies(t *testing.T) {
	probe, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := probe.Addr().(*net.TCPAddr).Port
	probe.Close()
	redirect := fmt.Sprintf("http://127.0.0.1:%d/", port)

	db, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	meta := NewMetadata(netx.New(), db)
	defer meta.Close()
	accounts := newTestAccounts(db, meta)
	accounts.DiscordListenAddr = fmt.Sprintf("127.0.0.1:%d", port)
	accounts.DiscordRedirectURI = redirect
	accounts.Open = func(raw string) error {
		authorize, parseErr := url.Parse(raw)
		if parseErr != nil {
			return parseErr
		}
		query := authorize.Query()
		go func() {
			callback := redirect + "?" + url.Values{
				"error": {"access_denied"},
				"state": {query.Get("state")},
				"iss":   {"https://discord.com"},
			}.Encode()
			response, requestErr := (&http.Client{Timeout: time.Second}).Get(callback)
			if requestErr == nil {
				response.Body.Close()
			}
		}()
		return nil
	}

	started := time.Now()
	err = accounts.Login(context.Background(), "discord", "")
	if err == nil || !strings.Contains(err.Error(), "cancelado pelo usuário") {
		t.Fatalf("denied Discord login error = %v", err)
	}
	if elapsed := time.Since(started); elapsed > time.Second {
		t.Fatalf("denied Discord login took %s; expected prompt completion", elapsed)
	}
}

func TestCredentialVaultFailurePreservesLegacyDataAndSurfacesError(t *testing.T) {
	db, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := db.Put("auth", "anilist", Token{Access: "still-in-db"}); err != nil {
		t.Fatal(err)
	}
	meta := NewMetadata(netx.New(), db)
	defer meta.Close()
	vault := newTestCredentials()
	vault.setErr = errors.New("vault locked")
	accounts := NewAccountsWithCredentials(db, meta, vault)

	profiles := accounts.Profiles()
	if profiles[0].Connected || profiles[0].Error == "" {
		t.Fatalf("vault migration failure was not shown to the user: %+v", profiles[0])
	}
	var legacy Token
	if err := db.Get("auth", "anilist", &legacy); err != nil || legacy.Access != "still-in-db" {
		t.Fatalf("legacy token was lost after vault failure: %+v, %v", legacy, err)
	}
}

func TestCredentialReadDoesNotFallbackWhenVaultIsUnavailable(t *testing.T) {
	db, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := db.Put("auth", "anilist", Token{Access: "plaintext-must-not-be-used"}); err != nil {
		t.Fatal(err)
	}
	meta := NewMetadata(netx.New(), db)
	defer meta.Close()
	vault := newTestCredentials()
	vault.getErr = errors.New("credential service unavailable")
	accounts := NewAccountsWithCredentials(db, meta, vault)

	profiles := accounts.Profiles()
	if profiles[0].Connected || profiles[0].Error == "" {
		t.Fatalf("vault outage was silently treated as a valid connection: %+v", profiles[0])
	}
	if _, err := accounts.token(context.Background(), "anilist", ""); err == nil {
		t.Fatal("token lookup fell back to plaintext SQLite while the vault was unavailable")
	}
}

func newLoginTestAccounts(t *testing.T) *Accounts {
	t.Helper()
	db, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	meta := NewMetadata(netx.New(), db)
	t.Cleanup(meta.Close)
	return newTestAccounts(db, meta)
}

// freeLoopbackAddress reserves an ephemeral IPv4 loopback port for a login
// callback listener started by the code under test.
func freeLoopbackAddress(t *testing.T) string {
	t.Helper()
	probe, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer probe.Close()
	return probe.Addr().String()
}

// AL-1 (docs/specs/oauth-account-login.md): AniList answers
// unsupported_grant_type when the implicit grant carries redirect_uri or
// state, so the URL has only the documented parameters.
func TestAniListLoginOpensDocumentedImplicitGrantURL(t *testing.T) {
	accounts := newLoginTestAccounts(t)
	accounts.AniListListenAddr = freeLoopbackAddress(t)
	browserStub := errors.New("browser handoff stubbed")
	var opened string
	accounts.Open = func(raw string) error {
		opened = raw
		return browserStub
	}

	if err := accounts.Login(context.Background(), "anilist", ""); !errors.Is(err, browserStub) {
		t.Fatalf("AniList login error = %v", err)
	}
	want := "https://anilist.co/api/v2/oauth/authorize?client_id=" + AniListClientID + "&response_type=token"
	if opened != want {
		t.Fatalf("AniList authorization URL = %q, want %q", opened, want)
	}
}

// AL-3, AL-4 and AL-5 (docs/specs/oauth-account-login.md): AniList no longer
// returns a state, so the callback page supplies the login state itself and
// only its POST completes the login.
func TestAniListLoginAcceptsTokenOnlyFromItsOwnCallbackPage(t *testing.T) {
	graphQL := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != "Bearer anilist-access" {
			t.Errorf("AniList profile authorization = %q", got)
		}
		json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{"Viewer": map[string]any{
			"id": 42, "name": "Fixture AniList", "avatar": map[string]string{"large": "https://fixture.invalid/avatar.png"},
			"statistics": map[string]any{"anime": map[string]int{"count": 3, "episodesWatched": 30, "minutesWatched": 720}},
		}}})
	}))
	defer graphQL.Close()
	accounts := newLoginTestAccounts(t)
	accounts.Meta.URL = graphQL.URL
	accounts.Meta.Gate.Interval = 0
	listenAddress := freeLoopbackAddress(t)
	accounts.AniListListenAddr = listenAddress
	browser := make(chan error, 1)
	accounts.Open = func(string) error {
		go func() { browser <- simulateAniListCallback("http://" + listenAddress) }()
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	loginErr := accounts.Login(ctx, "anilist", "")
	select {
	case browserErr := <-browser:
		if browserErr != nil {
			t.Fatalf("AniList callback: %v (login error: %v)", browserErr, loginErr)
		}
	case <-time.After(time.Second):
		t.Fatalf("AniList callback simulation did not run; login error: %v", loginErr)
	}
	if loginErr != nil {
		t.Fatal(loginErr)
	}
	var stored Token
	if err := accounts.readCredential("oauth:anilist", "anilist", &stored); err != nil || stored.Access != "anilist-access" {
		t.Fatalf("AniList token was not saved securely: %+v, %v", stored, err)
	}
	if minimum := time.Now().Add(364 * 24 * time.Hour).Unix(); stored.Expires < minimum {
		t.Fatalf("AniList token expiry = %d, want about one year", stored.Expires)
	}
	if profile := accounts.Profiles()[0]; !profile.Connected || profile.Name != "Fixture AniList" {
		t.Fatalf("AniList profile = %+v", profile)
	}
}

// simulateAniListCallback plays a page from another origin trying to deliver
// a token, then the browser that AniList sends back to the loopback page.
// JavaScript does not run here, so the last POST repeats what the page sends.
func simulateAniListCallback(callback string) error {
	client := &http.Client{Timeout: 5 * time.Second}
	for _, forged := range []url.Values{
		{"access_token": {"attacker-access"}},
		{"access_token": {"attacker-access"}, "state": {"forged-state"}},
	} {
		response, err := client.PostForm(callback+"/token", forged)
		if err != nil {
			return err
		}
		response.Body.Close()
		if response.StatusCode != http.StatusBadRequest {
			return fmt.Errorf("POST /token without the page state returned HTTP %d", response.StatusCode)
		}
	}
	response, err := client.Get(callback + "/")
	if err != nil {
		return err
	}
	page, err := io.ReadAll(response.Body)
	response.Body.Close()
	if err != nil {
		return err
	}
	if policy := response.Header.Get("Content-Security-Policy"); !strings.Contains(policy, "frame-ancestors 'none'") {
		return fmt.Errorf("callback page can be framed; Content-Security-Policy = %q", policy)
	}
	state, err := callbackPageState(string(page))
	if err != nil {
		return err
	}
	response, err = client.PostForm(callback+"/token", url.Values{"access_token": {"anilist-access"}, "state": {state}})
	if err != nil {
		return err
	}
	response.Body.Close()
	if response.StatusCode != http.StatusNoContent {
		return fmt.Errorf("POST /token with the page state returned HTTP %d", response.StatusCode)
	}
	return nil
}

// callbackPageState reads the login state that the AniList callback page
// embeds as `const s=<JSON string>;` for its POST /token.
func callbackPageState(page string) (string, error) {
	_, script, found := strings.Cut(page, "const s=")
	if !found {
		return "", errors.New("callback page does not embed the login state")
	}
	encoded, _, found := strings.Cut(script, ";")
	if !found {
		return "", errors.New("callback page login state is not terminated")
	}
	var state string
	if err := json.Unmarshal([]byte(encoded), &state); err != nil || state == "" {
		return "", fmt.Errorf("callback page login state %q is invalid: %v", encoded, err)
	}
	return state, nil
}

// MAL-1 (docs/specs/oauth-account-login.md): the registered MAL client answers
// invalid_client to a token exchange without a Client Secret, so the login
// stops before sending the user through an authorization that cannot finish.
func TestMALLoginWithoutClientSecretFailsBeforeOpeningBrowser(t *testing.T) {
	accounts := newLoginTestAccounts(t)
	opened := false
	accounts.Open = func(string) error {
		opened = true
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()

	err := accounts.Login(ctx, "mal", MALClientID)
	if opened {
		t.Fatal("MAL authorization opened although the token exchange requires a Client Secret")
	}
	if err == nil || !strings.Contains(err.Error(), "Client Secret") {
		t.Fatalf("MAL login without Client Secret error = %v", err)
	}
}

// MAL-2 (docs/specs/oauth-account-login.md): installations that still hold a
// legacy Client Secret keep the existing authorization flow.
func TestMALLoginWithLegacyClientSecretOpensAuthorization(t *testing.T) {
	accounts := newLoginTestAccounts(t)
	if err := accounts.SetMALClientSecret("legacy-secret"); err != nil {
		t.Fatal(err)
	}
	browserStub := errors.New("browser handoff stubbed")
	var opened string
	accounts.Open = func(raw string) error {
		opened = raw
		return browserStub
	}

	err := accounts.Login(context.Background(), "mal", MALClientID)
	if err != nil && strings.Contains(err.Error(), "127.0.0.1:9743") {
		t.Skipf("MAL callback port is busy on this machine: %v", err)
	}
	if !errors.Is(err, browserStub) {
		t.Fatalf("MAL login with legacy Client Secret error = %v", err)
	}
	if !strings.HasPrefix(opened, "https://myanimelist.net/v1/oauth2/authorize?") {
		t.Fatalf("MAL authorization URL = %q", opened)
	}
}
