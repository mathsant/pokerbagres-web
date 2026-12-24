package transport

import (
	"context"
	"errors"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/coder/websocket"

	"github.com/mathsant/pokerbagres-web/internal/account"
)

const (
	goodPassword  = "quatro bagres no rio"
	otherPassword = "cinco bagres no lago"
)

// outbox is a mail service that keeps the last code.
type outbox struct {
	mu    sync.Mutex
	texts []string
	down  bool
}

func (o *outbox) Send(_ context.Context, _, _, text string) error {
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.down {
		return errors.New("mail: recipient refused with code 550")
	}
	o.texts = append(o.texts, text)
	return nil
}

var sixDigits = regexp.MustCompile(`(?m)^\d{6}$`)

func (s *accountServer) code(t *testing.T) string {
	t.Helper()
	s.passwords.Wait()
	s.mail.mu.Lock()
	defer s.mail.mu.Unlock()
	if len(s.mail.texts) == 0 {
		t.Fatal("no email was sent")
	}
	return sixDigits.FindString(s.mail.texts[len(s.mail.texts)-1])
}

// post expects 200 and fills out.
func (s *accountServer) post(t *testing.T, c *http.Client, path string, body, out any) {
	t.Helper()
	if st := call(t, c, "POST", s.URL+path, body, out); st != 200 {
		t.Fatalf("POST %s: %d", path, st)
	}
}

// passwordPlayer returns a browser signed in to a new account with a password.
func (s *accountServer) passwordPlayer(t *testing.T, nick string) *http.Client {
	t.Helper()
	s.advance(time.Minute)
	c := s.client(t)
	s.post(t, c, "/api/auth/email/signup", EmailPasswordRequest{Email: strings.ToLower(nick) + "@example.com", Password: goodPassword}, nil)
	var done ConfirmCodeResponse
	s.post(t, c, "/api/auth/email/confirm", ConfirmCodeRequest{Code: s.code(t)}, &done)
	if done.Me != nil {
		t.Fatalf("an account before the nickname: %+v", done.Me)
	}
	var me Me
	if st := call(t, c, "POST", s.URL+"/api/account", NicknameRequest{Nickname: nick}, &me); st != 201 || me.Balance != 15000 ||
		me.Account != (AccountInfo{Nickname: nick, Email: strings.ToLower(nick) + "@example.com", HasPassword: true}) {
		t.Fatalf("new account: %d %+v", st, me)
	}
	return c
}

