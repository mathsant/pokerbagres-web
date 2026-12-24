package transport

import (
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mathsant/pokerbagres-web/internal/account"
	"github.com/mathsant/pokerbagres-web/internal/account/googletest"
	"github.com/mathsant/pokerbagres-web/internal/dbtest"
	"github.com/mathsant/pokerbagres-web/internal/table"
	"github.com/mathsant/pokerbagres-web/internal/wallet"
)

// accountServer is a test server with accounts on, over Postgres and a fake
// Google. Refills and sessions follow its clock.
type accountServer struct {
	*testServer
	pool      *pgxpool.Pool
	store     *lossyStore
	google    *googletest.Issuer
	mail      *outbox
	passwords *account.Passwords
	logs      *syncBuffer

	mu      sync.Mutex
	now     time.Time
	deps    Deps
	handler http.Handler
}

// passwordsOff is a restart without email and password.
func (s *accountServer) passwordsOff() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.deps.Passwords = nil
	s.handler = Router(s.deps)
}

func (s *accountServer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	h := s.handler
	s.mu.Unlock()
	h.ServeHTTP(w, r)
}

func (s *accountServer) advance(d time.Duration) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.now = s.now.Add(d)
}

// lossyStore can lose the answer of the saves.
type lossyStore struct {
	table.Store
	mu   sync.Mutex
	lost bool
}

func (l *lossyStore) set(lost bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.lost = lost
}

func (l *lossyStore) SaveBetweenHands(ctx context.Context, s table.Snapshot) error {
	err := l.Store.SaveBetweenHands(ctx, s)
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.lost && err == nil {
		return context.DeadlineExceeded
	}
	return err
}

type syncBuffer struct {
	mu sync.Mutex
	b  strings.Builder
}

func (b *syncBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.b.Write(p)
}

func (b *syncBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.b.String()
}

func accountRules() table.Rules {
	r := publicRules()
	r.Accounts = true
	return r
}

func newAccountServer(t *testing.T) *accountServer {
	t.Helper()
	s := &accountServer{pool: dbtest.Schema(t, true), now: time.Now(), logs: &syncBuffer{}, mail: &outbox{}}
	log := slog.New(slog.NewJSONHandler(s.logs, nil))
	presence := account.NewPresence()
	now := func() time.Time {
		s.mu.Lock()
		defer s.mu.Unlock()
		return s.now
	}
	google := httptest.NewUnstartedServer(nil)
	s.google = googletest.New("http://" + google.Listener.Addr().String())
	google.Config.Handler = s.google.Handler()
	google.Start()
	t.Cleanup(google.Close)

	rules := accountRules()
	s.store = &lossyStore{Store: table.NewPgStore(s.pool)}
	reg := table.NewRegistry(s.store, rules, table.CryptoShuffle, log)
	reg.OnTournamentEnd(presence.Notify)
	srv := httptest.NewUnstartedServer(nil)
	sessions := account.NewSessions(s.pool, 30*24*time.Hour, now)
	accounts := account.NewService(s.pool, sessions, rules.AccountNickname, 15000, now)
	s.passwords = account.NewPasswords(accounts, s.mail, account.DefaultPasswordConfig(), testSecret, log)
	t.Cleanup(s.passwords.Wait)
	s.deps = Deps{
		Registry: reg, Rules: rules, CookieSecret: testSecret, Log: log,
		Ping:      func(context.Context) error { return nil },
		Sessions:  sessions,
		Accounts:  accounts,
		Passwords: s.passwords,
		Presence:  presence,
		Google: account.NewGoogle(account.GoogleConfig{
			ClientID: "me", ClientSecret: "client-secret", Issuer: s.google.URL,
			RedirectURL: "http://" + srv.Listener.Addr().String() + "/api/auth/google/callback",
		}),
		Wallets: wallet.NewService(s.pool, wallet.DefaultConfig(), now),
	}
	s.handler = Router(s.deps)
	srv.Config.Handler = s
	srv.Start()
	t.Cleanup(func() {
		srv.Close()
		reg.Shutdown(context.Background())
	})
	s.testServer = &testServer{Server: srv, reg: reg}
	return s
}

