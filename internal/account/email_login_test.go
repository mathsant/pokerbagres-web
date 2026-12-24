package account

import (
	"context"
	"errors"
	"log/slog"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"
)

const (
	good  = "quatro bagres no rio"
	other = "cinco bagres no lago"
	home  = "192.0.2.1"
)

// outbox is a Mailer that keeps what it sends.
type outbox struct {
	mu   sync.Mutex
	sent []sentMail
	down bool
}

type sentMail struct{ to, subject, text string }

func (o *outbox) Send(_ context.Context, to, subject, text string) error {
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.down {
		return errors.New("mail: down")
	}
	o.sent = append(o.sent, sentMail{to, subject, text})
	return nil
}

func (o *outbox) count() int {
	o.mu.Lock()
	defer o.mu.Unlock()
	return len(o.sent)
}

var sixDigits = regexp.MustCompile(`(?m)^\d{6}$`)

// code returns the one of the last email.
func (o *outbox) code(t *testing.T) string {
	t.Helper()
	o.mu.Lock()
	defer o.mu.Unlock()
	if len(o.sent) == 0 {
		t.Fatal("no email was sent")
	}
	return sixDigits.FindString(o.sent[len(o.sent)-1].text)
}

func wrongCode(code string) string {
	if code == "000000" {
		return "000001"
	}
	return "000000"
}

func want(t *testing.T, what string, err, want error) {
	t.Helper()
	if !errors.Is(err, want) {
		t.Fatalf("%s: %v, want %v", what, err, want)
	}
}

// confirmSignup asks for a code and confirms it.
func (f *fixture) confirmSignup(t *testing.T, email, password string) (token string, done Confirmed) {
	t.Helper()
	f.now = f.now.Add(time.Minute) // the interval between codes
	token, _, err := f.passwords.BeginSignup(t.Context(), home, email, password)
	if err != nil {
		t.Fatal(err)
	}
	done, err = f.passwords.Confirm(t.Context(), token, f.mail.code(t), "", nil)
	if err != nil {
		t.Fatal(err)
	}
	return token, done
}

// signUp makes an account with a password.
func (f *fixture) signUp(t *testing.T, name string) Account {
	t.Helper()
	token, _ := f.confirmSignup(t, name+"@example.com", good)
	done, created, err := f.passwords.Create(t.Context(), home, token, name)
	if err != nil || !created {
		t.Fatalf("create %s: %v, %v", name, created, err)
	}
	return f.find(t, done.Session)
}

func (f *fixture) reset(t *testing.T, email, password string) Confirmed {
	t.Helper()
	f.now = f.now.Add(time.Minute)
	token, _, err := f.passwords.BeginReset(t.Context(), home, email)
	if err != nil {
		t.Fatal(err)
	}
	f.passwords.Wait()
	done, err := f.passwords.Confirm(t.Context(), token, f.mail.code(t), password, nil)
	if err != nil {
		t.Fatal(err)
	}
	return done
}