func TestPasswordSignupAndLogin(t *testing.T) {
	s := newAccountServer(t)
	c := s.client(t)
	step := func() EmailStep {
		t.Helper()
		var st EmailStep
		if code := call(t, c, "GET", s.URL+"/api/auth/email", nil, &st); code != 200 {
			t.Fatalf("step: %d", code)
		}
		return st
	}
	if got := step(); got != (EmailStep{}) {
		t.Fatalf("no request: %+v", got)
	}
	signup := s.URL + "/api/auth/email/signup"
	wantError(t, c, "POST", signup, EmailPasswordRequest{Email: "ana", Password: goodPassword}, 400, "invalid_email")
	wantError(t, c, "POST", signup, EmailPasswordRequest{Email: "ana@example.com", Password: "curta"}, 400, "invalid_password")
	wantError(t, c, "POST", signup, EmailPasswordRequest{Email: "ana@example.com", Password: "12345678"}, 400, "common_password")
	s.mail.down = true
	wantError(t, c, "POST", signup, EmailPasswordRequest{Email: "ana@example.com", Password: goodPassword}, 503, "email_unavailable")
	s.mail.down = false

	s.post(t, c, "/api/auth/email/signup", EmailPasswordRequest{Email: "ana@example.com", Password: goodPassword}, nil)
	if got := step(); got.Purpose != "signup" || got.Email != "ana@example.com" || got.Confirmed || got.ResendInMs <= 0 {
		t.Fatalf("step = %+v", got)
	}
	if e := wantError(t, c, "POST", s.URL+"/api/auth/email/resend", nil, 429, "code_too_soon"); e.ForMs <= 0 {
		t.Fatalf("resend = %+v", e)
	}
	s.advance(time.Minute)
	s.post(t, c, "/api/auth/email/resend", nil, nil)
	code, confirm := s.code(t), s.URL+"/api/auth/email/confirm"
	wantError(t, c, "POST", confirm, ConfirmCodeRequest{Code: "x"}, 400, "invalid_code")
	wantError(t, s.client(t), "POST", confirm, ConfirmCodeRequest{Code: code}, 401, "email_flow_expired")
	wantError(t, c, "POST", s.URL+"/api/account", NicknameRequest{Nickname: "Ana"}, 401, "signup_expired")
	s.post(t, c, "/api/auth/email/confirm", ConfirmCodeRequest{Code: code}, nil)
	if !step().Confirmed {
		t.Fatal("not confirmed")
	}
	wantError(t, c, "POST", confirm, ConfirmCodeRequest{Code: code}, 400, "code_expired")
	wantError(t, c, "POST", s.URL+"/api/account", NicknameRequest{Nickname: "Droga"}, 400, "blocked_nickname")
	if st := call(t, c, "POST", s.URL+"/api/account", NicknameRequest{Nickname: "Ana"}, nil); st != 201 {
		t.Fatalf("create: %d", st)
	}
	if got := step(); got != (EmailStep{}) {
		t.Fatalf("request after the account: %+v", got)
	}

	phone := s.client(t)
	var me Me
	s.post(t, phone, "/api/auth/password", EmailPasswordRequest{Email: "ANA@example.com", Password: goodPassword}, &me)
	if me.Account.Nickname != "Ana" || s.me(t, phone).Balance != 15000 {
		t.Fatalf("me = %+v", me)
	}

	// Giving up forgets what was typed.
	other := s.client(t)
	s.post(t, other, "/api/auth/email/signup", EmailPasswordRequest{Email: "bia@example.com", Password: goodPassword}, nil)
	if st := call(t, other, "DELETE", s.URL+"/api/auth/email", nil, nil); st != 204 || s.rows(t, "email_flows") != 0 {
		t.Fatalf("cancel: %d", st)
	}
}

