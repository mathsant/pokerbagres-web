package table

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mathsant/pokerbagres-web/internal/account"
	"github.com/mathsant/pokerbagres-web/internal/dbtest"
	"github.com/mathsant/pokerbagres-web/internal/poker/card"
	"github.com/mathsant/pokerbagres-web/internal/wallet"
)

// flakyStore fails some saves, before or after they are written.
type flakyStore struct {
	Store
	rng          *rand.Rand
	before, lost int
}

func (f *flakyStore) SaveBetweenHands(ctx context.Context, s Snapshot) error {
	n := f.rng.IntN(12)
	if n == 0 {
		f.before++
		return errStoreDown
	}
	err := f.Store.SaveBetweenHands(ctx, s)
	if n == 1 && err == nil {
		f.lost++
		return errStoreDown
	}
	return err
}

// walletWorld is a few wallet tables and accounts over one Postgres. The test
// drives the tables directly, with no goroutine.
type walletWorld struct {
	t        *testing.T
	pool     *pgxpool.Pool
	rng      *rand.Rand
	store    *flakyStore
	index    *publicIndex
	tables   []*Table
	accounts []account.Account
	service  *account.Service
	wallets  *wallet.Service
	now      time.Time
	names    int
	hands    int64
	seen     map[string]int
	noRebuy  bool // every table is one without rebuy (spec 017)
}

func (w *walletWorld) newAccount() {
	w.names++
	nick := fmt.Sprintf("N%d", w.names)
	who := account.Identity{Subject: nick, Email: nick + "@example.com", Verified: true}
	if _, _, err := w.service.Create(w.t.Context(), who, nick); err != nil {
		w.t.Fatal(err)
	}
	var id int64
	if err := w.pool.QueryRow(w.t.Context(), "SELECT id FROM accounts WHERE nickname = $1", nick).Scan(&id); err != nil {
		w.t.Fatal(err)
	}
	w.accounts = append(w.accounts, account.Account{ID: wallet.AccountID(id), Nickname: nick})
}

func (w *walletWorld) wake(s Snapshot) *Table {
	rules := walletRules()
	rules.WalletReturnWindow = time.Nanosecond // tested elsewhere
	tbl := newTable(s, rules, func() card.Deck { return shuffleWith(w.rng) }, w.store, discardLog)
	tbl.index = w.index
	close(tbl.done)
	return tbl
}

func (w *walletWorld) newTable() *Table {
	w.names++
	code := NewCode()
	host := AccountPlayer(w.accounts[w.rng.IntN(len(w.accounts))].ID)
	if _, err := w.store.CreateTable(w.t.Context(), NewTable{
		Code: code, Name: "Mesa", SmallBlind: 25, BigBlind: 50, SeatCount: 4, Host: host, Creator: host, Wallet: true, NoRebuy: w.noRebuy,
	}); err != nil {
		w.t.Fatal(err)
	}
	s, err := w.store.LoadTable(w.t.Context(), code)
	if err != nil {
		w.t.Fatal(err)
	}
	return w.wake(s)
}

// crash forgets everything in memory and starts from the database.
func (w *walletWorld) crash() {
	out := map[string][]MatchEntry{}
	for _, tbl := range w.tables {
		w.hands += tbl.handSeq
		tbl.stopTimers()
		if tbl.match != nil && !tbl.unsaved {
			out[tbl.code] = tbl.match.record().Players
		}
	}
	w.index, w.tables = newPublicIndex(), nil
	snaps, err := w.store.LoadOpenTables(w.t.Context())
	if err != nil {
		w.t.Fatal(err)
	}
	for _, s := range snaps {
		tbl := w.wake(s)
		w.hands -= tbl.handSeq
		for _, p := range s.Players {
			if p.Seat >= 0 {
				if err := w.index.claimSeat(p.Guest, s.Table.Code, s.Table.Name, false); err != nil {
					w.t.Fatalf("account at two tables after a crash: %v", err)
				}
			}
		}
		if s.Table.Closing {
			w.seen["closing survived"]++
			tbl.closeTable()
		}
		for _, e := range out[tbl.code] {
			if tbl.match.position(e.Player) != e.Position {
				w.t.Fatalf("position lost in the crash: %+v", e)
			}
			w.seen["match survived"]++
		}
		if w.noRebuy && tbl.status == TableOpen {
			tbl.finishLoad()
			tbl.maybeStartHand()
		}
		w.tables = append(w.tables, tbl)
	}
	for w.noRebuy && len(w.tables) < 3 { // matches close often
		w.tables = append(w.tables, w.newTable())
	}
}

