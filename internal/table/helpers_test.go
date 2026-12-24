package table

import (
	"fmt"
	"io"
	"log/slog"
	"strings"
	"testing"

	"github.com/mathsant/pokerbagres-web/internal/account"
	"github.com/mathsant/pokerbagres-web/internal/bot"
	"github.com/mathsant/pokerbagres-web/internal/poker"
	"github.com/mathsant/pokerbagres-web/internal/poker/card"
)

var discardLog = slog.New(slog.NewTextHandler(io.Discard, nil))

// fixedDeck always deals the ordered deck.
func fixedDeck() card.Deck { return card.NewOrderedDeck() }

// deckFrom puts the given cards (short form) first, then the rest in order.
func deckFrom(t *testing.T, first ...string) Shuffler {
	t.Helper()
	var d card.Deck
	used := map[card.Card]bool{}
	for _, s := range first {
		c, err := card.Parse(s)
		if err != nil {
			t.Fatal(err)
		}
		d = append(d, c)
		used[c] = true
	}
	for _, c := range card.NewOrderedDeck() {
		if !used[c] {
			d = append(d, c)
		}
	}
	return func() card.Deck { return append(card.Deck(nil), d...) }
}

// guest returns the id used by tests for seat i.
func guest(i int) account.GuestID { return account.GuestID(fmt.Sprintf("guest-%d", i)) }

// syncTable builds a table that the test drives directly, with no goroutine:
// the test is the only one touching the state. done is closed, so timers that
// fire are dropped. statuses has one entry per seat; "" leaves it empty.
func syncTable(t *testing.T, seatCount int, statuses ...PlayerStatus) (*Table, *memStore) {
	t.Helper()
	store := newMemStore()
	rules := DefaultRules()
	s := Snapshot{Table: TableRecord{
		ID: 1, Code: "TESTCODE", Name: "Mesa", SmallBlind: 25, BigBlind: 50,
		SeatCount: seatCount, Host: guest(0), Status: TableOpen, DealerSeat: -1,
	}}
	store.tables[s.Table.Code] = &Snapshot{Table: s.Table}
	seq := int64(0)
	for i, st := range statuses {
		if st == "" {
			continue
		}
		stack := rules.StartingStack(50)
		if st == StatusBusted {
			stack = 0
		}
		s.Players = append(s.Players, PlayerRecord{
			Guest: guest(i), Nickname: fmt.Sprintf("P%d", i), NicknameKey: fmt.Sprintf("p%d", i),
			Seat: i, Stack: stack, Status: st,
		})
		seq++
		s.Ledger = append(s.Ledger, LedgerEntry{Seq: seq, Guest: guest(i), Kind: BuyIn, Amount: rules.StartingStack(50)})
	}
	tbl := newTable(s, rules, fixedDeck, store, discardLog)
	close(tbl.done)
	t.Cleanup(tbl.stopTimers)
	return tbl, store
}

func actives(n int) []PlayerStatus {
	out := make([]PlayerStatus, n)
	for i := range out {
		out[i] = StatusActive
	}
	return out
}

// viewCards lists every card a view carries, wherever it is.
func viewCards(v TableView) []card.Card {
	var out []card.Card
	out = append(out, v.You.HoleCards...)
	if v.You.BestHand != nil {
		out = append(out, v.You.BestHand.Cards...)
	}
	for _, s := range v.Seats {
		if s != nil {
			out = append(out, s.HoleCards...)
		}
	}
	if h := v.Hand; h != nil {
		out = append(out, h.Board...)
		if r := h.Result; r != nil {
			for _, sh := range r.Shown {
				out = append(out, sh.HoleCards...)
				out = append(out, sh.Rank.Cards...)
			}
			for _, d := range h.Revealed {
				out = append(out, d.HoleCards...)
			}
			for _, p := range r.Pots {
				for _, w := range p.Winners {
					if w.Rank != nil {
						out = append(out, w.Rank.Cards...)
					}
				}
			}
		}
	}
	return out
}

// holeCards returns the private cards of every dealt seat, read from the engine.
func holeCards(h *poker.Hand) map[int][]card.Card {
	out := map[int][]card.Card{}
	for s := range 9 {
		v := h.View(s)
		for _, p := range v.Players {
			if p.Seat == s && p.HoleCards != nil {
				out[s] = p.HoleCards
			}
		}
	}
	return out
}

// act applies the action of the player to act through the table, as a command would.
func act(t *testing.T, tbl *Table, a poker.Action) {
	t.Helper()
	l, ok := tbl.hand.Legal()
	if !ok {
		t.Fatal("no one to act")
	}
	p := tbl.seats[l.Seat]
	if err := tbl.doAction(p, PlayerAction{ActionSeq: tbl.stateSeq, Action: a}); err != nil {
		t.Fatalf("action %v by seat %d: %v", a, l.Seat, err)
	}
}

// makeBot turns the player at seat into a bot of level, as if added by the
// host before the hand.
func makeBot(t *testing.T, tbl *Table, seat int, level bot.Level) *Player {
	t.Helper()
	p := tbl.seats[seat]
	if p == nil {
		t.Fatalf("seat %d is empty", seat)
	}
	p.Bot = &BotInfo{Level: level}
	return p
}

// addWaiting puts a person in the queue for a bot's seat, without the checks of Sit.
func addWaiting(tbl *Table, g account.GuestID, nick string) *Player {
	p := &Player{Guest: g, Nickname: nick, NicknameKey: strings.ToLower(nick), Seat: -1, Status: StatusWaiting}
	tbl.players = append(tbl.players, p)
	return p
}
