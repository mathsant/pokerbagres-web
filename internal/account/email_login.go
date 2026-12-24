package account

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"fmt"
	"log/slog"
	"math/big"
	"net/http"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mathsant/pokerbagres-web/internal/db"
	"github.com/mathsant/pokerbagres-web/internal/wallet"
)

var (
	// ErrWrongCredentials never says which part is wrong, nor whether the
	// email has an account.
	ErrWrongCredentials = errors.New("account: wrong email or password")
	// ErrWrongPassword: the current password, when changing it.
	ErrWrongPassword  = errors.New("account: wrong password")
	ErrInvalidCode    = errors.New("account: invalid code")
	ErrCodeExpired    = errors.New("account: code expired")
	ErrCodeLimit      = errors.New("account: too many codes")
	ErrSignupLimit    = errors.New("account: too many new accounts")
	ErrFlowExpired    = errors.New("account: no request for a code")
	ErrMailDown       = errors.New("account: email could not be sent")
	ErrPasswordExists = errors.New("account: already has a password")
	ErrNoPassword     = errors.New("account: has no password")
	// ErrConfirmationOff refuses what depends on a code while none is sent.
	ErrConfirmationOff = errors.New("account: email confirmation is off")
)

// LockedError refuses a password for a while, after too many wrong ones.
type LockedError struct{ For time.Duration }

func (LockedError) Error() string { return "account: login locked" }

// TooSoonError refuses another code for a while.
type TooSoonError struct{ For time.Duration }

func (TooSoonError) Error() string { return "account: code asked too soon" }

// Purpose is what a code is for.
type Purpose string

const (
	Signup         Purpose = "signup"
	ResetPassword  Purpose = "reset_password"
	CreatePassword Purpose = "create_password"
)

// PasswordConfig has the limits of signing in by email.
type PasswordConfig struct {
	// Confirm sends a code to prove who owns an email. Without it a sign-up goes
	// straight to the nickname, and a forgotten password cannot be replaced.
	Confirm           bool
	CodeTTL           time.Duration
	CodeInterval      time.Duration // least time between two codes to an email
	CodeAttempts      int           // wrong tries that end a code
	CodesPerEmail     int           // in an hour
	CodesPerAddress   int           // in an hour
	SignupTTL         time.Duration // from the right code to the nickname
	SignupsPerAddress int           // in 24 hours
	LoginAttempts     int           // wrong passwords in a row that lock
	LoginLock         time.Duration
}

// DefaultPasswordConfig returns the values of spec 007.
func DefaultPasswordConfig() PasswordConfig {
	return PasswordConfig{
		Confirm: true,
		CodeTTL: 15 * time.Minute, CodeInterval: time.Minute, CodeAttempts: 5, CodesPerEmail: 5, CodesPerAddress: 20,
		SignupTTL: 30 * time.Minute, SignupsPerAddress: 5, LoginAttempts: 5, LoginLock: 15 * time.Minute,
	}
}

// Validate refuses values that would shut everyone out or keep data too long.
func (c PasswordConfig) Validate() error {
	switch {
	case c.CodeTTL <= 0 || c.CodeTTL > flowTTL:
		return errors.New("email code ttl must be positive and at most 1h")
	case c.CodeInterval < 0:
		return errors.New("email code interval must not be negative")
	case c.CodeAttempts < 1 || c.CodesPerEmail < 1 || c.CodesPerAddress < 1:
		return errors.New("email code limits must be at least 1")
	case c.SignupTTL <= 0 || c.SignupTTL > 12*time.Hour:
		return errors.New("signup ttl must be positive and at most 12h")
	case c.SignupsPerAddress < 1:
		return errors.New("signups per address must be at least 1")
	case c.LoginAttempts < 1 || c.LoginLock <= 0:
		return errors.New("login attempts and lock must be positive")
	}
	return nil
}

// Mailer sends one plain text email. Its errors have no personal data.
type Mailer interface {
	Send(ctx context.Context, to, subject, text string) error
}

