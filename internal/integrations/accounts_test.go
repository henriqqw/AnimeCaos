package integrations

import (
	"context"
	"database/sql"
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
	mu        sync.Mutex
	values    map[string]string
	getErr    error
	setErr    error
	deleteErr error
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
	if c.deleteErr != nil {
		return c.deleteErr
	}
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

// MAL-2 (docs/specs/oauth-account-login.md): the public MAL client sends
// client_id in the body, with no client_secret and no Authorization header,
// even when a secret saved by an older version is still in the vault.
func TestMALTokenExchangeSendsPublicClientWithoutSecret(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != "" {
			t.Errorf("Authorization = %q, want none for a public client", got)
		}
		body, _ := io.ReadAll(r.Body)
		form, err := url.ParseQuery(string(body))
		if err != nil {
			t.Errorf("invalid token form: %v", err)
		}
		if form.Has("client_secret") {
			t.Errorf("token exchange sent client_secret: %v", form)
		}
		if form.Get("client_id") != "client-id" || form.Get("code") != "authorization-code" || form.Get("code_verifier") != "pkce-verifier" || form.Get("grant_type") != "authorization_code" {
			t.Errorf("token exchange form is incomplete: %v", form)
		}
		json.NewEncoder(w).Encode(map[string]any{"access_token": "access", "refresh_token": "refresh", "expires_in": 3600})
	}))
	defer server.Close()
	accounts := newLoginTestAccounts(t)
	accounts.Client.HTTP = server.Client()
	accounts.MALOAuthBase = server.URL
	if err := accounts.Credentials.Set("mal-client-secret", `"old-secret"`); err != nil {
		t.Fatal(err)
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
}

// MAL-2 (docs/specs/oauth-account-login.md): token renewal uses the same
// public-client request and keeps the refresh token when MAL omits it.
func TestMALRefreshSendsPublicClientAndPreservesRefreshToken(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != "" {
			t.Errorf("Authorization = %q, want none for a public client", got)
		}
		body, _ := io.ReadAll(r.Body)
		form, err := url.ParseQuery(string(body))
		if err != nil {
			t.Errorf("invalid refresh form: %v", err)
		}
		if form.Has("client_secret") || form.Get("client_id") != "client-id" || form.Get("grant_type") != "refresh_token" || form.Get("refresh_token") != "old-refresh" {
			t.Errorf("unexpected refresh form: %v", form)
		}
		json.NewEncoder(w).Encode(map[string]any{"access_token": "new-access", "expires_in": 3600})
	}))
	defer server.Close()
	accounts := newLoginTestAccounts(t)
	accounts.Client.HTTP = server.Client()
	accounts.MALOAuthBase = server.URL
	accounts.MALGate.Interval = 0
	if err := accounts.writeCredential("oauth:mal", "mal", Token{Access: "old-access", Refresh: "old-refresh", Expires: 1}); err != nil {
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
	meta := NewMetadata(netx.New(), db)
	defer meta.Close()
	vault := newTestCredentials()
	accounts := NewAccountsWithCredentials(db, meta, vault)

	profiles := accounts.Profiles()
	if len(profiles) != 3 || !profiles[1].Connected {
		t.Fatalf("legacy MAL token was not migrated: %+v", profiles)
	}
	var got Token
	if err := accounts.readCredential("oauth:mal", "mal", &got); err != nil || got != legacyToken {
		t.Fatalf("vault token = %+v, err=%v", got, err)
	}
	var value json.RawMessage
	if err := db.Get("auth", "mal", &value); !errors.Is(err, sql.ErrNoRows) {
		t.Errorf("legacy MAL token remains in SQLite: %v", err)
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

// MAL-1 (docs/specs/oauth-account-login.md): the public MAL client needs no
// Client Secret, so the login opens the PKCE authorization right away.
func TestMALLoginOpensPublicClientAuthorization(t *testing.T) {
	accounts := newLoginTestAccounts(t)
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
		t.Fatalf("MAL login error = %v", err)
	}
	authorize, err := url.Parse(opened)
	if err != nil || authorize.Scheme != "https" || authorize.Host != "myanimelist.net" || authorize.Path != "/v1/oauth2/authorize" {
		t.Fatalf("MAL authorization URL = %q", opened)
	}
	query := authorize.Query()
	if query.Get("client_id") != MALClientID || query.Get("response_type") != "code" || query.Get("redirect_uri") != "http://localhost:9743/" || query.Get("code_challenge_method") != "plain" || query.Get("state") == "" || len(query.Get("code_challenge")) < 43 {
		t.Fatalf("MAL authorization query = %v", query)
	}
}

// MAL-3 (docs/specs/oauth-account-login.md): a Client Secret saved by an older
// version is no longer used, so the MAL login removes it from the vault and
// from the legacy SQLite copy.
func TestMALLoginRemovesObsoleteClientSecret(t *testing.T) {
	accounts := newLoginTestAccounts(t)
	if err := accounts.Credentials.Set("mal-client-secret", `"old-secret"`); err != nil {
		t.Fatal(err)
	}
	if err := accounts.Store.Put("auth", malClientSecretKey, "old-secret"); err != nil {
		t.Fatal(err)
	}
	accounts.MALListenAddr = freeLoopbackAddress(t)
	browserStub := errors.New("browser handoff stubbed")
	accounts.Open = func(string) error { return browserStub }

	if err := accounts.Login(context.Background(), "mal", MALClientID); !errors.Is(err, browserStub) {
		t.Fatalf("MAL login error = %v", err)
	}
	if _, err := accounts.Credentials.Get("mal-client-secret"); !securestore.IsNotFound(err) {
		t.Fatalf("obsolete MAL secret is still in the vault: %v", err)
	}
	var legacy json.RawMessage
	if err := accounts.Store.Get("auth", malClientSecretKey, &legacy); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("obsolete MAL secret is still in SQLite: %v", err)
	}
}

