package account

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mathsant/pokerbagres-web/internal/db"
	"github.com/mathsant/pokerbagres-web/internal/wallet"
)

// SessionCookieName is the cookie that carries the session token.
const SessionCookieName = "pb_session"

// ErrSignedOut: no session, or one that ended or expired.
var ErrSignedOut = errors.New("account: signed out")

// Account is one person with an account.
type Account struct {
	ID       wallet.AccountID
	Email    string
	Nickname string
	// The ways in that it has: at least one.
	HasGoogle, HasPassword bool
}

// LogValue keeps personal data out of logs.
func (a Account) LogValue() slog.Value { return slog.Int64Value(int64(a.ID)) }

// SessionID names a session inside the server. It is the digest of the token,
// which only the browser has.
type SessionID [sha256.Size]byte

// sessionTouch is how often use is written down.
const sessionTouch = time.Hour

// Sessions keeps who is signed in.
type Sessions struct {
	q   *db.Queries
	ttl time.Duration
	now func() time.Time
}

// NewSessions returns the sessions, each lasting ttl since its last use.
func NewSessions(pool *pgxpool.Pool, ttl time.Duration, now func() time.Time) *Sessions {
	return &Sessions{q: db.New(pool), ttl: ttl, now: now}
}

// open starts a session with q, which may be bound to a transaction, and
// drops the expired ones of the account.
func (s *Sessions) open(ctx context.Context, q *db.Queries, id wallet.AccountID) (token string, err error) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	token = b64.EncodeToString(raw)
	now := s.now()
	if err := q.DeleteExpiredSessions(ctx, db.DeleteExpiredSessionsParams{AccountID: int64(id), ExpiresAt: timestamptz(now)}); err != nil {
		return "", fmt.Errorf("delete expired sessions: %w", err)
	}
	h := SessionOf(token)
	if err := q.CreateSession(ctx, db.CreateSessionParams{
		TokenHash: h[:], AccountID: int64(id), CreatedAt: timestamptz(now), ExpiresAt: timestamptz(now.Add(s.ttl)),
	}); err != nil {
		return "", fmt.Errorf("create session: %w", err)
	}
	return token, nil
}

// Find returns the account of a token, or ErrSignedOut, and counts as use.
// renewed says that the cookie should be sent again with a new age.
func (s *Sessions) Find(ctx context.Context, token string) (a Account, id SessionID, renewed bool, err error) {
	id = SessionOf(token)
	r, err := s.q.GetSession(ctx, id[:])
	if errors.Is(err, pgx.ErrNoRows) {
		return Account{}, id, false, ErrSignedOut
	}
	if err != nil {
		return Account{}, id, false, fmt.Errorf("get session: %w", err)
	}
	now := s.now()
	if !now.Before(r.ExpiresAt.Time) {
		return Account{}, id, false, ErrSignedOut
	}
	if now.Sub(r.LastUsedAt.Time) >= sessionTouch {
		if err := s.q.TouchSession(ctx, db.TouchSessionParams{
			TokenHash: id[:], LastUsedAt: timestamptz(now), ExpiresAt: timestamptz(now.Add(s.ttl)),
		}); err != nil {
			return Account{}, id, false, fmt.Errorf("touch session: %w", err)
		}
		renewed = true
	}
	return Account{
		ID: wallet.AccountID(r.AccountID), Email: r.Email.String, Nickname: r.Nickname.String,
		HasGoogle: r.HasGoogle, HasPassword: r.HasPassword,
	}, id, renewed, nil
}

// End ends one session; the others of the account go on.
func (s *Sessions) End(ctx context.Context, id SessionID) error {
	if err := s.q.DeleteSession(ctx, id[:]); err != nil {
		return fmt.Errorf("delete session: %w", err)
	}
	return nil
}

// Cookie builds the session cookie; an empty token erases it.
func (s *Sessions) Cookie(token string, secure bool) *http.Cookie {
	return PrivateCookie(SessionCookieName, token, s.ttl, secure)
}

// PrivateCookie is a cookie that scripts cannot read and that other sites
// cannot send with their requests; an empty value erases it.
func PrivateCookie(name, value string, ttl time.Duration, secure bool) *http.Cookie {
	c := &http.Cookie{
		Name: name, Value: value, Path: "/", MaxAge: int(ttl.Seconds()),
		HttpOnly: true, Secure: secure, SameSite: http.SameSiteLaxMode,
	}
	if value == "" {
		c.MaxAge = -1
	}
	return c
}

// SessionOf returns the id of the session with this token.
func SessionOf(token string) SessionID { return sha256.Sum256([]byte(token)) }

func timestamptz(t time.Time) pgtype.Timestamptz { return pgtype.Timestamptz{Time: t, Valid: true} }
