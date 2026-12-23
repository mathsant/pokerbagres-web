package table

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/mathsant/pokerbagres-web/internal/account"
	"github.com/mathsant/pokerbagres-web/internal/bot"
	"github.com/mathsant/pokerbagres-web/internal/poker"
	"github.com/mathsant/pokerbagres-web/internal/wallet"
)

func acct(i int) account.GuestID { return AccountPlayer(wallet.AccountID(i)) }

func walletRules() Rules {
	r := publicRules()
	r.Accounts = true
	return r
}

// syncWalletTable is syncTable for a private wallet table with blinds 25/50,
// hosted by account 1; accounts 1..n sit with 5000 each.
func syncWalletTable(t *testing.T, seatCount, n int) (*Table, *memStore) {
	t.Helper()
	tbl, store := syncTable(t, seatCount)
	tbl.idSecret = "secret"
	tbl.wallet, tbl.host, tbl.creator, tbl.rules = true, acct(1), acct(1), walletRules()
	store.tables[tbl.code].Table.Wallet = true
	for i := 1; i <= n; i++ {
		buyInto(t, tbl, i, 5000)
	}
	return tbl, store
}

func buyInto(t *testing.T, tbl *Table, i int, amount int64) *Player {
	t.Helper()
	if _, err := tbl.sitWithWallet(wallet.AccountID(i), fmt.Sprintf("C%d", i), amount); err != nil {
		t.Fatalf("account %d sits with %d: %v", i, amount, err)
	}
	return tbl.player(acct(i))
}

func trySit(tbl *Table, i int, amount int64) error {
	_, err := tbl.sitWithWallet(wallet.AccountID(i), fmt.Sprintf("C%d", i), amount)
	return err
}

func want(t *testing.T, what string, got, wanted error) {
	t.Helper()
	if !errors.Is(got, wanted) {
		t.Fatalf("%s: err = %v, want %v", what, got, wanted)
	}
}

// playOut calls down the running hand; the table is left in the pause.
func playOut(t *testing.T, tbl *Table) {
	t.Helper()
	for tbl.phase == PhasePlaying {
		l, _ := tbl.hand.Legal()
		act(t, tbl, callDown(0, l))
	}
}

func TestWalletSit(t *testing.T) {
	tbl, _ := syncWalletTable(t, 3, 0)
	for _, amount := range []int64{-1, 0, 1999, 5001} {
		want(t, fmt.Sprint(amount), trySit(tbl, 1, amount), ErrInvalidBuyIn)
	}
	if len(tbl.players) != 0 || len(tbl.ledger) != 0 {
		t.Fatal("a refused buy-in left something")
	}
	if p := buyInto(t, tbl, 1, 2000); p.Stack != 2000 || p.Nickname != "C1" || !tbl.buildView(acct(1)).You.IsHost {
		t.Fatalf("player = %+v", p)
	}
	// Another device: the same seat, no new charge.
	if p := buyInto(t, tbl, 1, 5000); p.Stack != 2000 || len(tbl.ledger) != 1 {
		t.Fatalf("seated twice: %+v", p)
	}
	_, err := tbl.sit(guest(1), "Convidado")
	want(t, "guest", err, ErrAccountRequired)
	for _, c := range []Command{AddBot{Seat: 1, Level: bot.Easy}, RemoveBot{}, SetBotLevel{}, KeepBot{}} {
		want(t, fmt.Sprintf("%T", c), tbl.do(acct(1), withSeq(c, tbl.stateSeq)), ErrBotsNotAllowed)
	}
	buyInto(t, tbl, 2, 5000)
	buyInto(t, tbl, 3, 5000)
	want(t, "full", trySit(tbl, 4, 5000), ErrTableFull)

	// The host removes someone between hands: they cannot come back.
	playOut(t, tbl)
	if err := tbl.do(acct(1), RemovePlayer{ActionSeq: tbl.stateSeq, Seat: 2}); err != nil {
		t.Fatal(err)
	}
	want(t, "removed", trySit(tbl, 3, 5000), ErrRemoved)

	ordinary, _ := syncTable(t, 3)
	want(t, "wallet chips at an ordinary table", trySit(ordinary, 1, 5000), ErrNotAllowedNow)
}

