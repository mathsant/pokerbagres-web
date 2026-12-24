package wallet

import (
	"context"
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mathsant/pokerbagres-web/internal/db"
)

// Config holds the amounts of the free chips.
type Config struct {
	Welcome        int64
	Refill         int64
	RefillInterval time.Duration
}

// DefaultConfig returns the values of the spec.
func DefaultConfig() Config {
	return Config{Welcome: 15000, Refill: 15000, RefillInterval: 4 * time.Hour}
}

// Validate reports the first invalid value.
func (c Config) Validate() error {
	if c.Welcome <= 0 || c.Refill <= 0 || c.RefillInterval <= 0 {
		return errors.New("wallet: welcome chips, refill chips and refill interval must be positive")
	}
	return nil
}

// Wallet is what the owner sees.
type Wallet struct {
	Balance  int64
	RefillIn time.Duration // 0: a refill can be collected
	InPlay   *InPlay       // nil when not seated at a wallet table
}

// InPlay is the wallet table where the account sits. Stack is the last one
// saved: between hands, or at the start of the running hand.
type InPlay struct {
	Code  string
	Name  string
	Stack int64
}

// Entry is one line of the statement.
type Entry struct {
	Seq          int64
	Kind         Kind
	Amount       int64
	BalanceAfter int64
	TableName    string // "" when it is not about a table
	ResultCode   string // of the tournament, when the account played it
	CreatedAt    time.Time
}

// Service reads wallets and gives refills.
type Service struct {
	pool *pgxpool.Pool
	q    *db.Queries
	cfg  Config
	now  func() time.Time
}

// NewService returns a Service; now is the clock of refills (time.Now in main).
func NewService(pool *pgxpool.Pool, cfg Config, now func() time.Time) *Service {
	return &Service{pool: pool, q: db.New(pool), cfg: cfg, now: now}
}

// Config returns the amounts in use.
func (s *Service) Config() Config { return s.cfg }

// Get returns the wallet of an account.
func (s *Service) Get(ctx context.Context, id AccountID) (Wallet, error) {
	// One snapshot: a stack never shows both in the balance and in play.
	var w Wallet
	err := pgx.BeginTxFunc(ctx, s.pool, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly}, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		last, err := lastEntry(ctx, q, id)
		if err != nil {
			return err
		}
		w.Balance = last.BalanceAfter
		if w.RefillIn, _, err = s.refillIn(ctx, q, id); err != nil {
			return err
		}
		seat, err := q.GetAccountSeat(ctx, pgtype.Int8{Int64: int64(id), Valid: true})
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("account seat: %w", err)
		}
		w.InPlay = &InPlay{Code: seat.Code, Name: seat.Name, Stack: seat.Stack}
		return nil
	})
	return w, err
}

// refillIn is the wait for the next refill, counted from the grant with seq.
func (s *Service) refillIn(ctx context.Context, q *db.Queries, id AccountID) (wait time.Duration, seq int64, err error) {
	last, err := q.LastGrant(ctx, int64(id))
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, 0, ErrAccountGone
	}
	if err != nil {
		return 0, 0, fmt.Errorf("last grant: %w", err)
	}
	return max(0, last.CreatedAt.Time.Add(s.cfg.RefillInterval).Sub(s.now())), last.Seq, nil
}

// CollectRefill adds the refill, or returns ErrRefillNotReady. The lock makes
// a second request at the same time see the first one's entry.
func (s *Service) CollectRefill(ctx context.Context, id AccountID) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		if _, err := Lock(ctx, q, id); err != nil {
			return err
		}
		wait, seq, err := s.refillIn(ctx, q, id)
		if err != nil {
			return err
		}
		if wait > 0 {
			return ErrRefillNotReady
		}
		return Post(ctx, q, []Posting{{
			Account: id, Kind: Refill, Amount: s.cfg.Refill, Key: fmt.Sprintf("refill:%d:%d", id, seq), At: s.now(),
		}})
	})
}

// Entries returns up to n entries older than before (0: from the newest),
// newest first, and whether there are more.
func (s *Service) Entries(ctx context.Context, id AccountID, before int64, n int) (entries []Entry, more bool, err error) {
	if before <= 0 {
		before = math.MaxInt64
	}
	rows, err := s.q.ListWalletEntries(ctx, db.ListWalletEntriesParams{
		AccountID: int64(id), Before: before, PageSize: int32(n + 1),
	})
	if err != nil {
		return nil, false, fmt.Errorf("list wallet entries: %w", err)
	}
	if len(rows) > n {
		rows, more = rows[:n], true
	}
	for _, r := range rows {
		entries = append(entries, Entry{
			Seq: r.Seq, Kind: Kind(r.Kind), Amount: r.Amount, BalanceAfter: r.BalanceAfter,
			TableName: r.TableName.String, ResultCode: r.ResultCode.String, CreatedAt: r.CreatedAt.Time.UTC(),
		})
	}
	return entries, more, nil
}