func (w *walletWorld) step() {
	i := w.rng.IntN(len(w.tables))
	tbl := w.tables[i]
	a := &w.accounts[w.rng.IntN(len(w.accounts))]
	if tbl.unsaved && w.rng.IntN(2) == 0 {
		_ = tbl.retrySave()
	}
	switch {
	case tbl.status == TableClosed:
		if !tbl.unsaved {
			w.hands += tbl.handSeq
			if tbl.match != nil && tbl.match.finished {
				w.seen["match finished"]++
			}
			w.tables[i] = w.newTable()
		}
		return
	case tbl.phase == PhasePlaying:
		playStep(w.t, tbl, w.rng)
	case tbl.phase == PhaseShowdownPause:
		tbl.endPause(tbl.handSeq)
	case w.noRebuy && w.rng.IntN(5) == 0:
		_ = tbl.doStartMatch()
	}
	do := func(g account.GuestID, c Command) { _ = tbl.do(g, withSeq(c, tbl.stateSeq)) }
	switch n := w.rng.IntN(100); {
	case n < 20:
		nick := a.Nickname
		if w.rng.IntN(10) == 0 {
			nick = "velho" // renamed in another tab
		}
		amount := 2000 + w.rng.Int64N(3001)
		if w.noRebuy {
			amount = 5000
		}
		_, err := tbl.sitWithWallet(a.ID, nick, amount)
		w.seen[fmt.Sprintf("sit: %T %v", err, errors.Is(err, wallet.ErrInsufficientFunds))]++
	case n < 25:
		do(AccountPlayer(a.ID), Leave{})
	case n < 40:
		for _, p := range tbl.seats {
			if p != nil && p.Status != StatusActive {
				_ = tbl.do(p.Guest, Rebuy{ActionSeq: tbl.stateSeq, Amount: 5000})
				do(p.Guest, SitBack{})
			}
		}
	case n < 43:
		do(tbl.host, RemovePlayer{Seat: w.rng.IntN(4)})
	case n < 44:
		do(tbl.host, CloseTable{})
	case n < 46:
		w.crash()
	case n < 50:
		w.now = w.now.Add(time.Duration(w.rng.IntN(4)) * time.Hour)
		if err := w.wallets.CollectRefill(w.t.Context(), a.ID); err == nil {
			w.seen["refill"]++
		} else if !errors.Is(err, wallet.ErrRefillNotReady) {
			w.t.Fatal(err)
		}
	case n < 52:
		_, err := w.service.Delete(w.t.Context(), a.ID)
		var seated account.SeatedError
		if errors.As(err, &seated) {
			return
		}
		if err != nil {
			w.t.Fatal(err)
		}
		w.seen["deleted"]++
		id := a.ID
		w.accounts = slices.DeleteFunc(w.accounts, func(x account.Account) bool { return x.ID == id })
		w.newAccount()
	}
}