func TestPasswordCookies(t *testing.T) {
	s := newAccountServer(t)
	s.passwordPlayer(t, "Ana")
	s.advance(time.Minute)
	for path, body := range map[string]string{
		"/api/auth/email/reset": `{"email":"ana@example.com"}`,
		"/api/auth/password":    `{"email":"ana@example.com","password":"` + goodPassword + `"}`,
	} {
		resp, err := http.Post(s.URL+path, "application/json", strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		_ = resp.Body.Close()
		set := 0
		for _, ck := range resp.Cookies() {
			if !ck.HttpOnly || ck.SameSite != http.SameSiteLaxMode || ck.Path != "/" {
				t.Errorf("%s: cookie %+v", path, ck)
			}
			if ck.MaxAge > 0 {
				set++
			}
		}
		if resp.StatusCode != 200 || set != 1 {
			t.Errorf("%s: %d, %d cookies", path, resp.StatusCode, set)
		}
	}
}

// Whoever asks gets the same bytes for an email with an account, with only
// Google, and with none.
func TestAnswersDoNotTellWhoHasAnAccount(t *testing.T) {
	s := newAccountServer(t)
	s.passwordPlayer(t, "Ana")
	s.player(t, "Bia")
	s.advance(time.Minute)
	type request struct {
		method, path string
		body         func(email string) any
	}
	login := request{"POST", "/api/auth/password", func(e string) any { return EmailPasswordRequest{Email: e, Password: "senha errada mesmo"} }}
	signup := request{"POST", "/api/auth/email/signup", func(e string) any { return EmailPasswordRequest{Email: e, Password: goodPassword} }}
	reset := request{"POST", "/api/auth/email/reset", func(e string) any { return ResetPasswordRequest{Email: e} }}
	confirm := request{"POST", "/api/auth/email/confirm", func(string) any { return ConfirmCodeRequest{Code: "x", Password: goodPassword} }}
	requests := []request{login, login, login, login, login, login, signup, confirm, signup, reset}
	answers := map[string][]string{}
	emails := []string{"ana@example.com", "bia@example.com", "ninguem@example.com"}
	browsers := map[string]*http.Client{}
	for _, email := range emails {
		browsers[email] = s.client(t)
	}
	for i, r := range requests {
		if i == len(requests)-1 {
			s.advance(time.Minute)
		}
		// All three at the same time of the server.
		for _, email := range emails {
			status, body := raw(t, browsers[email], r.method, s.URL+r.path, r.body(email))
			answers[email] = append(answers[email], http.StatusText(status)+" "+strings.ReplaceAll(body, email, "EMAIL"))
		}
	}
	for _, email := range emails[:2] {
		for i := range requests {
			if answers[email][i] != answers[emails[2]][i] {
				t.Errorf("%s, request %d: %s\nwith no account: %s", email, i, answers[email][i], answers[emails[2]][i])
			}
		}
	}
	if !strings.Contains(answers["ana@example.com"][5], "login_locked") {
		t.Errorf("sixth try: %s", answers["ana@example.com"][5])
	}
}

func TestPasswordAndGoogle(t *testing.T) {
	s := newAccountServer(t)
	ana := s.player(t, "Ana")
	s.post(t, ana, "/api/auth/email/create-password", nil, nil)
	var done ConfirmCodeResponse
	s.post(t, ana, "/api/auth/email/confirm", ConfirmCodeRequest{Code: s.code(t), Password: goodPassword}, &done)
	if done.Me == nil || !done.Me.Account.HasGoogle || !done.Me.Account.HasPassword || done.Me.Balance != 15000 || s.me(t, ana).Account != done.Me.Account {
		t.Fatalf("done = %+v", done.Me)
	}
	wantError(t, ana, "POST", s.URL+"/api/auth/email/create-password", nil, 409, "password_exists")
	wantError(t, s.client(t), "POST", s.URL+"/api/auth/email/create-password", nil, 401, "signed_out")

	bia := s.passwordPlayer(t, "Bia")
	if to := s.signIn(t, s.client(t), "bia", "/wallet"); to != "/wallet" {
		t.Fatalf("Google of Bia: %q", to)
	}
	if !s.me(t, bia).Account.HasGoogle || s.rows(t, "accounts") != 2 || s.rows(t, "wallet_entries") != 2 {
		t.Fatal("Google was not linked")
	}

	s.google.Tamper = func(c map[string]any) { c["sub"] = "someone-else" }
	if to := s.signIn(t, s.client(t), "bia", "/new"); to != "/new?login=email_in_use" {
		t.Fatalf("second Google: %q", to)
	}
	s.google.Tamper = func(c map[string]any) { c["email_verified"] = false }
	if to := s.signIn(t, s.client(t), "caio", "/new"); to != "/new?login=unverified" {
		t.Fatalf("unverified: %q", to)
	}
	s.google.Tamper = nil

	// The last way in chosen counts.
	c := s.client(t)
	s.post(t, c, "/api/auth/email/signup", EmailPasswordRequest{Email: "duda@example.com", Password: goodPassword}, nil)
	s.post(t, c, "/api/auth/email/confirm", ConfirmCodeRequest{Code: s.code(t)}, nil)
	s.signIn(t, c, "edu", "/")
	var me Me
	if st := call(t, c, "POST", s.URL+"/api/account", NicknameRequest{Nickname: "Edu"}, &me); st != 201 || me.Account.Email != "edu@example.com" {
		t.Fatalf("create: %d %+v", st, me)
	}
}

// Changing the password signs the other browsers out, at the table too, and
// the seat stays.
func TestChangePasswordEndsOtherSessions(t *testing.T) {
	s := newAccountServer(t)
	ana := s.passwordPlayer(t, "Ana")
	phone := s.client(t)
	s.post(t, phone, "/api/auth/password", EmailPasswordRequest{Email: "ana@example.com", Password: goodPassword}, nil)
	code := s.walletTable(t, phone, 3, "private")
	if st := s.sitWallet(t, phone, code, 5000, nil); st != 200 {
		t.Fatalf("sit: %d", st)
	}
	here, there := dial(t, s.testServer, ana, code), dial(t, s.testServer, phone, code)
	here.read()
	there.read()

	url := s.URL + "/api/account/password"
	wantError(t, ana, "PUT", url, ChangePasswordRequest{Current: "errada, errada", Password: otherPassword}, 400, "wrong_password")
	wantError(t, s.client(t), "PUT", url, ChangePasswordRequest{Current: goodPassword, Password: otherPassword}, 401, "signed_out")
	if st := call(t, ana, "PUT", url, ChangePasswordRequest{Current: goodPassword, Password: otherPassword}, nil); st != 200 {
		t.Fatalf("change: %d", st)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	for {
		if _, _, err := there.conn.Read(ctx); err != nil {
			if websocket.CloseStatus(err) != closeSignedOut {
				t.Fatalf("the other browser: %v", err)
			}
			break
		}
	}
	wantError(t, phone, "POST", s.URL+"/api/wallet/refill", nil, 401, "signed_out")
	if in := s.me(t, ana).InPlay; in == nil || in.Code != code {
		t.Fatalf("in play = %+v", in)
	}

	google := s.player(t, "Bia")
	wantError(t, google, "PUT", url, ChangePasswordRequest{Current: "", Password: otherPassword}, 409, "no_password")
}

func TestPasswordLoginOff(t *testing.T) {
	off := newTestServer(t) // accounts off too
	routes := []struct{ method, path string }{
		{"POST", "/api/auth/password"},
		{"GET", "/api/auth/email"},
		{"DELETE", "/api/auth/email"},
		{"POST", "/api/auth/email/signup"},
		{"POST", "/api/auth/email/reset"},
		{"POST", "/api/auth/email/create-password"},
		{"POST", "/api/auth/email/resend"},
		{"POST", "/api/auth/email/confirm"},
		{"PUT", "/api/account/password"},
	}
	for _, r := range routes {
		wantError(t, off.client(t), r.method, off.URL+r.path, nil, 403, "accounts_disabled")
	}

	s := newAccountServer(t)
	ana := s.passwordPlayer(t, "Ana")
	s.passwordsOff()
	for _, r := range routes {
		wantError(t, ana, r.method, s.URL+r.path, nil, 403, "password_login_disabled")
	}
	var cfg ConfigResponse
	if call(t, ana, "GET", s.URL+"/api/config", nil, &cfg); !cfg.Accounts || cfg.PasswordLogin {
		t.Fatalf("config = %+v", cfg)
	}
	if s.me(t, ana).Account.Nickname != "Ana" { // the session goes on
		t.Fatal("signed out")
	}
	if to := s.signIn(t, s.client(t), "ana", "/wallet"); to != "/wallet" {
		t.Fatalf("Google of the same email: %q", to)
	}
}

func TestPasswordSignupWithoutConfirmation(t *testing.T) {
	s := newAccountServer(t)
	cfg := account.DefaultPasswordConfig()
	cfg.Confirm = false
	s.deps.Passwords = account.NewPasswords(s.deps.Accounts, nil, cfg, testSecret, s.deps.Log)
	s.handler = Router(s.deps)
	c := s.client(t)
	var conf ConfigResponse
	if st := call(t, c, "GET", s.URL+"/api/config", nil, &conf); st != 200 || !conf.PasswordLogin || conf.EmailConfirmation {
		t.Fatalf("config: %d %+v", st, conf)
	}
	ana := EmailPasswordRequest{Email: "ana@example.com", Password: goodPassword}
	var step EmailStep
	s.post(t, c, "/api/auth/email/signup", ana, &step)
	if step != (EmailStep{Purpose: "signup", Email: ana.Email, Confirmed: true}) {
		t.Fatalf("step = %+v", step)
	}
	var me Me
	if st := call(t, c, "POST", s.URL+"/api/account", NicknameRequest{Nickname: "Ana"}, &me); st != 201 || me.Balance != 15000 {
		t.Fatalf("account: %d %+v", st, me)
	}
	thief := s.client(t)
	wantError(t, thief, "POST", s.URL+"/api/auth/email/signup", EmailPasswordRequest{Email: ana.Email, Password: otherPassword}, 409, "email_in_use")
	wantError(t, thief, "POST", s.URL+"/api/auth/email/reset", ResetPasswordRequest{Email: ana.Email}, 403, "email_confirmation_disabled")
	s.post(t, s.client(t), "/api/auth/password", ana, nil)
}
