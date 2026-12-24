package account

import (
	"bytes"
	"errors"
	"log/slog"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mathsant/pokerbagres-web/internal/dbtest"
	"github.com/mathsant/pokerbagres-web/internal/wallet"
)

var errBadNickname = errors.New("bad nickname")

type fixture struct {
	passwords *Passwords
	mail      *outbox

	pool     *pgxpool.Pool
	sessions *Sessions
	accounts *Service
	wallets  *wallet.Service
	now      time.Time
}

func setup(t *testing.T) *fixture {
	f := &fixture{pool: dbtest.Schema(t, true), now: time.Date(2026, 12, 23, 12, 0, 0, 0, time.UTC)}
	now := func() time.Time { return f.now }
	f.sessions = NewSessions(f.pool, 30*24*time.Hour, now)
	f.accounts = NewService(f.pool, f.sessions, func(s string) (string, string, error) {
		if s == "" {
			return "", "", errBadNickname
		}
		return s, strings.ToLower(s), nil
	}, 15000, now)
	f.mail = &outbox{}
	f.passwords = NewPasswords(f.accounts, f.mail, DefaultPasswordConfig(), []byte("secret"), slog.New(slog.DiscardHandler))
	f.wallets = wallet.NewService(f.pool, wallet.DefaultConfig(), now)
	return f
}

func who(name string) Identity {
	return Identity{Subject: "sub-" + name, Email: name + "@example.com", Verified: true}
}

func (f *fixture) create(t *testing.T, name string) (string, Account) {
	t.Helper()
	token, created, err := f.accounts.Create(t.Context(), who(name), name)
	if err != nil || !created {
		t.Fatalf("create %s: %v, %v", name, created, err)
	}
	return token, f.find(t, token)
}

func (f *fixture) find(t *testing.T, token string) Account {
	t.Helper()
	a, _, _, err := f.sessions.Find(t.Context(), token)
	if err != nil {
		t.Fatal(err)
	}
	return a
}