// readCallbackState fetches the AniList callback page the way the browser does
// and returns the login state the page embeds for its POST /token.
func readCallbackState(client *http.Client, listenAddress string) (string, string, error) {
	response, err := client.Get("http://" + listenAddress + "/")
	if err != nil {
		return "", "", err
	}
	page, err := io.ReadAll(response.Body)
	response.Body.Close()
	if err != nil {
		return "", "", err
	}
	state, err := callbackPageState(string(page))
	return state, string(page), err
}

// A refusal must end the login at once instead of holding the login lock until
// the two-minute timeout.
func TestAniListLoginEndsPromptlyWhenUserDenies(t *testing.T) {
	accounts := newLoginTestAccounts(t)
	listenAddress := freeLoopbackAddress(t)
	accounts.AniListListenAddr = listenAddress
	accounts.Open = func(string) error {
		go func() {
			client := &http.Client{Timeout: 5 * time.Second}
			state, page, err := readCallbackState(client, listenAddress)
			if err != nil {
				t.Errorf("AniList callback page: %v", err)
				return
			}
			if !strings.Contains(page, "location.search") {
				t.Error("callback page does not forward query parameters such as error")
			}
			// The page posts the provider's error together with its own state.
			response, err := client.PostForm("http://"+listenAddress+"/token", url.Values{"error": {"access_denied"}, "state": {state}})
			if err != nil {
				t.Errorf("AniList refusal POST: %v", err)
				return
			}
			response.Body.Close()
			if response.StatusCode != http.StatusBadRequest {
				t.Errorf("AniList refusal POST returned HTTP %d", response.StatusCode)
			}
		}()
		return nil
	}
	started := time.Now()
	err := accounts.Login(context.Background(), "anilist", "")
	if err == nil || !strings.Contains(err.Error(), "login do AniList cancelado pelo usuário") {
		t.Fatalf("denied AniList login error = %v", err)
	}
	if elapsed := time.Since(started); elapsed > 2*time.Second {
		t.Fatalf("denied AniList login took %s; expected prompt completion", elapsed)
	}
}