// Passwords signs people in with email and password. Before the right code,
// nothing it answers says whether an email has an account. With Confirm off
// there is no code, and a sign-up does say it.
type Passwords struct {
	accounts *Service
	q        *db.Queries
	mailer   Mailer
	cfg      PasswordConfig
	secret   []byte
	log      *slog.Logger
	now      func() time.Time

	codesByEmail, codesByAddress *window
	signups                      *window
	logins                       *throttle
	sending                      sync.WaitGroup
}

// NewPasswords returns the way in by email of the accounts of s. secret signs
// the stored codes. mailer is not used, and may be nil, when cfg.Confirm is off.
func NewPasswords(s *Service, mailer Mailer, cfg PasswordConfig, secret []byte, log *slog.Logger) *Passwords {
	return &Passwords{
		accounts: s, q: s.q, mailer: mailer, cfg: cfg, secret: secret, log: log, now: s.now,
		codesByEmail:   newWindow(cfg.CodesPerEmail, time.Hour, cfg.CodeInterval, s.now),
		codesByAddress: newWindow(cfg.CodesPerAddress, time.Hour, 0, s.now),
		signups:        newWindow(cfg.SignupsPerAddress, 24*time.Hour, 0, s.now),
		logins:         newThrottle(cfg.LoginAttempts, cfg.LoginLock, s.now),
	}
}

// Confirms tells whether emails are confirmed with a code.
func (p *Passwords) Confirms() bool { return p.cfg.Confirm }

// Wait returns when the emails that go out in the background are done.
func (p *Passwords) Wait() { p.sending.Wait() }

// SignIn opens a session with email and password.
func (p *Passwords) SignIn(ctx context.Context, email, password string) (token string, err error) {
	key := emailKey(email)
	a, err := p.byEmail(ctx, key)
	if err != nil {
		return "", err
	}
	if err := p.check(ctx, key, a, password); err != nil {
		return "", err
	}
	return p.accounts.sessions.open(ctx, p.q, wallet.AccountID(a.ID))
}

// check compares a password with the one of an account, which may be the zero
// one, and locks the email after too many wrong tries.
func (p *Passwords) check(ctx context.Context, key string, a db.Account, password string) error {
	if wait := p.logins.begin(key); wait > 0 {
		return LockedError{For: wait}
	}
	ok, err := verifyPassword(ctx, a.PasswordHash.String, password)
	if err != nil {
		p.logins.giveBack(key)
		return err
	}
	if !ok {
		return ErrWrongCredentials
	}
	p.logins.clear(key)
	return nil
}

// byEmail returns the account of an email, or the zero one.
func (p *Passwords) byEmail(ctx context.Context, key string) (db.Account, error) {
	a, err := p.q.GetAccountByEmailKey(ctx, text(key))
	if errors.Is(err, pgx.ErrNoRows) {
		return db.Account{}, nil
	}
	if err != nil {
		return db.Account{}, fmt.Errorf("get account by email: %w", redact(err))
	}
	return a, nil
}

// EmailCookieName is the cookie that ties a code to the browser that asked.
const EmailCookieName = "pb_email"

// flowTTL is how long a request for a code lasts after the last email: longer
// than a code, so another can be asked when it expires.
const flowTTL = time.Hour

// FlowCookie builds the cookie of a request; an empty token erases it.
func (p *Passwords) FlowCookie(token string, secure bool) *http.Cookie {
	return PrivateCookie(EmailCookieName, token, flowTTL+p.cfg.SignupTTL, secure)
}

// Step is where a browser is in a request for a code.
type Step struct {
	Purpose Purpose
	Email   string
	// Confirmed: only the nickname is missing.
	Confirmed bool
	ResendIn  time.Duration
}

