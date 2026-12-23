package wallet

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mathsant/pokerbagres-web/internal/db"
	"github.com/mathsant/pokerbagres-web/internal/dbtest"
)

var t0 = time.Date(2026, 12, 23, 12, 0, 0, 0, time.UTC)

func newAccount(t *testing.T, pool *pgxpool.Pool, n int) AccountID {
	t.Helper()
	var id int64
	err := pool.QueryRow(t.Context(), `INSERT INTO accounts (google_subject, email, email_key, nickname, nickname_key)
		VALUES ($1, $1 || '@example.com', $1 || '@example.com', $1, $1) RETURNING id`, fmt.Sprintf("p%d", n)).Scan(&id)
	if err != nil {
		t.Fatal(err)
	}
	return AccountID(id)
}

func newTableID(t *testing.T, pool *pgxpool.Pool) int64 {
	t.Helper()
	var id int64
	err := pool.QueryRow(t.Context(), `INSERT INTO tables (code, name, small_blind, big_blind, seat_count, host_guest_id, status, chip_kind)
		VALUES ('ABCDEFGH', 'Mesa', 50, 100, 6, 'g', 'open', 'wallet') RETURNING id`).Scan(&id)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func inTx(ctx context.Context, pool *pgxpool.Pool, ps ...Posting) error {
	return pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error { return Post(ctx, db.New(tx), ps) })
}

// balance checks that the last balance is the sum of the entries.
func balance(t *testing.T, pool *pgxpool.Pool, id AccountID) int64 {
	t.Helper()
	var sum, last int64
	err := pool.QueryRow(t.Context(), `SELECT coalesce(sum(amount), 0),
		coalesce((SELECT balance_after FROM wallet_entries WHERE account_id = $1 ORDER BY seq DESC LIMIT 1), 0)
		FROM wallet_entries WHERE account_id = $1`, int64(id)).Scan(&sum, &last)
	if err != nil {
		t.Fatal(err)
	}
	if sum != last {
		t.Fatalf("account %d: sum %d, last balance %d", id, sum, last)
	}
	return last
}

func TestPost(t *testing.T) {
	pool := dbtest.Schema(t, true)
	ctx := t.Context()
	id, table := newAccount(t, pool, 1), newTableID(t, pool)
	welcome := Posting{Account: id, Kind: Welcome, Amount: 1000, Key: "w", At: t0}
	buyIn := Posting{Account: id, Kind: TableBuyIn, Amount: -800, TableID: table, Key: "b", At: t0}
	for range 2 { // the second time nothing is written, not even checked for funds
		if err := inTx(ctx, pool, welcome, buyIn); err != nil {
			t.Fatal(err)
		}
		if got := balance(t, pool, id); got != 200 {
			t.Fatalf("balance %d, want 200", got)
		}
	}
	// Without funds nothing of the batch stays.
	err := inTx(
		ctx, pool,
		Posting{Account: id, Kind: Refill, Amount: 100, Key: "r", At: t0},
		Posting{Account: id, Kind: TableBuyIn, Amount: -301, TableID: table, Key: "b2", At: t0},
	)
	if !errors.Is(err, ErrInsufficientFunds) || balance(t, pool, id) != 200 {
		t.Fatalf("over the balance: %v, balance %d", err, balance(t, pool, id))
	}
	if err := inTx(ctx, pool, Posting{Account: 999, Kind: Welcome, Amount: 1, Key: "x", At: t0}); !errors.Is(err, ErrAccountGone) {
		t.Fatalf("unknown account: %v", err)
	}
	if _, err := pool.Exec(ctx, `UPDATE accounts SET deleted_at = now(), google_subject = NULL, email = NULL, email_key = NULL, nickname = NULL, nickname_key = NULL`); err != nil {
		t.Fatal(err)
	}
	if err := inTx(ctx, pool, Posting{Account: id, Kind: Refill, Amount: 1, Key: "y", At: t0}); !errors.Is(err, ErrAccountGone) {
		t.Fatalf("deleted account: %v", err)
	}
	if err := inTx(ctx, pool, buyIn); err != nil {
		t.Fatalf("repeat after the account was deleted: %v", err)
	}
}

func TestPostConcurrent(t *testing.T) {
	pool := dbtest.Schema(t, true)
	a, b, table := newAccount(t, pool, 1), newAccount(t, pool, 2), newTableID(t, pool)
	for _, id := range []AccountID{a, b} {
		if err := inTx(t.Context(), pool, Posting{Account: id, Kind: Welcome, Amount: 1000, Key: fmt.Sprint("w", id), At: t0}); err != nil {
			t.Fatal(err)
		}
	}
	// 50 debits of 100 for each account, in opposite orders: 10 fit.
	var ok atomic.Int64
	var wg sync.WaitGroup
	for i := range 50 {
		wg.Go(func() {
			x, y := a, b
			if i%2 == 1 {
				x, y = b, a
			}
			err := inTx(
				t.Context(), pool,
				Posting{Account: x, Kind: TableBuyIn, Amount: -100, TableID: table, Key: fmt.Sprintf("%d:%d", i, x), At: t0},
				Posting{Account: y, Kind: TableBuyIn, Amount: -100, TableID: table, Key: fmt.Sprintf("%d:%d", i, y), At: t0},
			)
			switch {
			case err == nil:
				ok.Add(1)
			case !errors.Is(err, ErrInsufficientFunds):
				t.Error(err)
			}
		})
	}
	wg.Wait()
	if ok.Load() != 10 || balance(t, pool, a) != 0 || balance(t, pool, b) != 0 {
		t.Fatalf("%d debits passed, balances %d and %d", ok.Load(), balance(t, pool, a), balance(t, pool, b))
	}
}