func TestMALLoginEndsPromptlyWhenUserDenies(t *testing.T) {
	accounts := newLoginTestAccounts(t)
	listenAddress := freeLoopbackAddress(t)
	accounts.MALListenAddr = listenAddress
	_, port, _ := net.SplitHostPort(listenAddress)
	accounts.Open = func(raw string) error {
		authorize, err := url.Parse(raw)
		if err != nil {
			return err
		}
		query := authorize.Query()
		if got, want := query.Get("redirect_uri"), "http://localhost:"+port+"/"; got != want {
			t.Errorf("MAL redirect_uri = %q, want %q", got, want)
		}
		go func() {
			callback := "http://" + listenAddress + "/?" + url.Values{"error": {"access_denied"}, "state": {query.Get("state")}}.Encode()
			response, requestErr := (&http.Client{Timeout: 5 * time.Second}).Get(callback)
			if requestErr != nil {
				t.Errorf("MAL refusal callback: %v", requestErr)
				return
			}
			response.Body.Close()
		}()
		return nil
	}
	started := time.Now()
	err := accounts.Login(context.Background(), "mal", MALClientID)
	if err == nil || !strings.Contains(err.Error(), "login do MyAnimeList cancelado pelo usuário") {
		t.Fatalf("denied MAL login error = %v", err)
	}
	if elapsed := time.Since(started); elapsed > 2*time.Second {
		t.Fatalf("denied MAL login took %s; expected prompt completion", elapsed)
	}
}

// A DNS name rebound to 127.0.0.1 must not read the callback page, which holds
// the AniList login state.
func TestLoginCallbackRejectsForeignHost(t *testing.T) {
	accounts := newLoginTestAccounts(t)
	listenAddress := freeLoopbackAddress(t)
	accounts.AniListListenAddr = listenAddress
	_, port, _ := net.SplitHostPort(listenAddress)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	accounts.Open = func(string) error {
		go func() {
			defer cancel()
			client := &http.Client{Timeout: 5 * time.Second}
			for _, host := range []string{"rebind.attacker.example:" + port, "localhost:" + port, "127.0.0.1:" + port} {
				request, _ := http.NewRequest(http.MethodGet, "http://"+listenAddress+"/", nil)
				request.Host = host
				response, err := client.Do(request)
				if err != nil {
					t.Errorf("GET with Host %s: %v", host, err)
					return
				}
				page, _ := io.ReadAll(response.Body)
				response.Body.Close()
				foreign := strings.HasPrefix(host, "rebind.")
				if foreign && (response.StatusCode != http.StatusBadRequest || strings.Contains(string(page), "const s=")) {
					t.Errorf("foreign Host %s got HTTP %d with the page", host, response.StatusCode)
				}
				if !foreign && (response.StatusCode != http.StatusOK || !strings.Contains(string(page), "const s=")) {
					t.Errorf("loopback Host %s got HTTP %d without the page", host, response.StatusCode)
				}
			}
		}()
		return nil
	}
	if err := accounts.Login(ctx, "anilist", ""); err == nil || !strings.Contains(err.Error(), "cancelado") {
		t.Fatalf("login should end when the test cancels it: %v", err)
	}
}

func TestLoginRemovesCredentialWhenProfileFails(t *testing.T) {
	graphQL := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "indisponível", http.StatusServiceUnavailable)
	}))
	defer graphQL.Close()
	accounts := newLoginTestAccounts(t)
	accounts.Meta.URL = graphQL.URL
	accounts.Meta.Gate.Interval = 0
	listenAddress := freeLoopbackAddress(t)
	accounts.AniListListenAddr = listenAddress
	accounts.Open = func(string) error {
		go func() {
			client := &http.Client{Timeout: 5 * time.Second}
			state, _, err := readCallbackState(client, listenAddress)
			if err != nil {
				t.Errorf("AniList callback page: %v", err)
				return
			}
			response, err := client.PostForm("http://"+listenAddress+"/token", url.Values{"access_token": {"anilist-access"}, "state": {state}})
			if err != nil {
				t.Errorf("AniList token POST: %v", err)
				return
			}
			response.Body.Close()
			if response.StatusCode != http.StatusBadRequest {
				t.Errorf("token POST after a failed profile returned HTTP %d", response.StatusCode)
			}
		}()
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := accounts.Login(ctx, "anilist", ""); err == nil {
		t.Fatal("login must fail when the profile cannot be read")
	}
	var stored Token
	if err := accounts.readCredential("oauth:anilist", "anilist", &stored); err == nil {
		t.Fatalf("token kept after a failed profile: %+v", stored)
	}
	if profile := accounts.Profiles()[0]; profile.Connected {
		t.Fatalf("account shown as connected after a failed login: %+v", profile)
	}
}