// BeginSignup sends a code to who wants an account, or a password in the one
// they have. address is where the request came from.
func (p *Passwords) BeginSignup(ctx context.Context, address, email, password string) (token string, step Step, err error) {
	email, key, err := parseEmail(email)
	if err != nil {
		return "", Step{}, err
	}
	if err := checkPassword(password, key); err != nil {
		return "", Step{}, err
	}
	if p.signups.full(address) {
		return "", Step{}, ErrSignupLimit
	}
	if !p.cfg.Confirm {
		return p.beginUnconfirmed(ctx, address, email, key, password)
	}
	return p.begin(ctx, address, db.CreateEmailFlowParams{Purpose: string(Signup), Email: email, EmailKey: key}, password)
}

// beginUnconfirmed goes straight to the nickname. An email that has an account
// is refused: nothing proves that it is the same person.
func (p *Passwords) beginUnconfirmed(ctx context.Context, address, email, key, password string) (string, Step, error) {
	// Counted and never given back, so that nobody can try many emails.
	if _, ok := p.codesByAddress.take(address); !ok {
		return "", Step{}, ErrSignupLimit
	}
	a, err := p.byEmail(ctx, key)
	if err != nil {
		return "", Step{}, err
	}
	if a.ID != 0 {
		return "", Step{}, ErrEmailInUse
	}
	hash, err := hashPassword(ctx, password)
	if err != nil {
		return "", Step{}, err
	}
	token, now := rand.Text()+rand.Text(), p.now()
	id, expires := tokenHash(token), timestamptz(now.Add(p.cfg.SignupTTL))
	err = pgx.BeginFunc(ctx, p.accounts.pool, func(tx pgx.Tx) error {
		q := p.q.WithTx(tx)
		if err := q.CreateEmailFlow(ctx, db.CreateEmailFlowParams{
			TokenHash: id, Purpose: string(Signup), Email: email, EmailKey: key, PasswordHash: text(hash),
			CodeHash: noCode, CodeSentAt: timestamptz(now), CodeExpiresAt: timestamptz(now), ExpiresAt: expires,
		}); err != nil {
			return err
		}
		return q.ConfirmEmailFlow(ctx, db.ConfirmEmailFlowParams{TokenHash: id, ConfirmedAt: timestamptz(now), ExpiresAt: expires})
	})
	if err != nil {
		return "", Step{}, fmt.Errorf("create email flow: %w", redact(err))
	}
	return token, Step{Purpose: Signup, Email: email, Confirmed: true}, nil
}

// noCode is the code hash of a sign-up that skipped the code. It is not nil,
// which the database would take as NULL.
var noCode = []byte{}

// proved tells whether a code showed that the email is of this person.
func proved(f db.EmailFlow) bool { return len(f.CodeHash) > 0 }

// BeginReset sends a code to who forgot the password, if there is an account.
// The answer is the same when there is none.
func (p *Passwords) BeginReset(ctx context.Context, address, email string) (token string, step Step, err error) {
	email, key, err := parseEmail(email)
	if err != nil {
		return "", Step{}, err
	}
	return p.begin(ctx, address, db.CreateEmailFlowParams{Purpose: string(ResetPassword), Email: email, EmailKey: key}, "")
}

// BeginCreate sends a code to who is signed in and has no password yet.
func (p *Passwords) BeginCreate(ctx context.Context, address string, a Account) (token string, step Step, err error) {
	if a.HasPassword {
		return "", Step{}, ErrPasswordExists
	}
	return p.begin(ctx, address, db.CreateEmailFlowParams{
		Purpose: string(CreatePassword), Email: a.Email, EmailKey: emailKey(a.Email),
		AccountID: pgtype.Int8{Int64: int64(a.ID), Valid: true},
	}, "")
}