func TestEmailSignup(t *testing.T) {
	f := setup(t)
	ctx := t.Context()
	p := f.passwords
	for _, tt := range []struct {
		email, password string
		want            error
	}{{"ana", good, ErrInvalidEmail}, {"ana@example.com", "curta", ErrInvalidPassword}, {"ana@example.com", "12345678", ErrCommonPassword}} {
		_, _, err := p.BeginSignup(ctx, home, tt.email, tt.password)
		want(t, tt.email+" "+tt.password, err, tt.want)
	}
	if f.mail.count() != 0 || f.count(t, "SELECT count(*) FROM email_flows") != 0 {
		t.Fatal("a refused sign-up left something")
	}

	token, step, err := p.BeginSignup(ctx, home, "Ana@Example.com", good)
	if err != nil || step != (Step{Purpose: Signup, Email: "Ana@Example.com", ResendIn: time.Minute}) {
		t.Fatalf("step = %+v, %v", step, err)
	}
	code := f.mail.code(t)
	if m := f.mail.sent[0]; m.to != "Ana@Example.com" || !strings.Contains(m.text, "15 minutos") || !strings.Contains(m.text, "ignore") || strings.Contains(m.text, good) {
		t.Fatalf("email = %+v", m)
	}
	if n := f.count(t, "SELECT count(*) FROM email_flows WHERE email_flows::text LIKE '%' || $1 || '%' OR email_flows::text LIKE '%' || $2 || '%'", good, token); n != 0 {
		t.Fatal("the password or the token is in the database")
	}
	_, _, err = p.Create(ctx, home, token, "Ana")
	want(t, "nickname before the code", err, ErrFlowExpired)
	_, err = p.Confirm(ctx, "of another browser", code, "", nil)
	want(t, "code in another browser", err, ErrFlowExpired)
	_, err = p.Confirm(ctx, token, wrongCode(code), "", nil)
	want(t, "wrong code", err, ErrInvalidCode)
	done, err := p.Confirm(ctx, token, code, "", nil)
	if err != nil || !done.NeedsNickname || done.Session != "" {
		t.Fatalf("confirm = %+v, %v", done, err)
	}
	_, err = p.Confirm(ctx, token, code, "", nil)
	want(t, "code used again", err, ErrCodeExpired)
	_, err = p.Resend(ctx, home, token)
	want(t, "resend after confirming", err, ErrFlowExpired)
	if n := f.count(t, "SELECT count(*) FROM accounts"); n != 0 {
		t.Fatalf("%d accounts before the nickname", n)
	}
	if step, err := p.Step(ctx, token); err != nil || !step.Confirmed {
		t.Fatalf("step = %+v, %v", step, err)
	}
	_, _, err = p.Create(ctx, home, token, "")
	want(t, "bad nickname", err, errBadNickname)
	created, ok, err := p.Create(ctx, home, token, "Ana")
	if err != nil || !ok {
		t.Fatalf("create: %v, %v", ok, err)
	}
	ana := f.find(t, created.Session)
	if ana.Nickname != "Ana" || ana.Email != "Ana@Example.com" || ana.HasGoogle || !ana.HasPassword {
		t.Fatalf("account = %+v", ana)
	}
	if w, err := f.wallets.Get(ctx, ana.ID); err != nil || w.Balance != 15000 {
		t.Fatalf("wallet = %+v, %v", w, err)
	}
	if n := f.count(t, "SELECT count(*) FROM email_flows"); n != 0 {
		t.Fatal("the request stayed")
	}
	_, _, err = p.Create(ctx, home, token, "Ana")
	want(t, "create twice", err, ErrFlowExpired)

	session, err := p.SignIn(ctx, " ANA@example.com ", good)
	if err != nil || f.find(t, session).ID != ana.ID {
		t.Fatalf("sign in: %v", err)
	}
}