func TestWalletRebuy(t *testing.T) {
	tbl, store := syncWalletTable(t, 3, 1)
	p := tbl.player(acct(1))
	rebuy := func(amount int64) error {
		return tbl.do(acct(1), Rebuy{ActionSeq: tbl.stateSeq, Amount: amount})
	}
	want(t, "with chips", rebuy(5000), ErrNotAllowedNow)
	p.Stack, p.Status = 0, StatusBusted
	want(t, "below the minimum", rebuy(1999), ErrInvalidBuyIn)
	store.set(func(m *memStore) { m.refuse = wallet.ErrInsufficientFunds })
	want(t, "no funds", rebuy(5000), wallet.ErrInsufficientFunds)
	if p.Status != StatusBusted || p.Stack != 0 || len(tbl.ledger) != 1 || len(tbl.pending) != 0 || tbl.unsaved {
		t.Fatalf("after a refusal: %+v", p)
	}
	store.set(func(m *memStore) { m.refuse = nil })
	if err := rebuy(3000); err != nil || p.Stack != 3000 || p.Status != StatusActive {
		t.Fatalf("rebuy: %v, %+v", err, p)
	}
}

func TestWalletRefusedSitLeavesNothing(t *testing.T) {
	for _, tt := range []struct{ from, to error }{
		{wallet.ErrInsufficientFunds, wallet.ErrInsufficientFunds},
		{wallet.ErrAccountGone, ErrAccountRequired},
		{errAccountChanged, ErrAccountRequired},
		{errAccountSeated, ErrNotAllowedNow},
	} {
		tbl, store := syncWalletTable(t, 3, 1)
		store.set(func(m *memStore) { m.refuse = fmt.Errorf("wrapped: %w", tt.from) })
		want(t, "sit", trySit(tbl, 2, 5000), tt.to)
		if len(tbl.players) != 1 || tbl.seats[1] != nil || len(tbl.ledger) != 1 || len(tbl.pending) != 0 ||
			tbl.unsaved || len(tbl.index.seatOf) != 1 {
			t.Fatalf("%v left something: %d players", tt.from, len(tbl.players))
		}
	}
}

// The store stops answering. In one case the save did not happen, in the other
// it did and nobody knows (research W4).
func TestWalletStoreDown(t *testing.T) {
	for name, down := range map[string]func(*memStore, bool){
		"not saved":   func(m *memStore, on bool) { m.fail = on },
		"answer lost": func(m *memStore, on bool) { m.lost = on },
	} {
		t.Run(name, func(t *testing.T) {
			tbl, store := syncWalletTable(t, 4, 1)
			store.set(func(m *memStore) { down(m, true) })
			want(t, "sit", trySit(tbl, 2, 5000), ErrTryAgain)
			p := tbl.player(acct(2))
			if p == nil || p.Seat != 1 || !p.unconfirmed || tbl.phase != PhaseWaiting {
				t.Fatalf("unconfirmed player = %+v, phase %s", p, tbl.phase)
			}
			if !tbl.buildView(acct(1)).Table.Saving {
				t.Fatal("the table does not say it is saving")
			}
			want(t, "repeat", trySit(tbl, 2, 5000), ErrTryAgain)
			want(t, "another", trySit(tbl, 3, 5000), ErrTryAgain)
			want(t, "leave", tbl.do(acct(2), Leave{ActionSeq: tbl.stateSeq}), ErrTryAgain)
			want(t, "remove", tbl.do(acct(1), RemovePlayer{ActionSeq: tbl.stateSeq, Seat: 1}), ErrTryAgain)
			if tbl.phase != PhaseWaiting || len(tbl.ledger) != 2 {
				t.Fatalf("phase %s, %d entries", tbl.phase, len(tbl.ledger))
			}
			store.set(func(m *memStore) { down(m, false) })
			if err := trySit(tbl, 2, 5000); err != nil { // the client repeats
				t.Fatal(err)
			}
			if p.unconfirmed || tbl.unsaved || tbl.phase != PhasePlaying {
				t.Fatalf("after the store is back: %+v, phase %s", p, tbl.phase)
			}
			if n := len(store.tables[tbl.code].Ledger); n != 2 {
				t.Fatalf("%d entries stored, want 2", n)
			}
		})
	}
}