// check verifies the five invariants of data-model.md on what is stored.
func (w *walletWorld) check(step int) {
	w.t.Helper()
	const sql = `
WITH last AS (SELECT DISTINCT ON (account_id) account_id, balance_after FROM wallet_entries ORDER BY account_id, seq DESC),
     sums AS (SELECT account_id, sum(amount) AS total, min(balance_after) AS low FROM wallet_entries GROUP BY account_id),
     chips AS (SELECT p.stack FROM table_players p JOIN tables t ON t.id = p.table_id WHERE p.seat IS NOT NULL AND t.chip_kind = 'wallet')
SELECT
  (SELECT count(*) FROM last JOIN sums USING (account_id) WHERE balance_after <> total OR low < 0),
  (SELECT coalesce(sum(balance_after), 0) FROM last) + (SELECT coalesce(sum(stack), 0) FROM chips)
    - (SELECT sum(amount) FROM wallet_entries WHERE table_id IS NULL),
  (SELECT count(*) FROM wallet_entries e JOIN tables t ON t.id = e.table_id WHERE t.chip_kind = 'table'),
  (SELECT count(*) FROM table_ledger_entries l FULL JOIN (SELECT * FROM wallet_entries WHERE table_id IS NOT NULL) e
     ON e.idempotency_key = 'table:' || l.table_id || ':' || l.seq
     WHERE coalesce(l.amount, 1) <> 0
       AND (l.seq IS NULL OR e.seq IS NULL OR e.amount <> CASE l.kind WHEN 'buy_in' THEN -l.amount ELSE l.amount END)),
  (SELECT count(*) FROM accounts a WHERE deleted_at IS NOT NULL AND (
     EXISTS (SELECT 1 FROM table_players p WHERE p.account_id = a.id AND (p.seat IS NOT NULL OR p.nickname <> '-'))
     OR EXISTS (SELECT 1 FROM sessions s WHERE s.account_id = a.id)
     OR (SELECT balance_after FROM last WHERE account_id = a.id) <> 0))`
	var bad [5]int64
	if err := w.pool.QueryRow(w.t.Context(), sql).Scan(&bad[0], &bad[1], &bad[2], &bad[3], &bad[4]); err != nil {
		w.t.Fatal(err)
	}
	if bad != [5]int64{} {
		w.t.Fatalf("step %d: invariants broken: %v", step, bad)
	}
	for _, tbl := range w.tables {
		checkChips(w.t, tbl)
	}
}

// TestWalletConservation: chips are never created nor lost, whatever happens:
// hands, buy-ins, refills, removals, closings, deleted accounts, failed saves,
// lost answers and crashes (spec 006).
func TestWalletConservation(t *testing.T) {
	seen := playWallets(t, false)
	if !testing.Short() && (seen["deleted"] == 0 || seen["refill"] == 0) {
		t.Fatal("the test did not reach every case")
	}
}

// The same at tables without rebuy: whoever wins, leaves or is removed takes
// the stack back to the wallet once (spec 017, RF-023).
func TestWalletConservationNoRebuy(t *testing.T) {
	seen := playWallets(t, true)
	if !testing.Short() && (seen["match finished"] == 0 || seen["match survived"] == 0) {
		t.Fatal("the test did not reach every case")
	}
}

func playWallets(t *testing.T, noRebuy bool) map[string]int {
	t.Helper()
	steps := 4000
	if testing.Short() {
		steps = 400
	}
	pool := dbtest.Schema(t, true)
	rng := rand.New(rand.NewPCG(1, 42))
	w := &walletWorld{
		t: t, pool: pool, rng: rng, store: &flakyStore{Store: NewPgStore(pool), rng: rng}, index: newPublicIndex(),
		now: time.Date(2026, 12, 23, 0, 0, 0, 0, time.UTC), seen: map[string]int{}, noRebuy: noRebuy,
	}
	now := func() time.Time { return w.now }
	w.service = account.NewService(pool, account.NewSessions(pool, time.Hour, now),
		func(s string) (string, string, error) { return s, strings.ToLower(s), nil }, 15000, now)
	w.wallets = wallet.NewService(pool, wallet.DefaultConfig(), now)
	for range 8 {
		w.newAccount()
	}
	for range 3 {
		w.tables = append(w.tables, w.newTable())
	}
	for i := range steps {
		w.step()
		w.check(i)
	}
	for _, tbl := range w.tables {
		w.hands += tbl.handSeq
		tbl.stopTimers()
	}
	t.Logf("%d hands, %d saves failed, %d answers lost, %v", w.hands, w.store.before, w.store.lost, w.seen)
	if !testing.Short() && (w.hands < 50 || w.store.lost == 0) {
		t.Fatal("the test did not reach every case")
	}
	return w.seen
}
