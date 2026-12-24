// Package wallet keeps the chips of accounts: an immutable ledger and the
// free refill. These chips last, and never mix with those of ordinary tables.
package wallet

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/mathsant/pokerbagres-web/internal/db"
)

// AccountID identifies an account; 0 is no account.
type AccountID int64

// Kind says why the balance changed.
type Kind string

const (
	Welcome       Kind = "welcome"
	Refill        Kind = "refill"
	TableBuyIn    Kind = "table_buy_in"
	TableCashOut  Kind = "table_cash_out"
	AccountClosed Kind = "account_closed"

	TournamentBuyIn  Kind = "tournament_buy_in"
	TournamentRefund Kind = "tournament_refund"
	TournamentPrize  Kind = "tournament_prize"
)

var (
	ErrInsufficientFunds = errors.New("wallet: insufficient funds")
	ErrRefillNotReady    = errors.New("wallet: refill not ready")
	// ErrAccountGone: the account does not exist or was deleted.
	ErrAccountGone = errors.New("wallet: account gone")
)

// Posting is one change to write. Key makes it happen at most once.
type Posting struct {
	Account AccountID
	Kind    Kind
	Amount  int64 // negative takes chips from the wallet
	TableID int64 // only for the two table kinds
	// TournamentID is only for the three tournament kinds.
	TournamentID int64
	Key          string
	At           time.Time
}

// Post writes the postings within the caller's transaction, which q must be
// bound to. A key already written is skipped: repeating a transaction whose
// answer was lost is harmless. On error the caller must roll back.
//
// This is the only code that writes wallet_entries. It locks the accounts in
// ascending order, so two tables paying the same people never deadlock.
func Post(ctx context.Context, q *db.Queries, postings []Posting) error {
	postings = slices.Clone(postings)
	slices.SortStableFunc(postings, func(a, b Posting) int { return cmp.Compare(a.Account, b.Account) })
	var locked error
	for i, p := range postings {
		if i == 0 || p.Account != postings[i-1].Account {
			_, locked = Lock(ctx, q, p.Account)
			if locked != nil && !errors.Is(locked, ErrAccountGone) {
				return locked
			}
		}
		// The key comes first: a cash-out whose answer was lost may be repeated
		// after the account was deleted.
		done, err := q.HasWalletEntry(ctx, p.Key)
		if err != nil {
			return fmt.Errorf("find wallet entry: %w", err)
		}
		if done {
			continue
		}
		if locked != nil {
			return locked
		}
		if err := post(ctx, q, p); err != nil {
			return err
		}
	}
	return nil
}

// Lock holds the account until the end of the transaction.
func Lock(ctx context.Context, q *db.Queries, id AccountID) (db.Account, error) {
	a, err := q.LockAccount(ctx, int64(id))
	if errors.Is(err, pgx.ErrNoRows) || err == nil && a.DeletedAt.Valid {
		return db.Account{}, ErrAccountGone
	}
	if err != nil {
		return db.Account{}, fmt.Errorf("lock account: %w", err)
	}
	return a, nil
}

func post(ctx context.Context, q *db.Queries, p Posting) error {
	last, err := lastEntry(ctx, q, p.Account)
	if err != nil {
		return err
	}
	balance := last.BalanceAfter + p.Amount
	if balance < 0 {
		return ErrInsufficientFunds
	}
	err = q.InsertWalletEntry(ctx, db.InsertWalletEntryParams{
		AccountID: int64(p.Account), Seq: last.Seq + 1, Kind: string(p.Kind), Amount: p.Amount,
		BalanceAfter: balance, TableID: pgtype.Int8{Int64: p.TableID, Valid: p.TableID != 0},
		TournamentID:   pgtype.Int8{Int64: p.TournamentID, Valid: p.TournamentID != 0},
		IdempotencyKey: p.Key, CreatedAt: pgtype.Timestamptz{Time: p.At, Valid: true},
	})
	if err != nil {
		return fmt.Errorf("insert wallet entry: %w", err)
	}
	return nil
}

// lastEntry holds the balance; it is zero for an account with no entries.
func lastEntry(ctx context.Context, q *db.Queries, id AccountID) (db.WalletEntry, error) {
	e, err := q.LastWalletEntry(ctx, int64(id))
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return db.WalletEntry{}, fmt.Errorf("last wallet entry: %w", err)
	}
	return e, nil
}

// PostWelcome gives a new account its first chips.
func PostWelcome(ctx context.Context, q *db.Queries, id AccountID, amount int64, at time.Time) error {
	return Post(ctx, q, []Posting{{Account: id, Kind: Welcome, Amount: amount, Key: fmt.Sprintf("welcome:%d", id), At: at}})
}

// PostClosing takes the balance to zero before the account is erased. The
// caller must already hold the lock of the account.
func PostClosing(ctx context.Context, q *db.Queries, id AccountID, at time.Time) error {
	last, err := lastEntry(ctx, q, id)
	if err != nil {
		return err
	}
	return Post(ctx, q, []Posting{{Account: id, Kind: AccountClosed, Amount: -last.BalanceAfter, Key: fmt.Sprintf("close:%d", id), At: at}})
}
