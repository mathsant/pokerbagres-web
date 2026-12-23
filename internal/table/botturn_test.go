package table

import (
	"bytes"
	"context"
	"log/slog"
	"math/rand/v2"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/mathsant/pokerbagres-web/internal/bot"
	"github.com/mathsant/pokerbagres-web/internal/poker"
	"github.com/mathsant/pokerbagres-web/internal/poker/card"
)

// liveBotTable is liveTable with a chance to set bot fields before the
// goroutine starts. Inside a synctest bubble it must be created in the bubble.
func liveBotTable(t *testing.T, seatCount int, setup func(*Table)) (*Table, *memStore) {
	t.Helper()
	store := newMemStore()
	nt := NewTable{Code: "LIVECODE", Name: "Mesa", SmallBlind: 25, BigBlind: 50, SeatCount: seatCount, Host: guest(0)}
	id, err := store.CreateTable(context.Background(), nt)
	if err != nil {
		t.Fatal(err)
	}
	s, _ := store.LoadTable(context.Background(), nt.Code)
	s.Table.ID = id
	tbl := newTable(s, DefaultRules(), fixedDeck, store, discardLog)
	tbl.botRand = rand.New(rand.NewPCG(1, 2))
	if setup != nil {
		setup(tbl)
	}
	tbl.start(context.Background())
	t.Cleanup(tbl.stop)
	return tbl, store
}

// hostAddBot adds a bot as the host through the table goroutine.
func hostAddBot(t *testing.T, tbl *Table, seat int, level bot.Level) {
	t.Helper()
	var seq int64
	_ = tbl.exec(context.Background(), func() error { seq = tbl.stateSeq; return nil })
	if err := do(tbl, guest(0), AddBot{ActionSeq: seq, Seat: seat, Level: level}); err != nil {
		t.Fatalf("AddBot: %v", err)
	}
}

// read runs f on the table goroutine.
func read(t *testing.T, tbl *Table, f func()) {
	t.Helper()
	if err := tbl.exec(context.Background(), func() error { f(); return nil }); err != nil {
		t.Fatal(err)
	}
}

// recorder is a fake decider that remembers the views it got.
type recorder struct {
	mu    sync.Mutex
	views []poker.PlayerView
	act   func(poker.PlayerView) poker.Action
}

func (r *recorder) decide(v poker.PlayerView, _ bot.Level, _ *rand.Rand) poker.Action {
	r.mu.Lock()
	r.views = append(r.views, v)
	r.mu.Unlock()
	return r.act(v)
}

func (r *recorder) count() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.views)
}

func (r *recorder) view(i int) poker.PlayerView {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.views[i]
}

func checkOrCall(v poker.PlayerView) poker.Action {
	if slices.Contains(v.Legal.Types, poker.Check) {
		return poker.Action{Type: poker.Check}
	}
	return poker.Action{Type: poker.Call}
}

// Heads-up, dealer seat 0: the person (seat 0) acts first preflop and calls,
// then the bot (seat 1) has its turn.
func botsTurn(t *testing.T, tbl *Table) <-chan Outbound {
	t.Helper()
	sit(t, tbl, guest(1), "Ana")
	hostAddBot(t, tbl, 1, bot.Medium)
	a := connect(t, tbl, guest(1))
	synctest.Wait()
	v := latest(t, a)
	if v.Hand == nil || v.Hand.ToAct != 0 {
		t.Fatalf("hand %+v, want the person to act first", v.Hand)
	}
	if err := do(tbl, guest(1), PlayerAction{ActionSeq: v.StateSeq, Action: poker.Action{Type: poker.Call}}); err != nil {
		t.Fatal(err)
	}
	synctest.Wait()
	return a
}