// MAL-3 cleanup is best effort: a vault that refuses it must not block the login.
func TestMALLoginContinuesWhenObsoleteSecretCannotBeRemoved(t *testing.T) {
	accounts := newLoginTestAccounts(t)
	credentials := newTestCredentials()
	credentials.deleteErr = errors.New("cofre recusou a remoção")
	accounts.Credentials = credentials
	accounts.MALListenAddr = freeLoopbackAddress(t)
	browserStub := errors.New("browser handoff stubbed")
	accounts.Open = func(string) error { return browserStub }
	if err := accounts.Login(context.Background(), "mal", MALClientID); !errors.Is(err, browserStub) {
		t.Fatalf("a failed cleanup must not block the MAL login: %v", err)
	}
}

func TestLoginWithoutBrowserOpenerFails(t *testing.T) {
	accounts := newLoginTestAccounts(t)
	accounts.AniListListenAddr = freeLoopbackAddress(t)
	accounts.Open = nil
	if err := accounts.Login(context.Background(), "anilist", ""); err == nil || !strings.Contains(err.Error(), "navegador") {
		t.Fatalf("login without a browser opener = %v", err)
	}
}

func TestDiscordFailedExchangePageDoesNotClaimSuccess(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost && r.URL.Path == "/oauth2/token" {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			io.WriteString(w, `{"error":"invalid_grant"}`)
			return
		}
		t.Errorf("unexpected request after a refused exchange: %s %s", r.Method, r.URL)
		http.NotFound(w, r)
	}))
	defer server.Close()
	accounts := newLoginTestAccounts(t)
	accounts.DiscordOAuthBase = server.URL + "/oauth2"
	accounts.DiscordAuthorizeURL = server.URL + "/authorize"
	accounts.DiscordAPIBase = server.URL + "/api/v10"
	listenAddress := freeLoopbackAddress(t)
	accounts.DiscordListenAddr = listenAddress
	accounts.DiscordRedirectURI = "http://" + listenAddress + "/"
	accounts.ReturnToAppURL = "animecaos://oauth/complete"
	type callbackResult struct {
		status int
		body   string
	}
	callbackPage := make(chan callbackResult, 1)
	accounts.Open = func(raw string) error {
		authorize, err := url.Parse(raw)
		if err != nil {
			return err
		}
		go func() {
			callback := "http://" + listenAddress + "/?" + url.Values{"code": {"discord-code"}, "state": {authorize.Query().Get("state")}, "iss": {"https://discord.com"}}.Encode()
			response, requestErr := (&http.Client{Timeout: 5 * time.Second}).Get(callback)
			if requestErr != nil {
				t.Errorf("Discord callback: %v", requestErr)
				return
			}
			body, _ := io.ReadAll(response.Body)
			response.Body.Close()
			callbackPage <- callbackResult{response.StatusCode, string(body)}
		}()
		return nil
	}
	if err := accounts.Login(context.Background(), "discord", ""); err == nil {
		t.Fatal("Discord login must fail when the token exchange is refused")
	}
	select {
	case got := <-callbackPage:
		if got.status != http.StatusBadRequest || strings.Contains(got.body, "Conta conectada") || strings.Contains(got.body, "animecaos://") {
			t.Fatalf("failed Discord login page = HTTP %d %q", got.status, got.body)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("Discord callback page did not complete")
	}
}