func (f *fixture) count(t *testing.T, sql string, args ...any) (n int) {
	t.Helper()
	if err := f.pool.QueryRow(t.Context(), sql, args...).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func (f *fixture) seat(t *testing.T, id wallet.AccountID, nick string) {
	t.Helper()
	if _, err := f.pool.Exec(t.Context(), `WITH t AS (INSERT INTO tables (code, name, small_blind, big_blind, seat_count, host_guest_id, status, chip_kind)
		VALUES ('ABCDEFGH', 'Mesa', 50, 100, 6, 'g', 'open', 'wallet') RETURNING id)
		INSERT INTO table_players (table_id, guest_id, account_id, nickname, nickname_key, seat, stack, status)
		SELECT id, 'acct:1', $1, $2, $2, 0, 100, 'active' FROM t`, int64(id), nick); err != nil {
		t.Fatal(err)
	}
}

func TestSessions(t *testing.T) {
	f := setup(t)
	ctx := t.Context()
	token, a := f.create(t, "Ana")
	if a.Nickname != "Ana" || a.Email != "Ana@example.com" {
		t.Fatalf("account = %+v", a)
	}
	if f.count(t, "SELECT count(*) FROM sessions WHERE position($1::bytea in token_hash) > 0", []byte(token)[:16]) != 0 {
		t.Fatal("the token is in the database")
	}
	other, ok, err := f.accounts.SignIn(ctx, who("Ana"))
	if err != nil || !ok || other == token {
		t.Fatalf("second device: %v, %v", ok, err)
	}

	// Use renews: 29 days twice is more than 30 days after the start.
	for range 2 {
		f.now = f.now.Add(29 * 24 * time.Hour)
		if _, _, renewed, err := f.sessions.Find(ctx, token); err != nil || !renewed {
			t.Fatalf("after 29 days: %v, %v", renewed, err)
		}
	}
	if _, _, renewed, _ := f.sessions.Find(ctx, token); renewed {
		t.Fatal("renewed twice in the same hour")
	}
	if _, _, _, err := f.sessions.Find(ctx, other); !errors.Is(err, ErrSignedOut) {
		t.Fatalf("unused session after 58 days: %v", err)
	}

	other, _, _ = f.accounts.SignIn(ctx, who("Ana"))
	_, id, _, _ := f.sessions.Find(ctx, token)
	if err := f.sessions.End(ctx, id); err != nil {
		t.Fatal(err)
	}
	if _, _, _, err := f.sessions.Find(ctx, token); !errors.Is(err, ErrSignedOut) {
		t.Fatalf("ended session: %v", err)
	}
	f.find(t, other) // the other device goes on
}

func TestCreate(t *testing.T) {
	f := setup(t)
	ctx := t.Context()
	if _, ok, err := f.accounts.SignIn(ctx, who("Ana")); ok || err != nil || f.count(t, "SELECT count(*) FROM accounts") != 0 {
		t.Fatalf("sign in with no account: %v, %v", ok, err)
	}
	if _, _, err := f.accounts.Create(ctx, who("Ana"), ""); !errors.Is(err, errBadNickname) {
		t.Fatalf("bad nickname: %v", err)
	}

	// The same person at once, with different nicknames: one account, 15,000 once.
	var wg sync.WaitGroup
	tokens := make([]string, 8)
	for i := range tokens {
		wg.Go(func() {
			token, _, err := f.accounts.Create(ctx, who("Ana"), strings.Repeat("A", i+1))
			if err != nil {
				t.Error(err)
			}
			tokens[i] = token
		})
	}
	wg.Wait()
	if t.Failed() {
		return
	}
	a := f.find(t, tokens[0])
	for _, token := range tokens {
		if f.find(t, token) != a {
			t.Fatal("tokens of different accounts")
		}
	}
	w, err := f.wallets.Get(ctx, a.ID)
	if err != nil || w.Balance != 15000 || f.count(t, "SELECT count(*) FROM wallet_entries") != 1 {
		t.Fatalf("wallet = %+v, %v", w, err)
	}

	if _, _, err := f.accounts.Create(ctx, who("Bia"), strings.ToLower(a.Nickname)); !errors.Is(err, ErrNicknameInUse) {
		t.Fatalf("taken nickname: %v", err)
	}
	if n := f.count(t, "SELECT count(*) FROM accounts"); n != 1 {
		t.Fatalf("%d accounts", n)
	}
}

func TestRenameAndDelete(t *testing.T) {
	f := setup(t)
	ctx := t.Context()
	token, ana := f.create(t, "Ana")
	f.create(t, "Bia")
	if _, err := f.accounts.Rename(ctx, ana.ID, "BIA"); !errors.Is(err, ErrNicknameInUse) {
		t.Fatalf("rename to a taken one: %v", err)
	}
	if _, err := f.accounts.Rename(ctx, ana.ID, "Aninha"); err != nil || f.find(t, token).Nickname != "Aninha" {
		t.Fatalf("rename: %v", err)
	}

	f.seat(t, ana.ID, "Aninha")
	var seated SeatedError
	if _, err := f.accounts.Rename(ctx, ana.ID, "Outra"); !errors.As(err, &seated) || seated.Name != "Mesa" {
		t.Fatalf("rename while seated: %v", err)
	}
	if _, err := f.accounts.Delete(ctx, ana.ID); !errors.As(err, &seated) {
		t.Fatalf("delete while seated: %v", err)
	}
	if _, err := f.pool.Exec(ctx, "UPDATE table_players SET seat = NULL, stack = 0, status = 'left'"); err != nil {
		t.Fatal(err)
	}

	// The same while in a tournament, queued or playing (spec 008, RF-032).
	if _, err := f.pool.Exec(ctx, `WITH t AS (INSERT INTO tournaments (buy_in, seat_count, status, structure, table_id, created_at)
		SELECT 500, 2, 'running', '{}', id, now() FROM tables RETURNING id)
		INSERT INTO tournament_players (tournament_id, account_id, joined_at) SELECT id, $1, now() FROM t`, int64(ana.ID)); err != nil {
		t.Fatal(err)
	}
	if _, err := f.accounts.Rename(ctx, ana.ID, "Outra"); !errors.Is(err, ErrInTournament) {
		t.Fatalf("rename in a tournament: %v", err)
	}
	if _, err := f.accounts.Delete(ctx, ana.ID); !errors.Is(err, ErrInTournament) {
		t.Fatalf("delete in a tournament: %v", err)
	}
	// Once out, its seat there loses the nickname too, with no account_id.
	if _, err := f.pool.Exec(ctx, "UPDATE tournament_players SET ended_at = now(), seat = 0"); err != nil {
		t.Fatal(err)
	}
	if _, err := f.pool.Exec(ctx, "UPDATE table_players SET account_id = NULL, seat = 0, status = 'busted'"); err != nil {
		t.Fatal(err)
	}

	ended, err := f.accounts.Delete(ctx, ana.ID)
	if err != nil || len(ended) != 1 {
		t.Fatalf("delete: %d sessions, %v", len(ended), err)
	}
	if _, _, _, err := f.sessions.Find(ctx, token); !errors.Is(err, ErrSignedOut) {
		t.Fatalf("session of a deleted account: %v", err)
	}
	if n := f.count(t, "SELECT count(*) FROM table_players WHERE nickname = 'Aninha' OR NOT anonymized"); n != 0 {
		t.Fatal("the nickname stayed on a scoreboard")
	}
	if n := f.count(t, "SELECT sum(amount) FROM wallet_entries WHERE account_id = $1", int64(ana.ID)); n != 0 {
		t.Fatalf("balance %d after deleting", n)
	}
	if _, err := f.accounts.Rename(ctx, ana.ID, "Volta"); !errors.Is(err, wallet.ErrAccountGone) {
		t.Fatalf("rename a deleted account: %v", err)
	}

	_, again := f.create(t, "Ana")
	if w, err := f.wallets.Get(ctx, again.ID); err != nil || again.ID == ana.ID || w.Balance != 15000 {
		t.Fatalf("starting over: %+v, %v", w, err)
	}
}

func TestLogHasNoPersonalData(t *testing.T) {
	var buf bytes.Buffer
	log := slog.New(slog.NewJSONHandler(&buf, nil))
	log.Info("x", "account", Account{ID: 7, Email: "ana@example.com", Nickname: "Ana"}, "who", who("Ana"))
	if s := buf.String(); strings.Contains(s, "example.com") || strings.Contains(s, "sub-") || !strings.Contains(s, "7") {
		t.Fatal(s)
	}
}

func TestGoogleByEmail(t *testing.T) {
	f := setup(t)
	ctx := t.Context()
	unverified := who("Ana")
	unverified.Verified = false
	if _, _, err := f.accounts.SignIn(ctx, unverified); !errors.Is(err, ErrEmailUnverified) {
		t.Fatalf("sign in: %v", err)
	}
	if _, _, err := f.accounts.Create(ctx, unverified, "Ana"); !errors.Is(err, ErrEmailUnverified) || f.count(t, "SELECT count(*) FROM accounts") != 0 {
		t.Fatalf("create: %v", err)
	}
	_, ana := f.create(t, "Ana")
	if _, ok, err := f.accounts.SignIn(ctx, unverified); !ok || err != nil {
		t.Fatalf("a Google that already has an account: %v, %v", ok, err)
	}

	// The email of an account that has another Google.
	other := Identity{Subject: "sub-other", Email: "ANA@example.com", Verified: true}
	if _, _, err := f.accounts.SignIn(ctx, other); !errors.Is(err, ErrEmailInUse) {
		t.Fatalf("second Google: %v", err)
	}

	// With only a password, it opens the same account, once verified.
	if _, err := f.pool.Exec(ctx, "UPDATE accounts SET google_subject = NULL, password_hash = 'h'"); err != nil {
		t.Fatal(err)
	}
	other.Verified = false
	if _, _, err := f.accounts.SignIn(ctx, other); !errors.Is(err, ErrEmailUnverified) {
		t.Fatalf("link an unverified email: %v", err)
	}
	other.Verified = true
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			if token, ok, err := f.accounts.SignIn(ctx, other); !ok || err != nil {
				t.Errorf("link: %v, %v", ok, err)
			} else if a := f.find(t, token); a.ID != ana.ID || !a.HasGoogle || !a.HasPassword {
				t.Errorf("account = %+v", a)
			}
		})
	}
	wg.Wait()
	if n := f.count(t, "SELECT count(*) FROM wallet_entries"); n != 1 {
		t.Fatalf("%d entries", n)
	}
}