func (p *Passwords) begin(ctx context.Context, address string, f db.CreateEmailFlowParams, password string) (string, Step, error) {
	if !p.cfg.Confirm {
		return "", Step{}, ErrConfirmationOff
	}
	if err := p.takeCode(address, f.EmailKey); err != nil {
		return "", Step{}, err
	}
	token := rand.Text() + rand.Text()
	code := newCode()
	now := p.now()
	id := tokenHash(token)
	f.TokenHash, f.CodeHash = id, p.codeMAC(id, code)
	f.CodeSentAt, f.CodeExpiresAt, f.ExpiresAt = timestamptz(now), timestamptz(now.Add(p.cfg.CodeTTL)), timestamptz(now.Add(flowTTL))
	err := func() error {
		if password != "" {
			hash, err := hashPassword(ctx, password)
			if err != nil {
				return err
			}
			f.PasswordHash = text(hash)
		}
		err := pgx.BeginFunc(ctx, p.accounts.pool, func(tx pgx.Tx) error {
			q := p.q.WithTx(tx)
			// Only the newest code of an email works.
			if err := q.DeletePendingEmailFlows(ctx, db.DeletePendingEmailFlowsParams{EmailKey: f.EmailKey, Purpose: f.Purpose}); err != nil {
				return err
			}
			return q.CreateEmailFlow(ctx, f)
		})
		if err != nil {
			return fmt.Errorf("create email flow: %w", redact(err))
		}
		if err := p.send(ctx, Purpose(f.Purpose), f.Email, f.EmailKey, code); err != nil {
			_ = p.q.DeleteEmailFlow(ctx, id) // or it expires
			return err
		}
		return nil
	}()
	if err != nil {
		p.returnCode(address, f.EmailKey)
		return "", Step{}, err
	}
	return token, Step{Purpose: Purpose(f.Purpose), Email: f.Email, ResendIn: p.cfg.CodeInterval}, nil
}

// Step returns where the browser with this token is, or ErrFlowExpired.
func (p *Passwords) Step(ctx context.Context, token string) (Step, error) {
	id := tokenHash(token)
	f, err := p.q.GetEmailFlow(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) || err == nil && !p.now().Before(f.ExpiresAt.Time) {
		return Step{}, ErrFlowExpired
	}
	if err != nil {
		return Step{}, fmt.Errorf("get email flow: %w", redact(err))
	}
	return p.step(f), nil
}

func (p *Passwords) step(f db.EmailFlow) Step {
	return Step{
		Purpose: Purpose(f.Purpose), Email: f.Email, Confirmed: f.ConfirmedAt.Valid,
		ResendIn: max(0, p.cfg.CodeInterval-p.now().Sub(f.CodeSentAt.Time)),
	}
}

// Resend replaces the code by a new one.
func (p *Passwords) Resend(ctx context.Context, address, token string) (Step, error) {
	if !p.cfg.Confirm {
		return Step{}, ErrConfirmationOff
	}
	id := tokenHash(token)
	f, err := p.q.GetEmailFlow(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) || err == nil && (f.ConfirmedAt.Valid || !p.now().Before(f.ExpiresAt.Time)) {
		return Step{}, ErrFlowExpired
	}
	if err != nil {
		return Step{}, fmt.Errorf("get email flow: %w", redact(err))
	}
	if err := p.takeCode(address, f.EmailKey); err != nil {
		return Step{}, err
	}
	code, now := newCode(), p.now()
	f.CodeSentAt = timestamptz(now)
	n, err := p.q.RenewEmailFlowCode(ctx, db.RenewEmailFlowCodeParams{
		TokenHash: id, CodeHash: p.codeMAC(id, code), CodeSentAt: f.CodeSentAt,
		CodeExpiresAt: timestamptz(now.Add(p.cfg.CodeTTL)), ExpiresAt: timestamptz(now.Add(flowTTL)),
	})
	switch {
	case err != nil:
		err = fmt.Errorf("renew code: %w", redact(err))
	case n == 0: // confirmed or replaced meanwhile
		err = ErrFlowExpired
	default:
		err = p.send(ctx, Purpose(f.Purpose), f.Email, f.EmailKey, code)
	}
	if err != nil {
		p.returnCode(address, f.EmailKey)
		return Step{}, err
	}
	return p.step(f), nil
}