func TestEmailCodeLimits(t *testing.T) {
	f := setup(t)
	ctx := t.Context()
	p := f.passwords
	token, _, err := p.BeginSignup(ctx, home, "ana@example.com", good)
	if err != nil {
		t.Fatal(err)
	}
	first := f.mail.code(t)
	var soon TooSoonError
	f.now = f.now.Add(20 * time.Second)
	if _, err := p.Resend(ctx, home, token); !errors.As(err, &soon) || soon.For != 40*time.Second {
		t.Fatalf("resend at once: %v", err)
	}
	if step, _ := p.Step(ctx, token); step.ResendIn != 40*time.Second {
		t.Fatalf("resend in %v", step.ResendIn)
	}
	f.now = f.now.Add(40 * time.Second)
	if _, err := p.Resend(ctx, home, token); err != nil {
		t.Fatal(err)
	}
	if second := f.mail.code(t); second != first { // or a coincidence
		_, err = p.Confirm(ctx, token, first, "", nil)
		want(t, "replaced code", err, ErrInvalidCode)
	}

	// Five wrong tries end a code, even for the right one.
	f.now = f.now.Add(time.Minute)
	if _, err := p.Resend(ctx, home, token); err != nil {
		t.Fatal(err)
	}
	code := f.mail.code(t)
	for i := range 5 {
		_, err = p.Confirm(ctx, token, wrongCode(code), "", nil)
		want(t, "wrong code", err, []error{ErrInvalidCode, ErrInvalidCode, ErrInvalidCode, ErrInvalidCode, ErrCodeExpired}[i])
	}
	_, err = p.Confirm(ctx, token, code, "", nil)
	want(t, "after five wrong tries", err, ErrCodeExpired)

	// A late one, and the same email asked in another browser.
	f.now = f.now.Add(time.Minute)
	if _, err := p.Resend(ctx, home, token); err != nil {
		t.Fatal(err)
	}
	f.now = f.now.Add(15 * time.Minute)
	_, err = p.Confirm(ctx, token, f.mail.code(t), "", nil)
	want(t, "late code", err, ErrCodeExpired)
	if _, _, err := p.BeginSignup(ctx, home, "ANA@example.com", good); err != nil {
		t.Fatal(err)
	}
	_, err = p.Step(ctx, token)
	want(t, "replaced request", err, ErrFlowExpired)
	f.now = f.now.Add(time.Minute)
	_, _, err = p.BeginReset(ctx, home, "ana@example.com")
	want(t, "sixth code in an hour", err, ErrCodeLimit)

	// Twenty in an hour from the same address.
	f.now = f.now.Add(time.Hour)
	for i := range 20 {
		if _, _, err := p.BeginReset(ctx, home, strings.Repeat("a", i+1)+"@example.com"); err != nil {
			t.Fatal(err)
		}
	}
	_, _, err = p.BeginReset(ctx, home, "bia@example.com")
	want(t, "too many from an address", err, ErrCodeLimit)
	if _, _, err := p.BeginReset(ctx, "192.0.2.2", "bia@example.com"); err != nil {
		t.Fatalf("another address: %v", err)
	}
}

func TestEmailFailure(t *testing.T) {
	f := setup(t)
	ctx := t.Context()
	f.mail.down = true
	_, _, err := f.passwords.BeginSignup(ctx, home, "ana@example.com", good)
	want(t, "mail service down", err, ErrMailDown)
	if n := f.count(t, "SELECT count(*) FROM email_flows"); n != 0 {
		t.Fatal("the request stayed")
	}
	f.signUpDown(t)
	f.mail.down = false
	if _, _, err := f.passwords.BeginSignup(ctx, home, "ana@example.com", good); err != nil {
		t.Fatalf("trying again at once: %v", err)
	}
}

// signUpDown: a forgotten password does not tell that the email failed.
func (f *fixture) signUpDown(t *testing.T) {
	t.Helper()
	f.create(t, "Bia")
	if _, _, err := f.passwords.BeginReset(t.Context(), home, "Bia@example.com"); err != nil {
		t.Fatalf("reset with the mail service down: %v", err)
	}
	f.passwords.Wait()
}

func TestSignupLimit(t *testing.T) {
	f := setup(t)
	ctx := t.Context()
	for _, name := range []string{"A", "B", "C", "D"} {
		f.signUp(t, name)
	}
	// Two people were already choosing a nickname: only one fits.
	fifth, _ := f.confirmSignup(t, "e@example.com", good)
	sixth, _ := f.confirmSignup(t, "f@example.com", good)
	if _, _, err := f.passwords.Create(ctx, home, fifth, "E"); err != nil {
		t.Fatal(err)
	}
	_, _, err := f.passwords.Create(ctx, home, sixth, "F")
	want(t, "sixth account", err, ErrSignupLimit)
	_, _, err = f.passwords.BeginSignup(ctx, home, "g@example.com", good)
	want(t, "seventh sign-up", err, ErrSignupLimit)
	if _, err := f.passwords.SignIn(ctx, "a@example.com", good); err != nil {
		t.Fatalf("signing in: %v", err)
	}
	f.create(t, "Google") // not counted
	if _, _, err := f.passwords.Create(ctx, "192.0.2.2", sixth, "F"); err != nil {
		t.Fatalf("another address: %v", err)
	}
	f.now = f.now.Add(24 * time.Hour)
	f.signUp(t, "G")
}

