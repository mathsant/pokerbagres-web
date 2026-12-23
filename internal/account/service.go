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

// ErrNicknameInUse: another account has this nickname.
var ErrNicknameInUse = errors.New("account: nickname in use")

// SeatedError refuses changing or deleting an account that is seated at a
// wallet table.
type SeatedError struct{ Code, Name string }

func (e SeatedError) Error() string { return "account: seated at table " + e.Code }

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

// SignIn opens a session for the account of a Google identity. ok is false
// when there is none yet; nothing is stored then.
func (s *Service) SignIn(ctx context.Context, who Identity) (token string, ok bool, err error) {
	a, err := s.q.GetAccountByGoogleSubject(ctx, text(who.Subject))
	if errors.Is(err, pgx.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, fmt.Errorf("get account: %w", err)
	}
	token, err = s.sessions.open(ctx, s.q, wallet.AccountID(a.ID))
	return token, err == nil, err
}

const uniqueViolation = "23505"

// Create makes the account with its welcome chips and first session, all or
// nothing. When the identity already has an account, as with two requests at
// once, it opens a session of that one and created is false.
func (s *Service) Create(ctx context.Context, who Identity, nickname string) (token string, created bool, err error) {
	if token, ok, err := s.SignIn(ctx, who); ok || err != nil {
		return token, false, err
	}
	nick, key, err := s.nickname(nickname)
	if err != nil {
		return "", false, err
	}
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		id, err := q.CreateAccount(ctx, db.CreateAccountParams{
			GoogleSubject: text(who.Subject), Email: text(who.Email), Nickname: text(nick), NicknameKey: text(key),
			CreatedAt: timestamptz(s.now()),
		})
		if err != nil {
			return err
		}
		if err := wallet.PostWelcome(ctx, q, wallet.AccountID(id), s.welcome, s.now()); err != nil {
			return err
		}
		token, err = s.sessions.open(ctx, q, wallet.AccountID(id))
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
		// A database error may quote the row: keep it out of logs.
		return "", false, fmt.Errorf("create account: %w", redact(err))
	}
	return token, true, nil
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
		for _, h := range hashes {
			ended = append(ended, SessionID(h))
		}
		if err := q.AnonymizeAccountPlayers(ctx, pgtype.Int8{Int64: int64(id), Valid: true}); err != nil {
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
// a seat meanwhile, or returns SeatedError.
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

func text(s string) pgtype.Text { return pgtype.Text{String: s, Valid: true} }