// Cancel forgets a request and what was typed for it.
func (p *Passwords) Cancel(ctx context.Context, token string) error {
	id := tokenHash(token)
	if err := p.q.DeleteEmailFlow(ctx, id); err != nil {
		return fmt.Errorf("delete email flow: %w", redact(err))
	}
	return nil
}

// Confirmed is what the right code did.
type Confirmed struct {
	// Session is the token of the session it opened, or "".
	Session string
	// Ended are the sessions of the old password.
	Ended []SessionID
	// NeedsNickname: there is no account yet; Create makes it.
	NeedsNickname bool
}

// Confirm checks the code. password is the new one, for the purposes that
// choose it here, and signedIn is who the browser is signed in as, or nil.
func (p *Passwords) Confirm(ctx context.Context, token, code, password string, signedIn *Account) (Confirmed, error) {
	step, err := p.Step(ctx, token)
	if err != nil {
		return Confirmed{}, err
	}
	key := emailKey(step.Email)
	hash := ""
	if step.Purpose != Signup {
		// First, so that a refused password does not cost the code.
		if err := checkPassword(password, key); err != nil {
			return Confirmed{}, err
		}
		if hash, err = hashPassword(ctx, password); err != nil {
			return Confirmed{}, err
		}
	}
	id := tokenHash(token)
	var done Confirmed
	var refused error // outside of the transaction, which must keep the count
	err = pgx.BeginFunc(ctx, p.accounts.pool, func(tx pgx.Tx) error {
		q := p.q.WithTx(tx)
		f, err := q.LockEmailFlow(ctx, id)
		if errors.Is(err, pgx.ErrNoRows) {
			refused = ErrFlowExpired
			return nil
		}
		if err != nil {
			return err
		}
		now := p.now()
		if f.ConfirmedAt.Valid || int(f.FailedAttempts) >= p.cfg.CodeAttempts || !now.Before(f.CodeExpiresAt.Time) {
			refused = ErrCodeExpired
			return nil
		}
		wrong := func() error {
			refused = ErrInvalidCode
			if int(f.FailedAttempts)+1 >= p.cfg.CodeAttempts {
				refused = ErrCodeExpired
			}
			return q.FailEmailFlow(ctx, id)
		}
		if !hmac.Equal(f.CodeHash, p.codeMAC(id, code)) {
			return wrong()
		}
		a, err := q.GetAccountByEmailKey(ctx, text(f.EmailKey))
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		exists := err == nil
		switch Purpose(f.Purpose) {
		case Signup:
			if !exists {
				done.NeedsNickname = true
				return q.ConfirmEmailFlow(ctx, db.ConfirmEmailFlowParams{
					TokenHash: id, ConfirmedAt: timestamptz(now), ExpiresAt: timestamptz(now.Add(p.cfg.SignupTTL)),
				})
			}
			done, err = p.attach(ctx, q, a, f.PasswordHash.String, a.PasswordHash.Valid)
		case ResetPassword:
			if !exists { // a lucky guess of a code that was never sent
				return wrong()
			}
			done, err = p.attach(ctx, q, a, hash, true)
		case CreatePassword:
			switch {
			case signedIn == nil || int64(signedIn.ID) != f.AccountID.Int64:
				refused = ErrSignedOut
				return nil
			case !exists || a.PasswordHash.Valid:
				refused = ErrPasswordExists
				return nil
			}
			err = q.SetPassword(ctx, db.SetPasswordParams{ID: a.ID, PasswordHash: text(hash)})
		}
		if err != nil {
			return err
		}
		return q.DeleteEmailFlow(ctx, id)
	})
	if err != nil {
		return Confirmed{}, fmt.Errorf("confirm code: %w", redact(err))
	}
	if refused != nil {
		return Confirmed{}, refused
	}
	p.logins.clear(key) // they proved who they are
	return done, nil
}

