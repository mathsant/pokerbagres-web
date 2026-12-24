package account

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mathsant/pokerbagres-web/internal/db"
	"github.com/mathsant/pokerbagres-web/internal/wallet"
)

var (
	// ErrNicknameInUse: another account has this nickname.
	ErrNicknameInUse = errors.New("account: nickname in use")
	// ErrEmailUnverified: Google does not vouch for the email.
	ErrEmailUnverified = errors.New("account: email not verified by Google")
	// ErrEmailInUse: the account with this email has another Google, or was not
	// proved to be of the same person.
	ErrEmailInUse = errors.New("account: email in use")
)

// SeatedError refuses changing or deleting an account that is seated at a
// wallet table.
type SeatedError struct{ Code, Name string }

func (e SeatedError) Error() string { return "account: seated at table " + e.Code }

// ErrInTournament refuses the same to who waits for or plays a Sit & Go, or
// plays a match of a league.
var ErrInTournament = errors.New("account: in a tournament")

// NicknameRule checks a nickname and returns it trimmed, with the key that
// compares nicknames. The rules live in internal/table, which uses this package.
type NicknameRule func(string) (nickname, key string, err error)

// Service creates, changes and erases accounts.
type Service struct {
	pool     *pgxpool.Pool
	q        *db.Queries
	sessions *Sessions
	nickname NicknameRule
	welcome  int64
	now      func() time.Time
}

// NewService returns a Service that gives welcome chips to each new account.
func NewService(pool *pgxpool.Pool, sessions *Sessions, nickname NicknameRule, welcome int64, now func() time.Time) *Service {
	return &Service{pool: pool, q: db.New(pool), sessions: sessions, nickname: nickname, welcome: welcome, now: now}
}

// SignIn opens a session for the account of a Google identity. An account
// with the same email and no Google yet becomes theirs too (spec 007, E7). ok
// is false when there is none; nothing is stored then.
func (s *Service) SignIn(ctx context.Context, who Identity) (token string, ok bool, err error) {
	a, err := s.q.GetAccountByGoogleSubject(ctx, text(who.Subject))
	if errors.Is(err, pgx.ErrNoRows) {
		if !who.Verified {
			return "", false, ErrEmailUnverified
		}
		a, err = s.link(ctx, who)
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, fmt.Errorf("get account: %w", redact(err))
	}
	token, err = s.sessions.open(ctx, s.q, wallet.AccountID(a.ID))
	return token, err == nil, err
}

// link gives a new Google identity the account that has its email, or returns
// pgx.ErrNoRows.
func (s *Service) link(ctx context.Context, who Identity) (db.Account, error) {
	a, err := s.q.GetAccountByEmailKey(ctx, text(emailKey(who.Email)))
	if err != nil {
		return db.Account{}, err
	}
	if !a.EmailVerified {
		// Whoever made it may not own the email, and knows the password.
		return db.Account{}, ErrEmailInUse
	}
	n, err := s.q.LinkGoogle(ctx, db.LinkGoogleParams{ID: a.ID, GoogleSubject: text(who.Subject)})
	if err != nil && !isUnique(err) {
		return db.Account{}, err
	}
	if n == 1 {
		return a, nil
	}
	// It has a Google: another one, or this one since a moment ago.
	a, err = s.q.GetAccountByGoogleSubject(ctx, text(who.Subject))
	if errors.Is(err, pgx.ErrNoRows) {
		return db.Account{}, ErrEmailInUse
	}
	return a, err
}

const uniqueViolation = "23505"

// Create makes the account with its welcome chips and first session, all or
// nothing. When the identity already has an account, as with two requests at
// once, it opens a session of that one and created is false.
func (s *Service) Create(ctx context.Context, who Identity, nickname string) (token string, created bool, err error) {
	if token, ok, err := s.SignIn(ctx, who); ok || err != nil {
		return token, false, err
	}
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		token, err = s.insert(ctx, s.q.WithTx(tx), db.CreateAccountParams{GoogleSubject: text(who.Subject), Email: text(who.Email), EmailVerified: true}, nickname)
		return err
	})
	if isUnique(err) {
		// Lost a race: for the same person, or for the nickname.
		if token, ok, err := s.SignIn(ctx, who); ok || err != nil {
			return token, false, err
		}
		return "", false, ErrNicknameInUse
	}
	if err != nil {
		return "", false, err
	}
	return token, true, nil
}