// get does not follow redirects and returns the answer.
func (s *accountServer) get(t *testing.T, c *http.Client, path string) *http.Response {
	t.Helper()
	stay := *c
	stay.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	resp, err := stay.Get(s.URL + path)
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	return resp
}

// signIn goes through Google as person ("" cancels) and returns where the
// browser lands.
func (s *accountServer) signIn(t *testing.T, c *http.Client, person, returnTo string) string {
	t.Helper()
	return s.get(t, c, s.toCallback(t, c, person, returnTo)).Header.Get("Location")
}

// toCallback returns the path that Google sends the browser to.
func (s *accountServer) toCallback(t *testing.T, c *http.Client, person, returnTo string) string {
	t.Helper()
	resp := s.get(t, c, "/api/auth/google?returnTo="+url.QueryEscape(returnTo))
	if resp.StatusCode != http.StatusFound {
		t.Fatalf("begin login: %d", resp.StatusCode)
	}
	back, err := googletest.SignIn(resp.Header.Get("Location"), person)
	if err != nil {
		t.Fatal(err)
	}
	return "/api/auth/google/callback?" + back.Encode()
}

// player returns a browser signed in to a new account.
func (s *accountServer) player(t *testing.T, nick string) *http.Client {
	t.Helper()
	c := s.client(t)
	s.signIn(t, c, strings.ToLower(nick), "/")
	var me Me
	if st := call(t, c, "POST", s.URL+"/api/account", NicknameRequest{Nickname: nick}, &me); st != 201 || me.Account.Nickname != nick || me.Balance != 15000 {
		t.Fatalf("new account: %d %+v", st, me)
	}
	return c
}

func (s *accountServer) me(t *testing.T, c *http.Client) Me {
	t.Helper()
	var me Me
	if st := call(t, c, "GET", s.URL+"/api/me", nil, &me); st != 200 {
		t.Fatalf("me: %d", st)
	}
	return me
}