// attach gives an account a password and opens a session, for who proved to
// own its email. With replace, the other sessions end: someone else may be in
// them.
func (p *Passwords) attach(ctx context.Context, q *db.Queries, a db.Account, hash string, replace bool) (Confirmed, error) {
	id := wallet.AccountID(a.ID)
	if _, err := wallet.Lock(ctx, q, id); err != nil {
		return Confirmed{}, err
	}
	if err := q.SetPassword(ctx, db.SetPasswordParams{ID: a.ID, PasswordHash: text(hash)}); err != nil {
		return Confirmed{}, err
	}
	if err := q.VerifyEmail(ctx, a.ID); err != nil {
		return Confirmed{}, err
	}
	var done Confirmed
	if replace {
		hashes, err := q.DeleteAccountSessions(ctx, a.ID)
		if err != nil {
			return Confirmed{}, err
		}
		done.Ended = sessionIDs(hashes)
	}
	var err error
	done.Session, err = p.accounts.sessions.open(ctx, q, id)
	return done, err
}

// Create makes the account of a confirmed sign-up. created is false when the
// same person got one meanwhile, with Google: it opens that one.
func (p *Passwords) Create(ctx context.Context, address, token, nickname string) (done Confirmed, created bool, err error) {
	if _, ok := p.signups.take(address); !ok {
		return Confirmed{}, false, ErrSignupLimit
	}
	defer func() {
		if !created {
			p.signups.giveBack(address)
		}
	}()
	id := tokenHash(token)
	// confirmed runs f with the locked request, and ends it.
	confirmed := func(f func(*db.Queries, db.EmailFlow) error) error {
		return pgx.BeginFunc(ctx, p.accounts.pool, func(tx pgx.Tx) error {
			q := p.q.WithTx(tx)
			flow, err := q.LockEmailFlow(ctx, id)
			if errors.Is(err, pgx.ErrNoRows) || err == nil && (!flow.ConfirmedAt.Valid || !p.now().Before(flow.ExpiresAt.Time)) {
				return ErrFlowExpired
			}
			if err != nil {
				return fmt.Errorf("lock email flow: %w", redact(err))
			}
			if err := f(q, flow); err != nil {
				return err
			}
			return q.DeleteEmailFlow(ctx, id)
		})
	}
	err = confirmed(func(q *db.Queries, f db.EmailFlow) error {
		done.Session, err = p.accounts.insert(ctx, q, db.CreateAccountParams{PasswordHash: f.PasswordHash, Email: text(f.Email), EmailVerified: proved(f)}, nickname)
		return err
	})
	if !isUnique(err) {
		return done, err == nil, err
	}
	// Lost a race: for the same email, or for the nickname.
	err = confirmed(func(q *db.Queries, f db.EmailFlow) error {
		a, err := q.GetAccountByEmailKey(ctx, text(f.EmailKey))
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNicknameInUse
		}
		if err != nil {
			return fmt.Errorf("get account by email: %w", redact(err))
		}
		if !proved(f) {
			return ErrEmailInUse
		}
		done, err = p.attach(ctx, q, a, f.PasswordHash.String, a.PasswordHash.Valid)
		return err
	})
	return done, false, err
}

// Change replaces the password of who is signed in, and ends their other
// sessions, which it returns.
func (p *Passwords) Change(ctx context.Context, a Account, current SessionID, old, password string) ([]SessionID, error) {
	key := emailKey(a.Email)
	if err := checkPassword(password, key); err != nil {
		return nil, err
	}
	stored, err := p.byEmail(ctx, key)
	if err != nil {
		return nil, err
	}
	if !stored.PasswordHash.Valid {
		return nil, ErrNoPassword
	}
	if err := p.check(ctx, key, stored, old); errors.Is(err, ErrWrongCredentials) {
		return nil, ErrWrongPassword
	} else if err != nil {
		return nil, err
	}
	hash, err := hashPassword(ctx, password)
	if err != nil {
		return nil, err
	}
	var ended []SessionID
	err = pgx.BeginFunc(ctx, p.accounts.pool, func(tx pgx.Tx) error {
		q := p.q.WithTx(tx)
		now, err := wallet.Lock(ctx, q, a.ID)
		if err != nil {
			return err
		}
		if now.PasswordHash != stored.PasswordHash { // changed elsewhere since the check
			return ErrWrongPassword
		}
		if err := q.SetPassword(ctx, db.SetPasswordParams{ID: int64(a.ID), PasswordHash: text(hash)}); err != nil {
			return err
		}
		hashes, err := q.DeleteOtherSessions(ctx, db.DeleteOtherSessionsParams{AccountID: int64(a.ID), TokenHash: current[:]})
		ended = sessionIDs(hashes)
		return err
	})
	if err != nil {
		return nil, fmt.Errorf("change password: %w", redact(err))
	}
	return ended, nil
}