// insert writes a new account, with its ways in and email in p, within the
// caller's transaction, and opens its first session.
func (s *Service) insert(ctx context.Context, q *db.Queries, p db.CreateAccountParams, nickname string) (token string, err error) {
	nick, key, err := s.nickname(nickname)
	if err != nil {
		return "", err
	}
	p.EmailKey = text(emailKey(p.Email.String))
	p.Nickname, p.NicknameKey, p.CreatedAt = text(nick), text(key), timestamptz(s.now())
	id, err := q.CreateAccount(ctx, p)
	if isUnique(err) {
		return "", err
	}
	if err != nil {
		// A database error may quote the row: keep it out of logs.
		return "", fmt.Errorf("create account: %w", redact(err))
	}
	if err := wallet.PostWelcome(ctx, q, wallet.AccountID(id), s.welcome, s.now()); err != nil {
		return "", err
	}
	return s.sessions.open(ctx, q, wallet.AccountID(id))
}

// Rename changes the nickname of an account that is not seated and returns it
// as stored.
func (s *Service) Rename(ctx context.Context, id wallet.AccountID, nickname string) (string, error) {
	nick, key, err := s.nickname(nickname)
	if err != nil {
		return "", err
	}
	err = s.unseated(ctx, id, func(q *db.Queries) error {
		return q.RenameAccount(ctx, db.RenameAccountParams{ID: int64(id), Nickname: text(nick), NicknameKey: text(key)})
	})
	if isUnique(err) {
		return "", ErrNicknameInUse
	}
	if err != nil {
		return "", redact(err)
	}
	return nick, nil
}

// Delete erases the personal data of an account that is not seated, ends its
// balance and its sessions, which it returns. The ledger stays, with no name.
func (s *Service) Delete(ctx context.Context, id wallet.AccountID) ([]SessionID, error) {
	var ended []SessionID
	err := s.unseated(ctx, id, func(q *db.Queries) error {
		if err := wallet.PostClosing(ctx, q, id, s.now()); err != nil {
			return err
		}
		hashes, err := q.DeleteAccountSessions(ctx, int64(id))
		if err != nil {
			return err
		}
		ended = sessionIDs(hashes)
		if err := q.DeleteAccountEmailFlows(ctx, int64(id)); err != nil {
			return err
		}
		if err := q.AnonymizeAccountPlayers(ctx, pgtype.Int8{Int64: int64(id), Valid: true}); err != nil {
			return err
		}
		if err := q.AnonymizeTournamentPlayers(ctx, int64(id)); err != nil {
			return err
		}
		if _, err := q.LockAccountLeagues(ctx, int64(id)); err != nil {
			return err
		}
		if err := q.LeaveLeagues(ctx, db.LeaveLeaguesParams{AccountID: int64(id), Now: timestamptz(s.now())}); err != nil {
			return err
		}
		return q.EraseAccount(ctx, db.EraseAccountParams{ID: int64(id), DeletedAt: timestamptz(s.now())})
	})
	if err != nil {
		return nil, redact(err)
	}
	return ended, nil
}

// unseated runs f in a transaction that holds the account, which cannot take
// a seat meanwhile, or returns SeatedError or ErrInTournament.
func (s *Service) unseated(ctx context.Context, id wallet.AccountID, f func(*db.Queries) error) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		if _, err := wallet.Lock(ctx, q, id); err != nil {
			return err
		}
		seat, err := q.GetAccountSeat(ctx, pgtype.Int8{Int64: int64(id), Valid: true})
		if err == nil {
			return SeatedError{Code: seat.Code, Name: seat.Name}
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		playing, err := q.IsInTournament(ctx, int64(id))
		if err != nil {
			return err
		}
		if playing {
			return ErrInTournament
		}
		return f(q)
	})
}

func isUnique(err error) bool {
	var pg *pgconn.PgError
	return errors.As(err, &pg) && pg.Code == uniqueViolation
}

// redact keeps only the code of a database error: its detail may carry the
// values of the row.
func redact(err error) error {
	var pg *pgconn.PgError
	if errors.As(err, &pg) {
		return fmt.Errorf("account: database error %s (%s)", pg.Code, pg.ConstraintName)
	}
	return err
}

func sessionIDs(hashes [][]byte) []SessionID {
	ids := make([]SessionID, 0, len(hashes))
	for _, h := range hashes {
		ids = append(ids, SessionID(h))
	}
	return ids
}

func text(s string) pgtype.Text { return pgtype.Text{String: s, Valid: true} }