// The answer, when it comes, is a refusal: the buy-in is undone and the rest saved.
func TestWalletRefusedLater(t *testing.T) {
	tbl, store := syncWalletTable(t, 4, 1)
	store.setFail(true)
	want(t, "sit", trySit(tbl, 2, 5000), ErrTryAgain)
	if err := tbl.do(acct(1), Leave{ActionSeq: tbl.stateSeq}); err != nil { // 1 may leave meanwhile
		t.Fatal(err)
	}
	if len(tbl.index.seatOf) != 2 {
		t.Fatal("the seat was given back before the chips")
	}
	store.set(func(m *memStore) { m.fail, m.refuse = false, wallet.ErrInsufficientFunds })
	want(t, "repeat", trySit(tbl, 2, 5000), wallet.ErrInsufficientFunds)
	if tbl.unsaved || tbl.player(acct(2)) != nil || len(tbl.index.seatOf) != 0 {
		t.Fatalf("after the refusal: unsaved %v, claims %v", tbl.unsaved, tbl.index.seatOf)
	}
	if l := store.tables[tbl.code].Ledger; len(l) != 2 || l[1].Kind != CashOut || l[1].Amount != 5000 {
		t.Fatalf("stored = %+v", l)
	}
}

// No hand starts over a result that is not saved, and the table comes back by
// itself.
func TestWalletRetriesByItself(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		tbl, store := liveWalletTable(t, false)
		for i := 1; i <= 2; i++ {
			sitLive(t, tbl, i, 5000)
		}
		in := listen(t, tbl, acct(1))
		listen(t, tbl, acct(2))
		store.setFail(true)
		if err := tbl.exec(t.Context(), func() error {
			tbl.autoAct(poker.Action{Type: poker.Fold})
			return nil
		}); err != nil {
			t.Fatal(err)
		}
		time.Sleep(time.Minute)
		synctest.Wait()
		if v := in.last.(TableView); v.Table.Phase != PhaseWaiting || !v.Table.Saving || v.Table.HandSeq != 1 {
			t.Fatalf("with the store down: %+v", v.Table)
		}
		store.setFail(false)
		time.Sleep(retryInterval)
		synctest.Wait()
		if v := in.last.(TableView); v.Table.Phase != PhasePlaying || v.Table.Saving || v.Table.HandSeq != 2 {
			t.Fatalf("with the store back: %+v", v.Table)
		}
	})
}

func liveWalletTable(t *testing.T, public bool) (*Table, *memStore) {
	t.Helper()
	store := newMemStore()
	nt := NewTable{
		Code: "WALLCODE", Name: "Mesa", SmallBlind: 25, BigBlind: 50, SeatCount: 4,
		Host: acct(1), Creator: acct(1), Public: public, Wallet: true,
	}
	if _, err := store.CreateTable(context.Background(), nt); err != nil {
		t.Fatal(err)
	}
	return startStored(t, store, nt.Code), store
}

func sitLive(t *testing.T, tbl *Table, i int, amount int64) {
	t.Helper()
	if _, err := tbl.SitWithWallet(t.Context(), wallet.AccountID(i), fmt.Sprintf("C%d", i), amount); err != nil {
		t.Fatalf("account %d sits: %v", i, err)
	}
}