// The bot acts between BotThinkMin and BotThinkMax after its turn starts, and
// decides on exactly the view a player in its seat gets, with no hidden card.
func TestBotActsAfterThinkingOnThePlayerView(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		rec := &recorder{act: checkOrCall}
		tbl, _ := liveBotTable(t, 2, func(tbl *Table) { tbl.decide = rec.decide })
		a := botsTurn(t, tbl)
		if rec.count() != 1 {
			t.Fatalf("decide called %d times, want 1", rec.count())
		}
		var want poker.PlayerView
		var others [][]string
		read(t, tbl, func() {
			want = tbl.hand.View(1)
			for s, cs := range holeCards(tbl.hand) {
				if s != 1 {
					for _, c := range cs {
						others = append(others, []string{c.String()})
					}
				}
			}
		})
		got := rec.view(0)
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("bot view differs from the player view of its seat:\n got %+v\nwant %+v", got, want)
		}
		for _, p := range got.Players {
			if p.Seat != 1 && p.HoleCards != nil {
				t.Fatalf("bot sees the cards of seat %d", p.Seat)
			}
		}
		if len(others) == 0 {
			t.Fatal("no other hole cards to compare")
		}

		rules := DefaultRules()
		time.Sleep(rules.BotThinkMin - time.Millisecond)
		synctest.Wait()
		if v := latest(t, a); v.Hand.Street != poker.Preflop || v.Hand.ToAct != 1 {
			t.Fatalf("bot acted before %s", rules.BotThinkMin)
		}
		time.Sleep(rules.BotThinkMax - rules.BotThinkMin + 2*time.Millisecond)
		synctest.Wait()
		if v := latest(t, a); v.Hand.Street != poker.Flop {
			t.Fatalf("bot did not act within %s: street %s", rules.BotThinkMax, v.Hand.Street)
		}
	})
}

// A bot that does not answer is handled by the turn clock, like a person, and
// does not sit out.
func TestStuckBotTimesOut(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		release := make(chan struct{})
		rec := &recorder{act: func(v poker.PlayerView) poker.Action {
			<-release
			return poker.Action{Type: poker.Fold}
		}}
		tbl, _ := liveBotTable(t, 2, func(tbl *Table) { tbl.decide = rec.decide })
		a := botsTurn(t, tbl)
		rules := DefaultRules()
		time.Sleep(rules.TurnTime + rules.ReserveTime + time.Second)
		synctest.Wait()
		v := latest(t, a)
		var checked bool
		for _, r := range v.Hand.History {
			if r.Seat == 1 && r.Type == poker.Check {
				checked = true
			}
		}
		if !checked {
			t.Fatalf("bot did not check when its time ran out: %+v", v.Hand.History)
		}
		// Let the stuck answer arrive: it belongs to an old turn and is dropped.
		close(release)
		time.Sleep(DefaultRules().BotThinkMax)
		synctest.Wait()
		read(t, tbl, func() {
			if b := tbl.seats[1]; b.Status != StatusActive || b.TimeoutsInARow != 0 {
				t.Errorf("bot after timing out: status %s, timeouts %d", b.Status, b.TimeoutsInARow)
			}
		})
	})
}

// Real bots and one person play hand after hand without the table stopping.
func TestBotsPlayHandAfterHand(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		tbl, _ := liveBotTable(t, 4, nil)
		sit(t, tbl, guest(1), "Ana")
		for s, lv := range map[int]bot.Level{1: bot.Easy, 2: bot.Medium, 3: bot.Hard} {
			hostAddBot(t, tbl, s, lv)
		}
		a := connect(t, tbl, guest(1))
		var v TableView
		for range 2000 {
			synctest.Wait()
			if len(a) > 0 {
				v = latest(t, a)
			}
			if v.Table.HandSeq > 5 {
				return
			}
			if v.You.Legal != nil {
				act := poker.Action{Type: poker.Call}
				if slices.Contains(v.You.Legal.Types, poker.Check) {
					act.Type = poker.Check
				}
				if err := do(tbl, guest(1), PlayerAction{ActionSeq: v.StateSeq, Action: act}); err != nil {
					t.Fatal(err)
				}
				continue
			}
			time.Sleep(500 * time.Millisecond)
		}
		t.Fatal("five hands did not finish")
	})
}

