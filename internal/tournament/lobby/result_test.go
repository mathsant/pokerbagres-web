package lobby

import (
	"errors"
	"log/slog"
	"testing"
	"time"

	"github.com/mathsant/pokerbagres-web/internal/table"
	"github.com/mathsant/pokerbagres-web/internal/tournament"
	"github.com/mathsant/pokerbagres-web/internal/wallet"
)

func (f *fixture) cancelAll(t *testing.T) {
	t.Helper()
	if err := CancelAll(t.Context(), f.pool, false, slog.New(slog.DiscardHandler)); err != nil {
		t.Fatal(err)
	}
}

func (f *fixture) result(t *testing.T, code string, id wallet.AccountID) Result {
	t.Helper()
	r, err := f.Result(t.Context(), code, id)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

// full fills a tournament and returns the code of its table.
func (f *fixture) full(t *testing.T, buyIn int64, seats int) ([]wallet.AccountID, string) {
	t.Helper()
	ids := f.accounts(t, seats)
	o := f.open(t, buyIn, seats)
	for _, id := range ids {
		f.join(t, id, o.ID)
	}
	return ids, f.active(t, ids[0]).Code
}

// Starting with the Sit & Go off gives the queue back and shares what was not
// paid, even after a prize.
func TestCancelAll(t *testing.T) {
	f := setup(t, tournament.DefaultConfig())
	ids, code := f.full(t, 1000, 6)
	queued := f.account(t, "Queued", 15000)
	f.join(t, queued, f.open(t, 5000, 6).ID)
	f.crash()

	// Four are out: the third place was paid, and the others got nothing.
	store := table.NewPgStore(f.pool)
	s, err := store.LoadTable(t.Context(), code)
	if err != nil {
		t.Fatal(err)
	}
	stacks := []int64{5000, 4000, 0, 0, 0, 0}
	for i := range s.Players {
		s.Players[i].Stack = stacks[s.Players[i].Seat]
	}
	for i, prize := range []int64{0, 0, 1200, 0, 0, 0} {
		if i >= 2 {
			e := &s.Tournament.Entries[i]
			e.Position, e.Prize, e.EndedAt, e.Unpaid = i+1, prize, time.Now(), true
		}
	}
	if err := store.SaveBetweenHands(t.Context(), s); err != nil {
		t.Fatal(err)
	}
	for range 2 { // a second start finds nothing to cancel
		f.cancelAll(t)
		want := []int64{16400, 16400, 15200, 14000, 14000, 14000} // 4.800 between two
		for i, id := range ids {
			if b := f.balance(t, id); b != want[i] {
				t.Errorf("player %d has %d, want %d", i, b, want[i])
			}
		}
		if b := f.balance(t, queued); b != 15000 {
			t.Errorf("the queue got %d back", b)
		}
	}
	if n := f.scan(t, "SELECT count(*) FROM tables WHERE status = 'open'"); n != 0 {
		t.Errorf("%d tables still open", n)
	}
	r := f.result(t, code, ids[0])
	if r.Status != tournament.Cancelled || r.Players[0].Refund != 2400 || r.Players[0].Position != 0 || r.WinningHand != nil {
		t.Errorf("result = %+v", r)
	}
	if f.active(t, ids[0]) != nil || f.active(t, queued) != nil {
		t.Error("someone is still in a tournament")
	}
	f.boot(t) // on again: a whole menu
	if list, _ := f.List(t.Context()); len(list) != 4 {
		t.Errorf("menu = %+v", list)
	}
}

func TestResultOnlyForPlayers(t *testing.T) {
	f := setup(t, tournament.DefaultConfig())
	stranger := f.account(t, "Stranger", 15000)
	left := f.account(t, "Left", 15000)
	o := f.open(t, 500, 2)
	f.join(t, left, o.ID)
	if err := f.Leave(t.Context(), left, o.ID); err != nil {
		t.Fatal(err)
	}
	ids, code := f.full(t, 500, 2)
	r := f.result(t, code, ids[1])
	if r.Status != tournament.Starting || len(r.Players) != 2 || r.BuyIn != 500 || r.Prizes[0] != 1000 || r.Players[0].You || !r.Players[1].You {
		t.Errorf("result = %+v", r)
	}
	if r.Players[0].HandsWon != nil {
		t.Errorf("hands won before the first hand: %d", *r.Players[0].HandsWon)
	}
	for _, id := range []wallet.AccountID{stranger, left, 0} {
		if _, err := f.Result(t.Context(), code, id); !errors.Is(err, ErrNotFound) {
			t.Errorf("account %d saw the result: %v", id, err)
		}
	}
	if _, err := f.Result(t.Context(), "NOPE", ids[0]); !errors.Is(err, ErrNotFound) {
		t.Errorf("no such code: %v", err)
	}
	// The statement links to it only for who played.
	entries := func(id wallet.AccountID) []wallet.Entry {
		es, _, err := wallet.NewService(f.pool, wallet.DefaultConfig(), nil).Entries(t.Context(), id, 0, 10)
		if err != nil {
			t.Fatal(err)
		}
		return es
	}
	if e := entries(ids[0])[0]; e.Kind != wallet.TournamentBuyIn || e.ResultCode != code || e.Amount != -500 {
		t.Errorf("entry of a player = %+v", e)
	}
	if e := entries(left)[0]; e.Kind != wallet.TournamentRefund || e.ResultCode != "" {
		t.Errorf("entry of who left = %+v", e)
	}
}