func TestWalletReturn(t *testing.T) {
	leaveWith := func(tbl *Table, stack int64) {
		p := tbl.player(acct(1))
		p.Stack = stack
		if err := tbl.do(acct(1), Leave{ActionSeq: tbl.stateSeq}); err != nil {
			t.Fatal(err)
		}
	}
	tests := []struct {
		name     string
		stack    int64
		away     time.Duration
		min, max int64
		rule     bool
	}{
		{"above the maximum", 12000, 29 * time.Minute, 12000, 12000, true},
		{"between", 3000, time.Minute, 3000, 5000, true},
		{"at the minimum", 2000, time.Minute, 2000, 5000, true},
		{"below the minimum", 1999, time.Minute, 2000, 5000, false},
		{"no chips", 0, time.Minute, 2000, 5000, false},
		{"after the window", 12000, 30 * time.Minute, 2000, 5000, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				tbl, store := syncWalletTable(t, 3, 1)
				leaveWith(tbl, tt.stack)
				time.Sleep(tt.away)
				// The rule survives a restart.
				s, _ := store.LoadTable(t.Context(), tbl.code)
				tbl = newTable(s, walletRules(), fixedDeck, store, discardLog)
				close(tbl.done)
				defer tbl.stopTimers()
				l := tbl.buyInLimits(tbl.player(acct(1)))
				if l.Min != tt.min || l.Max != tt.max || (l.ReturnFor > 0) != tt.rule {
					t.Fatalf("limits = %+v", l)
				}
				err := trySit(tbl, 1, tt.min-1)
				var back ReturnStackError
				if errors.As(err, &back) != tt.rule || tt.rule && (back.Min != tt.stack || back.For != 30*time.Minute-tt.away) {
					t.Fatalf("below: %v", err)
				}
				if !tt.rule {
					want(t, "below", err, ErrInvalidBuyIn)
				}
				want(t, "above", trySit(tbl, 1, tt.max+1), ErrInvalidBuyIn)
				buyInto(t, tbl, 1, tt.max)
			})
		})
	}
}

func TestWalletCloseWaitsForTheHand(t *testing.T) {
	tbl, store := syncWalletTable(t, 4, 3)
	hand, legal := tbl.hand, func() int { l, _ := tbl.hand.Legal(); return l.Seat }
	toAct := legal()
	if err := tbl.do(acct(1), CloseTable{ActionSeq: tbl.stateSeq}); err != nil {
		t.Fatal(err)
	}
	if tbl.status != TableOpen || tbl.hand != hand || legal() != toAct {
		t.Fatal("closing touched the hand")
	}
	if !store.tables[tbl.code].Table.Closing || !tbl.buildView(acct(2)).Table.Closing {
		t.Fatal("the request was not stored and shown")
	}
	want(t, "sit while closing", trySit(tbl, 4, 5000), ErrClosed)
	playOut(t, tbl)
	if v := tbl.buildView(acct(2)); tbl.status != TableOpen || v.Hand == nil || v.Hand.Result == nil {
		t.Fatal("the result was not shown before closing")
	}
	if err := tbl.do(acct(1), CloseTable{ActionSeq: tbl.stateSeq}); err != nil || tbl.status != TableOpen {
		t.Fatalf("closing again in the pause: %v, %s", err, tbl.status)
	}
	stacks := map[account.GuestID]int64{}
	for _, p := range tbl.players {
		stacks[p.Guest] = p.Stack
	}
	tbl.endPause(tbl.handSeq)
	if tbl.status != TableClosed || tbl.handSeq != 1 || tbl.unsaved {
		t.Fatalf("after the pause: %s, hand %d", tbl.status, tbl.handSeq)
	}
	for _, e := range store.tables[tbl.code].Ledger[3:] { // nobody was connected
		if e.Kind != CashOut || e.Amount != stacks[e.Guest] {
			t.Fatalf("cash-out %+v, want %d", e, stacks[e.Guest])
		}
		delete(stacks, e.Guest)
	}
	if len(stacks) != 0 || len(tbl.index.seatOf) != 0 {
		t.Fatalf("not returned: %v; claims %v", stacks, tbl.index.seatOf)
	}
}