func TestOneAccountPerEmail(t *testing.T) {
	f := setup(t)
	ctx := t.Context()

	// Google first: the sign-up gives that account a password, and the phone
	// that is signed in stays so.
	phone, ana := f.create(t, "Ana")
	_, done := f.confirmSignup(t, "ana@EXAMPLE.com", good)
	if done.NeedsNickname || len(done.Ended) != 0 {
		t.Fatalf("confirm = %+v", done)
	}
	if a := f.find(t, done.Session); a.ID != ana.ID || a.Nickname != "Ana" || !a.HasGoogle || !a.HasPassword {
		t.Fatalf("account = %+v", a)
	}
	f.find(t, phone)

	// Password first, then Google.
	bia := f.signUp(t, "Bia")
	token, ok, err := f.accounts.SignIn(ctx, Identity{Subject: "sub-Bia", Email: "bia@example.com", Verified: true})
	if err != nil || !ok || f.find(t, token).ID != bia.ID {
		t.Fatalf("Google of Bia: %v, %v", ok, err)
	}
	if _, err := f.passwords.SignIn(ctx, "bia@example.com", good); err != nil {
		t.Fatalf("password of Bia: %v", err)
	}
	if n := f.count(t, "SELECT count(*) FROM wallet_entries"); n != 2 {
		t.Fatalf("%d entries for two people", n)
	}

	// Both ways at once, for the same new person.
	request, _ := f.confirmSignup(t, "caio@example.com", good)
	var wg sync.WaitGroup
	tokens := make([]string, 6)
	for i := range tokens {
		wg.Go(func() {
			if i > 0 {
				token, _, err := f.accounts.Create(ctx, Identity{Subject: "sub-Caio", Email: "Caio@example.com", Verified: true}, "Caio"+strings.Repeat("x", i))
				if err != nil {
					t.Error(err)
				}
				tokens[i] = token
				return
			}
			done, _, err := f.passwords.Create(ctx, home, request, "Caio")
			if err != nil {
				t.Error(err)
			}
			tokens[i] = done.Session
		})
	}
	wg.Wait()
	if t.Failed() {
		return
	}
	caio := f.find(t, tokens[0])
	if !caio.HasGoogle || !caio.HasPassword {
		t.Fatalf("account = %+v", caio)
	}
	for _, token := range tokens {
		if f.find(t, token).ID != caio.ID {
			t.Fatal("two accounts for one email")
		}
	}
	if n := f.count(t, "SELECT count(*) FROM wallet_entries WHERE account_id = $1", int64(caio.ID)); n != 1 {
		t.Fatalf("%d entries", n)
	}

	token, _ = f.confirmSignup(t, "duda@example.com", good)
	_, _, err = f.passwords.Create(ctx, home, token, "ANA")
	want(t, "taken nickname", err, ErrNicknameInUse)
	if _, created, err := f.passwords.Create(ctx, home, token, "Duda"); err != nil || !created {
		t.Fatalf("another nickname: %v", err)
	}
}

func TestLoginLock(t *testing.T) {
	f := setup(t)
	ctx := t.Context()
	f.signUp(t, "Ana")
	f.create(t, "Google")
	fail := func(email string) {
		t.Helper()
		for range 5 {
			_, err := f.passwords.SignIn(ctx, email, "outra senha qualquer")
			want(t, email, err, ErrWrongCredentials)
		}
		var locked LockedError
		if _, err := f.passwords.SignIn(ctx, email, good); !errors.As(err, &locked) || locked.For != 15*time.Minute {
			t.Fatalf("%s after five: %v", email, err)
		}
	}
	// The same with an account, with one that has no password, and with none.
	fail("ana@example.com")
	fail("google@example.com")
	fail("nobody@example.com")

	if _, ok, err := f.accounts.SignIn(ctx, Identity{Subject: "sub-Ana", Email: "ana@example.com", Verified: true}); !ok || err != nil {
		t.Fatalf("Google while locked: %v, %v", ok, err)
	}
	f.reset(t, "ana@example.com", other)
	if _, err := f.passwords.SignIn(ctx, "ana@example.com", other); err != nil {
		t.Fatalf("after a reset: %v", err)
	}
	fail2 := func() {
		_, err := f.passwords.SignIn(ctx, "ana@example.com", good)
		want(t, "old password", err, ErrWrongCredentials)
	}
	for range 5 {
		fail2()
	}
	f.now = f.now.Add(15 * time.Minute)
	if _, err := f.passwords.SignIn(ctx, "ana@example.com", other); err != nil {
		t.Fatalf("after 15 min: %v", err)
	}
}