func (s *accountServer) rows(t *testing.T, relation string) (n int) {
	t.Helper()
	if err := s.pool.QueryRow(t.Context(), "SELECT count(*) FROM "+relation).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// wantError checks the status and code of a refusal.
func wantError(t *testing.T, c *http.Client, method, url string, body any, status int, code string) ErrorResponse {
	t.Helper()
	var e ErrorResponse
	if st := call(t, c, method, url, body, &e); st != status || e.Error != code {
		t.Fatalf("%s %s: %d %q, want %d %q", method, url, st, e.Error, status, code)
	}
	return e
}

func TestLogin(t *testing.T) {
	s := newAccountServer(t)
	c := s.client(t)
	if to := s.signIn(t, c, "", "/m/ABCDEFGH"); to != "/m/ABCDEFGH?login=cancelled" {
		t.Fatalf("cancelled: %q", to)
	}
	if to := s.signIn(t, c, "ana", "/m/ABCDEFGH"); to != "/signup?returnTo=%2Fm%2FABCDEFGH" {
		t.Fatalf("first time: %q", to)
	}
	if n := s.rows(t, "accounts"); n != 0 {
		t.Fatalf("%d accounts before a nickname was chosen", n)
	}
	if st := call(t, c, "POST", s.URL+"/api/account", NicknameRequest{Nickname: "Ana"}, nil); st != 201 {
		t.Fatalf("create: %d", st)
	}
	other := s.client(t)
	if to := s.signIn(t, other, "ana", "/wallet"); to != "/wallet" {
		t.Fatalf("known: %q", to)
	}
	if me := s.me(t, other); me.Account != (AccountInfo{Nickname: "Ana", Email: "ana@example.com", HasGoogle: true}) || me.Balance != 15000 {
		t.Fatalf("me = %+v", me)
	}
	if to := s.signIn(t, other, "ana", "https://evil.example/"); to != "/" {
		t.Fatalf("another site: %q", to)
	}
	if to := s.get(t, s.client(t), "/api/auth/google/callback?state=x&code=y").Header.Get("Location"); to != "/?login=failed" {
		t.Fatalf("no attempt: %q", to)
	}
	// The same answer of Google twice, and the one of someone else's attempt.
	back := s.toCallback(t, c, "ana", "/new")
	if to := s.get(t, c, back).Header.Get("Location"); to != "/new" {
		t.Fatalf("login: %q", to)
	}
	if to := s.get(t, c, back).Header.Get("Location"); to != "/?login=failed" {
		t.Fatalf("repeated: %q", to)
	}
	back = s.toCallback(t, c, "ana", "/new")
	s.toCallback(t, other, "ana", "/new")
	if to := s.get(t, other, back).Header.Get("Location"); to != "/new?login=failed" {
		t.Fatalf("attempt of another browser: %q", to)
	}
	s.google.Tamper = func(claims map[string]any) { claims["nonce"] = "other" }
	if to := s.signIn(t, c, "ana", "/new"); to != "/new?login=failed" {
		t.Fatalf("wrong nonce: %q", to)
	}
}

func TestLoginCookies(t *testing.T) {
	s := newAccountServer(t)
	c := s.client(t)
	for _, path := range []string{"/api/auth/google", s.toCallback(t, c, "ana", "/")} {
		for _, ck := range s.get(t, c, path).Cookies() {
			if !ck.HttpOnly || ck.SameSite != http.SameSiteLaxMode || ck.Path != "/" || ck.MaxAge == 0 {
				t.Errorf("%s: cookie %+v", path, ck)
			}
		}
	}
}

func TestLogout(t *testing.T) {
	s := newAccountServer(t)
	ana := s.player(t, "Ana")
	phone := s.client(t)
	s.signIn(t, phone, "ana", "/")
	for range 2 { // the second time there is no session, and it is fine
		if st := call(t, ana, "POST", s.URL+"/api/auth/logout", nil, nil); st != 204 {
			t.Fatalf("logout: %d", st)
		}
	}
	if _, body := raw(t, ana, "GET", s.URL+"/api/me", nil); strings.TrimSpace(body) != `{"account":null}` {
		t.Fatalf("me after logout: %s", body)
	}
	if s.me(t, phone).Account.Nickname != "Ana" {
		t.Fatal("the other device was signed out")
	}
	s.advance(31 * 24 * time.Hour)
	wantError(t, phone, "POST", s.URL+"/api/wallet/refill", nil, 401, "signed_out")
}

func TestAccountsOff(t *testing.T) {
	s := newTestServer(t)
	for _, r := range []struct{ method, path string }{
		{"GET", "/api/auth/google"},
		{"GET", "/api/auth/google/callback"},
		{"POST", "/api/auth/logout"},
		{"GET", "/api/me"},
		{"POST", "/api/account"},
		{"PATCH", "/api/account"},
		{"DELETE", "/api/account"},
		{"POST", "/api/wallet/refill"},
		{"GET", "/api/wallet/entries"},
	} {
		wantError(t, s.client(t), r.method, s.URL+r.path, nil, 403, "accounts_disabled")
	}
	req := CreateTableRequest{Name: "x", SmallBlind: 25, BigBlind: 50, Seats: 2, ChipKind: "wallet"}
	wantError(t, s.client(t), "POST", s.URL+"/api/tables", req, 403, "accounts_disabled")
	var cfg ConfigResponse
	if call(t, s.client(t), "GET", s.URL+"/api/config", nil, &cfg); cfg.Accounts {
		t.Fatal("config says accounts are on")
	}
}