func TestWalletRemoveWaitsForTheHand(t *testing.T) {
	tbl, _ := syncWalletTable(t, 4, 3)
	l, _ := tbl.hand.Legal()
	victim := tbl.seats[l.Seat]
	if victim.Guest == tbl.host {
		act(t, tbl, callDown(0, l))
		l, _ = tbl.hand.Legal()
		victim = tbl.seats[l.Seat]
	}
	if err := tbl.do(tbl.host, RemovePlayer{ActionSeq: tbl.stateSeq, Seat: victim.Seat}); err != nil {
		t.Fatal(err)
	}
	if now, _ := tbl.hand.Legal(); now.Seat != victim.Seat || !tbl.buildView(tbl.host).Seats[victim.Seat].LeavingAfterHand {
		t.Fatal("the removed player was folded, or is not shown as leaving")
	}
	playOut(t, tbl)
	for _, a := range tbl.hand.View(poker.Spectator).History {
		if a.Type == poker.Fold {
			t.Fatalf("seat %d folded", a.Seat)
		}
	}
	if victim.Status != StatusRemoved || victim.Seat != -1 {
		t.Fatalf("after the hand: %+v", victim)
	}
}

// The goroutine of a closed table lives until the chips are back.
func TestWalletCloseWithStoreDown(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		tbl, store := liveWalletTable(t, false)
		closed := false
		tbl.onClosed = func(string) { closed = true }
		sitLive(t, tbl, 1, 5000)
		in := listen(t, tbl, acct(1))
		store.setFail(true)
		if err := tbl.exec(t.Context(), func() error { return tbl.do(acct(1), CloseTable{ActionSeq: tbl.stateSeq}) }); err != nil {
			t.Fatal(err)
		}
		time.Sleep(time.Minute)
		synctest.Wait()
		if _, ok := in.last.(Closed); !ok || closed || store.tables[tbl.code].Table.Status != TableOpen {
			t.Fatalf("last message %T, closed %v", in.last, closed)
		}
		store.setFail(false)
		time.Sleep(retryInterval)
		<-tbl.done
		if s := store.tables[tbl.code]; !closed || s.Table.Status != TableClosed || len(s.Ledger) != 2 {
			t.Fatalf("stored: %+v", s.Table)
		}
	})
}

func TestWalletAbsence(t *testing.T) {
	for _, tt := range []struct {
		public bool
		limit  time.Duration
	}{{false, 30 * time.Minute}, {true, 5 * time.Minute}} {
		t.Run(fmt.Sprintf("public %v", tt.public), func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				tbl, store := liveWalletTable(t, tt.public)
				_ = tbl.exec(t.Context(), func() error {
					tbl.rules.TimeoutsToSitOut = 1 << 30 // no one acts here, and only being away counts
					return nil
				})
				sitLive(t, tbl, 1, 5000)
				listen(t, tbl, acct(1))
				sitLive(t, tbl, 2, 5000)
				time.Sleep(tt.limit - time.Second)
				in := listen(t, tbl, acct(2)) // back just in time: counts from zero
				time.Sleep(time.Minute)
				synctest.Wait()
				if seatOfGuest(t, tbl, acct(2)) != 1 {
					t.Fatal("lost the seat after coming back")
				}
				in.close()
				time.Sleep(tt.limit + time.Minute)
				synctest.Wait()
				if seatOfGuest(t, tbl, acct(2)) != -1 || seatOfGuest(t, tbl, acct(1)) != 0 {
					t.Fatal("the absent one did not lose the seat, or the present one did")
				}
				s, _ := store.LoadTable(t.Context(), tbl.code)
				if e := s.Ledger[len(s.Ledger)-1]; e.Kind != CashOut || e.Guest != acct(2) || e.Amount == 0 {
					t.Fatalf("last entry = %+v", e)
				}
			})
		})
	}
}

func TestWalletPublicNeedsPublicTables(t *testing.T) {
	r := NewRegistry(newMemStore(), walletRules(), fixedDeck, discardLog)
	r.rules.PublicTables = false
	cfg := publicCfg("a")
	cfg.Wallet = true
	if _, err := r.Create(t.Context(), acct(1), cfg); !errors.Is(err, ErrPublicDisabled) {
		t.Fatalf("public: %v", err)
	}
	cfg.Public = false
	mustCreate(t, r, acct(1), cfg)
}