// Someone waiting for a bot's seat connects and gets the public table.
func TestWaitingPersonConnects(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		tbl, _ := liveBotTable(t, 2, nil)
		sit(t, tbl, guest(1), "Ana")
		hostAddBot(t, tbl, 1, bot.Easy)
		seat, err := tbl.Sit(context.Background(), guest(2), "Bia")
		if err != nil || seat != -1 {
			t.Fatalf("seat %d, err %v; want to wait", seat, err)
		}
		ch := connect(t, tbl, guest(2))
		v := latest(t, ch)
		if v.You.Seat != -1 || v.You.Status != StatusWaiting || v.You.HoleCards != nil || v.WaitingCount != 1 {
			t.Fatalf("waiting view: you %+v, waiting %d", v.You, v.WaitingCount)
		}
		if v.Hand == nil || !v.Seats[1].LeavingAfterHand {
			t.Fatal("the bot giving up its seat is not shown")
		}
	})
}

// Bots open no connection: a table where only bots play and no person is
// connected closes after IdleClose (spec 003, garantia 13).
func TestIdleCloseWithBots(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		tbl, store := liveBotTable(t, 4, nil)
		sit(t, tbl, guest(1), "Ana") // seated, never connected: will time out and sit out
		for s := 1; s < 4; s++ {
			hostAddBot(t, tbl, s, bot.Easy)
		}
		rules := DefaultRules()
		time.Sleep(rules.IdleClose - time.Second)
		synctest.Wait()
		if store.lastSave().Table.Status != TableOpen {
			t.Fatal("closed too early")
		}
		time.Sleep(time.Second)
		synctest.Wait()
		if s := store.lastSave(); s.Table.Status != TableClosed {
			t.Fatal("bots kept the table open")
		}
	})
}

// The log of hands with bots, their decisions and a refused bot action
// included, carries no card (RF-028).
func TestLogWithBotsHasNoCards(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var mu sync.Mutex
		var buf bytes.Buffer
		h := slog.NewJSONHandler(&lockedWriter{mu: &mu, w: &buf}, &slog.HandlerOptions{Level: slog.LevelDebug})
		first := true
		tbl, _ := liveBotTable(t, 3, func(tbl *Table) {
			tbl.log = slog.New(h).With("table_code", tbl.code)
			tbl.decide = func(v poker.PlayerView, lv bot.Level, rng *rand.Rand) poker.Action {
				mu.Lock()
				illegal := first
				first = false
				mu.Unlock()
				if illegal {
					return poker.Action{Type: poker.Raise, Amount: -1}
				}
				return bot.Decide(v, lv, rng)
			}
		})
		sit(t, tbl, guest(1), "Ana")
		hostAddBot(t, tbl, 1, bot.Hard)
		hostAddBot(t, tbl, 2, bot.Medium)
		a := connect(t, tbl, guest(1))
		var v TableView
		for range 3000 {
			synctest.Wait()
			if len(a) > 0 {
				v = latest(t, a)
			}
			if v.Table.HandSeq > 4 {
				break
			}
			if v.You.Legal != nil {
				_ = do(tbl, guest(1), PlayerAction{ActionSeq: v.StateSeq, Action: callDown(0, *v.You.Legal)})
				continue
			}
			time.Sleep(500 * time.Millisecond)
		}
		if v.Table.HandSeq <= 4 {
			t.Fatal("four hands did not finish")
		}
		mu.Lock()
		out := buf.String()
		mu.Unlock()
		if !strings.Contains(out, `"msg":"bot action"`) || !strings.Contains(out, `"bot":true`) {
			t.Fatalf("bot decisions not logged:\n%s", out)
		}
		for _, c := range card.NewOrderedDeck() {
			if containsCard(out, c) {
				t.Fatalf("log contains card %s:\n%s", c, out)
			}
		}
	})
}

type lockedWriter struct {
	mu *sync.Mutex
	w  *bytes.Buffer
}

func (l *lockedWriter) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.w.Write(p)
}
