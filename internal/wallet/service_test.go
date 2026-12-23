package wallet

import (
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/mathsant/pokerbagres-web/internal/db"
	"github.com/mathsant/pokerbagres-web/internal/dbtest"
)

func TestRefill(t *testing.T) {
	pool := dbtest.Schema(t, true)
	ctx := t.Context()
	now := t0
	s := NewService(pool, DefaultConfig(), func() time.Time { return now })
	id := newAccount(t, pool, 1)
	if err := PostWelcome(ctx, db.New(pool), id, 15000, t0); err != nil {
		t.Fatal(err)
	}
	expect := func(balance int64, wait time.Duration) {
		t.Helper()
		w, err := s.Get(ctx, id)
		if err != nil || w.Balance != balance || w.RefillIn != wait || w.InPlay != nil {
			t.Fatalf("wallet = %+v, %v; want %d and %s", w, err, balance, wait)
		}
	}
	expect(15000, 4*time.Hour)
	now = t0.Add(4*time.Hour - time.Second)
	if err := s.CollectRefill(ctx, id); !errors.Is(err, ErrRefillNotReady) {
		t.Fatalf("one second early: %v", err)
	}
	expect(15000, time.Second)

	// Many clicks at once: one entry.
	now = t0.Add(4 * time.Hour)
	expect(15000, 0)
	var ok atomic.Int64
	var wg sync.WaitGroup
	for range 10 {
		wg.Go(func() {
			err := s.CollectRefill(ctx, id)
			if err == nil {
				ok.Add(1)
			} else if !errors.Is(err, ErrRefillNotReady) {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	if ok.Load() != 1 {
		t.Fatalf("%d refills collected", ok.Load())
	}
	expect(30000, 4*time.Hour)

	// Three days away: one refill, not eighteen.
	now = now.Add(72 * time.Hour)
	if err := s.CollectRefill(ctx, id); err != nil {
		t.Fatal(err)
	}
	if err := s.CollectRefill(ctx, id); !errors.Is(err, ErrRefillNotReady) {
		t.Fatalf("second refill: %v", err)
	}
	expect(45000, 4*time.Hour)
}

func TestEntriesAndInPlay(t *testing.T) {
	pool := dbtest.Schema(t, true)
	ctx := t.Context()
	s := NewService(pool, DefaultConfig(), func() time.Time { return t0 })
	id, table := newAccount(t, pool, 1), newTableID(t, pool)
	err := inTx(
		ctx, pool,
		Posting{Account: id, Kind: Welcome, Amount: 15000, Key: "1", At: t0},
		Posting{Account: id, Kind: TableBuyIn, Amount: -5000, TableID: table, Key: "2", At: t0},
		Posting{Account: id, Kind: TableCashOut, Amount: 8200, TableID: table, Key: "3", At: t0},
	)
	if err != nil {
		t.Fatal(err)
	}
	page, more, err := s.Entries(ctx, id, 0, 2)
	if err != nil || !more || len(page) != 2 {
		t.Fatalf("first page = %+v, %v, %v", page, more, err)
	}
	if e := page[0]; e.Seq != 3 || e.Kind != TableCashOut || e.Amount != 8200 || e.BalanceAfter != 18200 || e.TableName != "Mesa" || !e.CreatedAt.Equal(t0) {
		t.Fatalf("newest = %+v", e)
	}
	page, more, err = s.Entries(ctx, id, page[1].Seq, 2)
	if err != nil || more || len(page) != 1 || page[0].Kind != Welcome || page[0].TableName != "" {
		t.Fatalf("last page = %+v, %v, %v", page, more, err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO table_players (table_id, guest_id, account_id, nickname, nickname_key, seat, stack, status)
		VALUES ($1, 'acct:1', $2, 'Ana', 'ana', 0, 4000, 'active')`, table, int64(id)); err != nil {
		t.Fatal(err)
	}
	w, err := s.Get(ctx, id)
	if err != nil || w.InPlay == nil || *w.InPlay != (InPlay{Code: "ABCDEFGH", Name: "Mesa", Stack: 4000}) {
		t.Fatalf("in play = %+v, %v", w, err)
	}
}