func TestWalletRegistry(t *testing.T) {
	ctx := t.Context()
	store := newMemStore()
	r := NewRegistry(store, walletRules(), fixedDeck, discardLog)
	t.Cleanup(func() { r.Shutdown(context.Background()) })
	cfg := publicCfg("a")
	cfg.Wallet = true
	private := cfg
	private.Public = false

	off := NewRegistry(newMemStore(), publicRules(), fixedDeck, discardLog)
	_, err := off.Create(ctx, acct(1), private)
	want(t, "accounts off", err, ErrAccountsDisabled)
	_, err = r.Create(ctx, guest(1), private)
	want(t, "guest", err, ErrAccountRequired)
	bots := private
	bots.Bots, bots.BotLevel = 2, bot.Easy
	_, err = r.Create(ctx, acct(1), bots)
	want(t, "bots", err, ErrBotsNotAllowed)

	open, a, b := mustCreate(t, r, acct(1), cfg), mustCreate(t, r, acct(1), private), mustCreate(t, r, acct(2), private)

	// One wallet table per account, also with requests at once.
	errs := make(chan error, 2)
	for _, tbl := range []*Table{a, b} {
		go func() {
			_, err := tbl.SitWithWallet(ctx, 1, "Ana", 5000)
			errs <- err
		}()
	}
	e1, e2 := <-errs, <-errs
	if e1 == nil {
		e1 = e2
	} else if e2 != nil {
		t.Fatalf("both refused: %v, %v", e1, e2)
	}
	var elsewhere SeatedElsewhereError
	if !errors.As(e1, &elsewhere) {
		t.Fatalf("second table: %v", e1)
	}

	// Browser and account are the same person at public tables only.
	ordinary := mustCreate(t, r, guest(9), publicCfg("b"))
	if _, err := ordinary.Sit(ctx, guest(1), "Ana"); err != nil {
		t.Fatal(err)
	}
	me := Visitor{Guest: guest(1), Account: 1}
	if err := r.CheckOtherSeat(open, me); !errors.As(err, &elsewhere) || elsewhere.Code != ordinary.code {
		t.Fatalf("guest seat not seen: %v", err)
	}
	if err := errors.Join(r.CheckOtherSeat(a, me), r.CheckOtherSeat(ordinary, me)); err != nil {
		t.Fatalf("private tables do not count: %v", err)
	}
	if _, err := open.SitWithWallet(ctx, 3, "Caio", 5000); err != nil {
		t.Fatal(err)
	}
	if err := r.CheckOtherSeat(ordinary, Visitor{Guest: guest(3), Account: 3}); !errors.As(err, &elsewhere) {
		t.Fatalf("account seat not seen: %v", err)
	}

	listen(t, open, acct(3)) // only tables with someone present are listed
	rows, err := r.PublicTables()
	if err != nil || len(rows) != 1 {
		t.Fatalf("listed = %+v, %v", rows, err)
	}
	for _, l := range rows {
		if l.Wallet != (l.Code == open.code) {
			t.Fatalf("listing = %+v", l)
		}
	}
	s, err := r.SummaryFor(ctx, a.code, me)
	if err != nil || !s.Wallet || !s.You.IsHost || s.BuyIn != (BuyInLimits{Min: 2000, Max: 5000}) {
		t.Fatalf("summary = %+v, %v", s, err)
	}
	if s, _ := r.SummaryFor(ctx, a.code, Visitor{Guest: guest(1)}); s.You.IsHost {
		t.Fatal("signed out, still the host")
	}

	r.ForgetAccount(ctx, 3)
	if err := open.exec(ctx, func() error {
		if row := open.scoreboard()[0]; !row.Deleted || row.Nickname != "" {
			t.Errorf("row of a deleted account = %+v", row)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

func TestWalletLoad(t *testing.T) {
	tests := []struct {
		name             string
		accounts, public bool
		closing          bool
		private, listed  TableStatus // of the private and of the public table
	}{
		{"all on", true, true, false, TableOpen, TableOpen},
		{"accounts off", false, true, false, TableClosed, TableClosed},
		{"public tables off", true, false, false, TableOpen, TableClosed},
		{"closing was asked", true, true, true, TableClosed, TableClosed},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := t.Context()
			store := newMemStore()
			for i, code := range []string{"PRIVATEX", "PUBLICXX"} {
				id, _ := store.CreateTable(ctx, NewTable{
					Code: code, SmallBlind: 25, BigBlind: 50, SeatCount: 2, Host: acct(i + 1), Creator: acct(i + 1), Wallet: true, Public: i == 1,
				})
				s, _ := store.LoadTable(ctx, code)
				s.Table.ID, s.Table.Closing = id, tt.closing
				s.Players = []PlayerRecord{{Guest: acct(i + 1), Nickname: "A", NicknameKey: "a", Stack: 5000, Status: StatusActive}}
				s.Ledger = []LedgerEntry{{Seq: 1, Guest: acct(i + 1), Kind: BuyIn, Amount: 5000}}
				if err := store.SaveBetweenHands(ctx, s); err != nil {
					t.Fatal(err)
				}
			}
			rules := walletRules()
			rules.Accounts, rules.PublicTables = tt.accounts, tt.public
			if tt.private == TableClosed {
				store.setFail(true)
				if NewRegistry(store, rules, fixedDeck, discardLog).Load(ctx) == nil {
					t.Fatal("Load went on without closing the tables")
				}
				store.setFail(false)
			}
			r := NewRegistry(store, rules, fixedDeck, discardLog)
			if err := r.Load(ctx); err != nil {
				t.Fatal(err)
			}
			defer r.Shutdown(context.Background())
			for code, status := range map[string]TableStatus{"PRIVATEX": tt.private, "PUBLICXX": tt.listed} {
				s, _ := store.LoadTable(ctx, code)
				if s.Table.Status != status || status == TableClosed && (len(s.Ledger) != 2 || s.Ledger[1].Amount != 5000) {
					t.Errorf("%s = %+v, %d entries", code, s.Table, len(s.Ledger))
				}
			}
			claimed := 0
			if tt.private == TableOpen {
				claimed++
			}
			if tt.listed == TableOpen {
				claimed++
			}
			if len(r.index.seatOf) != claimed {
				t.Errorf("claims = %v", r.index.seatOf)
			}
		})
	}
}

// A wallet table leaks no card, and nothing of the accounts, in any phase.
func TestWalletViewLeaksNothing(t *testing.T) {
	tbl, _ := syncWalletTable(t, 4, 3)
	check := func() {
		t.Helper()
		for i := 1; i <= 3; i++ {
			v := tbl.buildView(acct(i))
			if !v.Table.Wallet {
				t.Fatal("the view does not say it is a wallet table")
			}
			if s := fmt.Sprintf("%+v", v); strings.Contains(s, accountPrefix) {
				t.Fatalf("account id in the view: %s", s)
			}
			if tbl.phase != PhasePlaying {
				continue
			}
			for seat, cards := range holeCards(tbl.hand) {
				for _, c := range viewCards(v) {
					if seat != v.You.Seat && (c == cards[0] || c == cards[1]) {
						t.Fatalf("account %d sees %s of seat %d", i, c, seat)
					}
				}
			}
		}
	}
	for tbl.phase == PhasePlaying {
		check()
		l, _ := tbl.hand.Legal()
		act(t, tbl, callDown(0, l))
	}
	check()
}

// Account ids are small numbers: a plain digest of one could be guessed.
func TestWalletPublicIDCannotBeGuessed(t *testing.T) {
	tbl, _ := syncWalletTable(t, 3, 1)
	id := tbl.buildView(acct(1)).Seats[0].PlayerID
	sum := sha256.Sum256([]byte(tbl.code + "/" + string(acct(1))))
	if id == hex.EncodeToString(sum[:8]) {
		t.Fatal("the public id is a digest of public data")
	}
	if again := tbl.buildView(acct(1)).Seats[0].PlayerID; again != id {
		t.Fatalf("id changed: %q, was %q", again, id)
	}
}