func TestResetPassword(t *testing.T) {
	f := setup(t)
	ctx := t.Context()
	p := f.passwords
	ana := f.signUp(t, "Ana")
	phone, err := p.SignIn(ctx, "ana@example.com", good)
	if err != nil {
		t.Fatal(err)
	}
	f.seat(t, ana.ID, "Ana")

	f.now = f.now.Add(time.Minute)
	token, step, err := p.BeginReset(ctx, home, "ANA@example.com")
	if err != nil {
		t.Fatal(err)
	}
	p.Wait()
	code := f.mail.code(t)
	if to := f.mail.sent[len(f.mail.sent)-1].to; to != "Ana@example.com" {
		t.Fatalf("sent to %q", to)
	}
	_, err = p.Confirm(ctx, token, code, "12345678", nil)
	want(t, "common password", err, ErrCommonPassword)
	done, err := p.Confirm(ctx, token, code, other, nil)
	if err != nil || len(done.Ended) != 2 {
		t.Fatalf("reset = %+v, %v", done, err)
	}
	if a := f.find(t, done.Session); a.ID != ana.ID {
		t.Fatal("another account")
	}
	_, _, _, err = f.sessions.Find(ctx, phone)
	want(t, "session of the old password", err, ErrSignedOut)
	_, err = p.SignIn(ctx, "ana@example.com", good)
	want(t, "old password", err, ErrWrongCredentials)
	_, err = p.Confirm(ctx, token, code, good, nil)
	want(t, "code used again", err, ErrFlowExpired)
	if n := f.count(t, "SELECT count(*) FROM table_players WHERE seat IS NOT NULL"); n != 1 {
		t.Fatal("the seat was lost")
	}

	// With no account the answer is the same, and nothing is sent. Not even the
	// right code works.
	sent := f.mail.count()
	token, none, err := p.BeginReset(ctx, home, "nobody@example.com")
	p.Wait()
	none.Email = step.Email
	if err != nil || none != step || f.mail.count() != sent {
		t.Fatalf("no account: %+v, %v", none, err)
	}
	if _, err := f.pool.Exec(ctx, "UPDATE email_flows SET code_hash = $1", p.codeMAC(tokenHash(token), "123456")); err != nil {
		t.Fatal(err)
	}
	for i := range 5 {
		_, err = p.Confirm(ctx, token, "123456", other, nil)
		want(t, "code with no account", err, []error{ErrInvalidCode, ErrInvalidCode, ErrInvalidCode, ErrInvalidCode, ErrCodeExpired}[i])
	}

	// An account with only Google gets a password this way too.
	f.create(t, "Bia")
	if a := f.find(t, f.reset(t, "bia@example.com", good).Session); !a.HasGoogle || !a.HasPassword {
		t.Fatalf("account = %+v", a)
	}
}

func TestCreateAndChangePassword(t *testing.T) {
	f := setup(t)
	ctx := t.Context()
	p := f.passwords
	token, ana := f.create(t, "Ana")
	phone, _, _ := f.accounts.SignIn(ctx, who("Ana"))
	_, bia := f.create(t, "Bia")
	_, err := p.Change(ctx, ana, SessionOf(token), "", good)
	want(t, "change with no password", err, ErrNoPassword)

	request, _, err := p.BeginCreate(ctx, home, ana)
	if err != nil {
		t.Fatal(err)
	}
	code := f.mail.code(t)
	for _, signedIn := range []*Account{nil, &bia} {
		_, err = p.Confirm(ctx, request, code, good, signedIn)
		want(t, "not signed in as Ana", err, ErrSignedOut)
	}
	done, err := p.Confirm(ctx, request, code, good, &ana)
	if err != nil || done.Session != "" || len(done.Ended) != 0 {
		t.Fatalf("create = %+v, %v", done, err)
	}
	ana = f.find(t, token)
	f.find(t, phone) // no password was replaced
	_, _, err = p.BeginCreate(ctx, home, ana)
	want(t, "create another", err, ErrPasswordExists)

	_, err = p.Change(ctx, ana, SessionOf(token), "errada, errada", other)
	want(t, "wrong current password", err, ErrWrongPassword)
	_, err = p.Change(ctx, ana, SessionOf(token), good, "curta")
	want(t, "short password", err, ErrInvalidPassword)
	ended, err := p.Change(ctx, ana, SessionOf(token), good, other)
	if err != nil || len(ended) != 1 || ended[0] != SessionOf(phone) {
		t.Fatalf("change: %d ended, %v", len(ended), err)
	}
	f.find(t, token)
	_, _, _, err = f.sessions.Find(ctx, phone)
	want(t, "the other session", err, ErrSignedOut)
	if _, err := p.SignIn(ctx, ana.Email, other); err != nil {
		t.Fatal(err)
	}
	for range 5 {
		_, err = p.Change(ctx, ana, SessionOf(token), good, other)
		want(t, "old password", err, ErrWrongPassword)
	}
	var locked LockedError
	if _, err := p.Change(ctx, ana, SessionOf(token), other, good); !errors.As(err, &locked) {
		t.Fatalf("after five wrong ones: %v", err)
	}
}