// takeCode counts one email, or says why it cannot be sent.
func (p *Passwords) takeCode(address, key string) error {
	wait, ok := p.codesByEmail.take(key)
	if !ok && wait > 0 {
		return TooSoonError{For: wait}
	}
	if !ok {
		return ErrCodeLimit
	}
	if _, ok := p.codesByAddress.take(address); !ok {
		p.codesByEmail.giveBack(key)
		return ErrCodeLimit
	}
	return nil
}

func (p *Passwords) returnCode(address, key string) {
	p.codesByEmail.giveBack(key)
	p.codesByAddress.giveBack(address)
}

func tokenHash(token string) []byte {
	h := sha256.Sum256([]byte(token))
	return h[:]
}

func newCode() string {
	n, _ := rand.Int(rand.Reader, big.NewInt(1_000_000)) // never fails
	return fmt.Sprintf("%06d", n.Int64())
}

// codeMAC is what the database keeps of a code: a plain digest of 6 digits is
// easy to reverse.
func (p *Passwords) codeMAC(flow []byte, code string) []byte {
	m := hmac.New(sha256.New, p.secret)
	m.Write([]byte("email_code:"))
	m.Write(flow)
	m.Write([]byte(code))
	return m.Sum(nil)
}

var subjects = map[Purpose]struct{ subject, use string }{
	Signup:         {"Seu código para entrar no PokerBagres", "Use este código para confirmar seu e-mail no PokerBagres:"},
	ResetPassword:  {"Seu código para trocar a senha do PokerBagres", "Use este código para escolher uma nova senha no PokerBagres:"},
	CreatePassword: {"Seu código para criar uma senha no PokerBagres", "Use este código para criar uma senha no PokerBagres:"},
}

// send delivers a code. For a forgotten password it goes in the background,
// and only if there is an account: neither the time nor an error may tell.
func (p *Passwords) send(ctx context.Context, purpose Purpose, email, key, code string) error {
	s := subjects[purpose]
	body := fmt.Sprintf("%s\n\n%s\n\nEle vale por %d minutos, só no navegador em que você o pediu.\nSe não foi você, ignore esta mensagem: nada muda.\n",
		s.use, code, int(p.cfg.CodeTTL.Minutes()))
	deliver := func(ctx context.Context, to string) error {
		if err := p.mailer.Send(ctx, to, s.subject, body); err != nil {
			p.log.Error("send code", "purpose", string(purpose), "error", err)
			return ErrMailDown
		}
		return nil
	}
	if purpose != ResetPassword {
		return deliver(ctx, email)
	}
	a, err := p.byEmail(ctx, key)
	if err != nil {
		return err
	}
	if a.ID != 0 {
		// The address of the account, not the one typed now.
		p.sending.Go(func() { _ = deliver(context.WithoutCancel(ctx), a.Email.String) })
	}
	return nil
}

// DeleteExpiredFlows erases the requests for a code that were not finished.
func DeleteExpiredFlows(ctx context.Context, pool *pgxpool.Pool, now time.Time) error {
	if err := db.New(pool).DeleteExpiredEmailFlows(ctx, timestamptz(now)); err != nil {
		return fmt.Errorf("delete expired email flows: %w", redact(err))
	}
	return nil
}