func TestDeleteErasesPasswordAndFlows(t *testing.T) {
	f := setup(t)
	ctx := t.Context()
	ana := f.signUp(t, "Ana")
	f.now = f.now.Add(time.Minute)
	if _, _, err := f.passwords.BeginReset(ctx, home, "ana@example.com"); err != nil {
		t.Fatal(err)
	}
	f.passwords.Wait()
	if _, err := f.accounts.Delete(ctx, ana.ID); err != nil {
		t.Fatal(err)
	}
	if n := f.count(t, "SELECT count(*) FROM email_flows") + f.count(t, "SELECT count(*) FROM accounts WHERE num_nonnulls(password_hash, email, email_key) > 0"); n != 0 {
		t.Fatal("something personal stayed")
	}
	_, err := f.passwords.SignIn(ctx, "ana@example.com", good)
	want(t, "deleted account", err, ErrWrongCredentials)
	if again := f.signUp(t, "Ana"); again.ID == ana.ID {
		t.Fatal("the deleted account came back")
	}
}

func TestExpiredFlows(t *testing.T) {
	f := setup(t)
	ctx := t.Context()
	token, _ := f.confirmSignup(t, "ana@example.com", good)
	f.now = f.now.Add(30 * time.Minute)
	_, _, err := f.passwords.Create(ctx, home, token, "Ana")
	want(t, "nickname after 30 min", err, ErrFlowExpired)
	pending, _, err := f.passwords.BeginSignup(ctx, home, "bia@example.com", good)
	if err != nil {
		t.Fatal(err)
	}
	if err := DeleteExpiredFlows(ctx, f.pool, f.now); err != nil {
		t.Fatal(err)
	}
	if n := f.count(t, "SELECT count(*) FROM email_flows"); n != 1 {
		t.Fatalf("%d requests kept, want 1", n)
	}
	if err := f.passwords.Cancel(ctx, pending); err != nil {
		t.Fatal(err)
	}
	if n := f.count(t, "SELECT count(*) FROM email_flows"); n != 0 {
		t.Fatal("a cancelled request stayed")
	}
}

func TestPasswordConfig(t *testing.T) {
	if err := DefaultPasswordConfig().Validate(); err != nil {
		t.Fatal(err)
	}
	for name, change := range map[string]func(*PasswordConfig){
		"code ttl":     func(c *PasswordConfig) { c.CodeTTL = 2 * time.Hour },
		"interval":     func(c *PasswordConfig) { c.CodeInterval = -1 },
		"code limits":  func(c *PasswordConfig) { c.CodesPerEmail = 0 },
		"signup ttl":   func(c *PasswordConfig) { c.SignupTTL = 0 },
		"signups per":  func(c *PasswordConfig) { c.SignupsPerAddress = 0 },
		"login attemp": func(c *PasswordConfig) { c.LoginLock = 0 },
	} {
		c := DefaultPasswordConfig()
		change(&c)
		if err := c.Validate(); err == nil || !strings.Contains(err.Error(), name) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

// With the confirmation off there is no code. The email of an account made so
// is not proved, and that holds when the confirmation is on again.
func TestSignupWithoutConfirmation(t *testing.T) {
	f := setup(t)
	ctx := t.Context()
	cfg := DefaultPasswordConfig()
	cfg.Confirm = false
	off := NewPasswords(f.accounts, nil, cfg, []byte("secret"), slog.New(slog.DiscardHandler))
	begin := func(email string) string {
		t.Helper()
		token, step, err := off.BeginSignup(ctx, home, email, good)
		if err != nil || !step.Confirmed || step.Purpose != Signup {
			t.Fatalf("begin %s: %+v, %v", email, step, err)
		}
		return token
	}

	first, second := begin("ana@example.com"), begin("Ana@example.com")
	done, created, err := off.Create(ctx, home, first, "Ana")
	if err != nil || !created {
		t.Fatalf("create: %v, %v", created, err)
	}
	ana := f.find(t, done.Session)
	if w, err := f.wallets.Get(ctx, ana.ID); err != nil || w.Balance != 15000 {
		t.Fatalf("wallet = %+v, %v", w, err)
	}
	if session, err := off.SignIn(ctx, "ana@example.com", good); err != nil || f.find(t, session).ID != ana.ID {
		t.Fatalf("sign in: %v", err)
	}

	// Nobody else gets in with her email, by any path.
	_, _, err = off.Create(ctx, home, second, "Outra")
	want(t, "the same email, from before", err, ErrEmailInUse)
	_, _, err = off.BeginSignup(ctx, home, "ANA@example.com", other)
	want(t, "the same email", err, ErrEmailInUse)
	google := Identity{Subject: "sub-Ana", Email: "ana@example.com", Verified: true}
	_, _, err = f.accounts.SignIn(ctx, google)
	want(t, "Google on an unproved email", err, ErrEmailInUse)
	_, _, err = off.BeginReset(ctx, home, "ana@example.com")
	want(t, "reset", err, ErrConfirmationOff)
	_, err = off.Resend(ctx, home, second)
	want(t, "resend", err, ErrConfirmationOff)
	_, withGoogle := f.create(t, "Bia")
	_, _, err = off.BeginCreate(ctx, home, withGoogle)
	want(t, "password for a Google account", err, ErrConfirmationOff)
	_, _, err = off.BeginSignup(ctx, home, "bia@example.com", good)
	want(t, "sign-up over a Google account", err, ErrEmailInUse)

	// Confirmation on again: a request from before does not count as proof.
	late := begin("caio@example.com")
	if _, created, err := f.passwords.Create(ctx, home, late, "Caio"); err != nil || !created {
		t.Fatalf("late: %v, %v", created, err)
	}
	if n := f.count(t, "SELECT count(*) FROM accounts WHERE NOT email_verified"); n != 2 {
		t.Fatalf("%d accounts to prove", n)
	}
	// Who owns the email takes the account back with a code, and then Google works.
	if back := f.reset(t, "ana@example.com", other); f.find(t, back.Session).ID != ana.ID || len(back.Ended) != 2 {
		t.Fatalf("reset = %+v", back)
	}
	_, err = f.passwords.SignIn(ctx, "ana@example.com", good)
	want(t, "the old password", err, ErrWrongCredentials)
	if token, ok, err := f.accounts.SignIn(ctx, google); err != nil || !ok || f.find(t, token).ID != ana.ID {
		t.Fatalf("Google once proved: %v, %v", ok, err)
	}
}

func TestSignupWithoutConfirmationLimit(t *testing.T) {
	f := setup(t)
	f.signUp(t, "Ana")
	cfg := DefaultPasswordConfig()
	cfg.Confirm, cfg.CodesPerAddress = false, 2
	off := NewPasswords(f.accounts, nil, cfg, []byte("secret"), slog.New(slog.DiscardHandler))
	for range 2 {
		_, _, err := off.BeginSignup(t.Context(), home, "ana@example.com", good)
		want(t, "taken", err, ErrEmailInUse)
	}
	_, _, err := off.BeginSignup(t.Context(), home, "ana@example.com", good)
	want(t, "too many tries", err, ErrSignupLimit)
}
