package transport

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/mathsant/pokerbagres-web/internal/account"
	"github.com/mathsant/pokerbagres-web/internal/bot"
	"github.com/mathsant/pokerbagres-web/internal/poker"
	"github.com/mathsant/pokerbagres-web/internal/poker/card"
	"github.com/mathsant/pokerbagres-web/internal/table"
	"github.com/mathsant/pokerbagres-web/internal/table/tabletest"
)

var discard = slog.New(slog.NewTextHandler(io.Discard, nil))

func fastRules() table.Rules {
	r := table.DefaultRules()
	r.FoldPause, r.ShowdownPause, r.RunoutStreetPause = 10*time.Millisecond, 10*time.Millisecond, 0
	r.DealGrace = 0
	return r
}

// sixHanded is a running 6-seat table where every seat is connected.
type sixHanded struct {
	t       *testing.T
	tbl     *table.Table
	guests  []account.GuestID
	conns   []<-chan table.Outbound
	last    []table.TableView
	dealt   map[int][]card.Card // hole cards of hand 2, by seat
	checked int
	reveal  bool // the table opens every hand after its end
}

func newSixHanded(t *testing.T) *sixHanded { return newSixHandedWith(t, false) }

func newSixHandedWith(t *testing.T, reveal bool) *sixHanded {
	t.Helper()
	reg := table.NewRegistry(tabletest.NewMemStore(), fastRules(), table.CryptoShuffle, discard)
	t.Cleanup(func() { reg.Shutdown(context.Background()) })
	code, err := reg.Create(t.Context(), "host", table.CreateConfig{Name: "Mesa", SmallBlind: 25, BigBlind: 50, Seats: 6, RevealHands: reveal})
	if err != nil {
		t.Fatal(err)
	}
	tbl, _ := reg.Get(t.Context(), code)
	s := &sixHanded{t: t, tbl: tbl, reveal: reveal, last: make([]table.TableView, 6)}
	for i := range 6 {
		g := account.GuestID(fmt.Sprintf("g%d", i))
		if _, err := tbl.Sit(t.Context(), g, fmt.Sprintf("P%d", i)); err != nil {
			t.Fatal(err)
		}
		s.guests = append(s.guests, g)
	}
	for _, g := range s.guests {
		ch, _, err := tbl.Connect(t.Context(), g)
		if err != nil {
			t.Fatal(err)
		}
		s.conns = append(s.conns, ch)
	}
	s.drain()
	// Hand 1 started with two players; fold it away and wait for a 6-handed hand.
	for s.last[0].Table.HandSeq < 2 || s.last[0].Table.Phase != table.PhasePlaying {
		if s.last[0].Table.Phase == table.PhasePlaying {
			s.act(poker.Action{Type: poker.Fold})
		} else {
			time.Sleep(20 * time.Millisecond)
			s.drain()
		}
	}
	s.dealt = map[int][]card.Card{}
	for i, v := range s.last {
		if len(v.You.HoleCards) != 2 {
			t.Fatalf("seat %d has no cards in hand 2", i)
		}
		s.dealt[v.You.Seat] = v.You.HoleCards
	}
	return s
}

// act makes the player to act do a; it fails the test on error.
func (s *sixHanded) act(a poker.Action) {
	s.t.Helper()
	toAct := s.last[0].Hand.ToAct
	g := s.guests[toAct]
	if err := s.tbl.Do(context.Background(), g, table.PlayerAction{ActionSeq: s.last[0].StateSeq, Action: a}); err != nil {
		s.t.Fatalf("seat %d %v: %v", toAct, a, err)
	}
	s.drain()
}

// drain reads every queued message, checks its JSON for leaks and keeps the
// last view of each player.
func (s *sixHanded) drain() {
	s.t.Helper()
	time.Sleep(5 * time.Millisecond)
	for i, ch := range s.conns {
		for len(ch) > 0 {
			m := <-ch
			b, err := json.Marshal(outboundMessage(m))
			if err != nil {
				s.t.Fatal(err)
			}
			if v, ok := m.(table.TableView); ok {
				s.last[i] = v
				if s.dealt != nil && v.Table.HandSeq == 2 {
					s.checkLeak(i, v, string(b))
				}
			}
		}
	}
}

// checkLeak fails if the JSON sent to seat holds a card of another seat that
// the seat may not see: before the end of the hand, none; at the end, only
// the hands of players who did not fold, and only if two or more remain. A
// table that reveals the hands opens all of them then, and none before.
func (s *sixHanded) checkLeak(seat int, v table.TableView, js string) {
	s.t.Helper()
	s.checked++
	folded := map[int]bool{}
	inHand := 0
	if v.Hand != nil {
		for _, r := range v.Hand.History {
			if r.Type == poker.Fold {
				folded[r.Seat] = true
			}
		}
	}
	for other := range s.dealt {
		if !folded[other] {
			inHand++
		}
	}
	if s.reveal && v.Table.Phase == table.PhaseShowdownPause {
		for other, cards := range s.dealt {
			for _, c := range cards {
				if !containsCard(js, c) {
					s.t.Fatalf("message to seat %d does not reveal %s of seat %d:\n%s", seat, c, other, js)
				}
			}
		}
		return
	}
	showdown := v.Table.Phase == table.PhaseShowdownPause && inHand >= 2
	for other, cards := range s.dealt {
		if other == seat || (showdown && !folded[other]) {
			continue
		}
		for _, c := range cards {
			if v.Hand != nil && slices.Contains(v.Hand.Board, c) {
				continue
			}
			if containsCard(js, c) {
				s.t.Fatalf("message to seat %d (phase %s) leaks %s of seat %d:\n%s", seat, v.Table.Phase, c, other, js)
			}
		}
	}
}

func TestLeakTableState(t *testing.T) {
	policies := []struct {
		name string
		pick func(step int, l poker.LegalActions) poker.Action
	}{
		{"showdown", func(_ int, l poker.LegalActions) poker.Action { return checkOrCall(l) }},
		{"two fold then showdown", func(step int, l poker.LegalActions) poker.Action {
			if step < 2 {
				return poker.Action{Type: poker.Fold}
			}
			return checkOrCall(l)
		}},
		{"everyone folds", func(int, poker.LegalActions) poker.Action { return poker.Action{Type: poker.Fold} }},
		{"all-in and call, others fold", func(step int, l poker.LegalActions) poker.Action {
			switch {
			case step == 0:
				return poker.Action{Type: poker.AllIn}
			case step == 1 && slices.Contains(l.Types, poker.AllIn):
				return poker.Action{Type: poker.AllIn}
			}
			return poker.Action{Type: poker.Fold}
		}},
	}
	for i := range 2 * len(policies) {
		p, reveal := policies[i/2], i%2 == 1
		t.Run(fmt.Sprintf("%s, reveal %v", p.name, reveal), func(t *testing.T) {
			s := newSixHandedWith(t, reveal)
			for step := 0; s.last[0].Table.Phase == table.PhasePlaying && s.last[0].Table.HandSeq == 2; step++ {
				toAct := s.last[0].Hand.ToAct
				l := s.last[toAct].You.Legal
				if l == nil {
					t.Fatalf("seat %d to act has no legal actions", toAct)
				}
				s.act(p.pick(step, *l))
			}
			if s.checked < 6*3 {
				t.Fatalf("only %d messages checked", s.checked)
			}
		})
	}
}

func TestLeakOtherMessages(t *testing.T) {
	s := newSixHanded(t)
	// action_rejected for every reason, closing and removal, all serialized
	// while hand 2 is running.
	var msgs []any
	for _, err := range []error{
		table.ErrStale, poker.ErrNotYourTurn, poker.ErrActionNotAllowed, poker.ErrAmountTooLow,
		poker.ErrAmountTooHigh, table.ErrNotHost, table.ErrInvalidSeat, table.ErrNotAllowedNow,
		table.ErrNotSeated, poker.ErrHandFinished, bot.ErrInvalidLevel, table.ErrNotAllowedInPublic,
	} {
		msgs = append(msgs, rejectedMessage(s.last[0].StateSeq, err))
	}
	msgs = append(msgs, outboundMessage(table.Removed{}), outboundMessage(table.SeatLost{}))
	msgs = append(msgs, outboundMessage(table.Closed{Scoreboard: s.last[0].Scoreboard}))
	for _, err := range allErrors() {
		_, body := errorResponse(err)
		msgs = append(msgs, body)
	}
	for _, m := range msgs {
		b, err := json.Marshal(m)
		if err != nil {
			t.Fatal(err)
		}
		for seat, cards := range s.dealt {
			for _, c := range cards {
				if containsCard(string(b), c) {
					t.Fatalf("%s leaks %s of seat %d", b, c, seat)
				}
			}
		}
	}
}

func checkOrCall(l poker.LegalActions) poker.Action {
	if slices.Contains(l.Types, poker.Check) {
		return poker.Action{Type: poker.Check}
	}
	return poker.Action{Type: poker.Call}
}

// containsCard looks for the short form as a whole token ("As" but not "Ask").
func containsCard(s string, c card.Card) bool {
	short := c.String()
	for i := 0; ; {
		j := strings.Index(s[i:], short)
		if j < 0 {
			return false
		}
		j += i
		before := j == 0 || !isAlnum(s[j-1])
		after := j+2 >= len(s) || !isAlnum(s[j+2])
		if before && after {
			return true
		}
		i = j + 1
	}
}

func isAlnum(b byte) bool {
	return b >= '0' && b <= '9' || b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z'
}

func allErrors() []error {
	out := []error{errors.New("some internal failure with As Kd")}
	out = append(out, table.SeatedElsewhereError{Code: "ABCDEFGH", Name: "Mesa"})
	for _, e := range httpErrors {
		out = append(out, e.err)
	}
	for _, e := range wsReasons {
		out = append(out, e.err)
	}
	return out
}

// TestLeakWithBots plays hands at a full 6-seat table with 3 bots, 3 people
// and a fourth person waiting for a bot's seat. Every JSON any of them gets
// may hold only their own cards, the board and the cards the engine showed.
func TestLeakWithBots(t *testing.T) {
	rules := fastRules()
	rules.BotThinkMin, rules.BotThinkMax = time.Millisecond, 2*time.Millisecond
	reg := table.NewRegistry(tabletest.NewMemStore(), rules, table.CryptoShuffle, discard)
	t.Cleanup(func() { reg.Shutdown(context.Background()) })
	code, err := reg.Create(t.Context(), "host", table.CreateConfig{Name: "Mesa", SmallBlind: 25, BigBlind: 50, Seats: 6, Bots: 3, BotLevel: bot.Medium})
	if err != nil {
		t.Fatal(err)
	}
	tbl, _ := reg.Get(t.Context(), code)
	guests := []account.GuestID{"p0", "p1", "p2", "w"}
	for i, g := range guests {
		seat, err := tbl.Sit(t.Context(), g, fmt.Sprintf("P%d", i))
		if err != nil || (g == "w") != (seat == -1) {
			t.Fatalf("%s: seat %d, err %v", g, seat, err)
		}
	}
	conns := make([]<-chan table.Outbound, len(guests))
	for i, g := range guests {
		if conns[i], _, err = tbl.Connect(t.Context(), g); err != nil {
			t.Fatalf("connect %s: %v", g, err)
		}
	}
	deadline := time.Now().Add(20 * time.Second)
	sawWaiting, sawBotSeat := false, false
	var hand int64
	for hand < 4 {
		if time.Now().After(deadline) {
			t.Fatalf("stuck at hand %d", hand)
		}
		time.Sleep(3 * time.Millisecond)
		for i, ch := range conns {
			for len(ch) > 0 {
				v, ok := (<-ch).(table.TableView)
				if !ok {
					continue
				}
				b, _ := json.Marshal(outboundMessage(v))
				js := string(b)
				checkOnlyVisibleCards(t, guests[i], v, js)
				sawWaiting = sawWaiting || (v.You.Status == table.StatusWaiting && strings.Contains(js, `"waitingCount":1`))
				sawBotSeat = sawBotSeat || (strings.Contains(js, `"bot":{"level":"medium"}`) && strings.Contains(js, `"isBot":true`) && strings.Contains(js, `"joiningNextHand":`))
				hand = max(hand, v.Table.HandSeq)
				if l := v.You.Legal; l != nil {
					_ = tbl.Do(context.Background(), guests[i], table.PlayerAction{ActionSeq: v.StateSeq, Action: checkOrCall(toLegal(l))})
				}
			}
		}
	}
	if !sawWaiting || !sawBotSeat {
		t.Fatalf("fields not seen: waiting %v, bot seat %v", sawWaiting, sawBotSeat)
	}
}

func toLegal(l *poker.LegalActions) poker.LegalActions { return *l }

// checkOnlyVisibleCards fails if js holds a card that is not the recipient's,
// on the board or shown by the engine.
func checkOnlyVisibleCards(t *testing.T, g account.GuestID, v table.TableView, js string) {
	t.Helper()
	visible := map[card.Card]bool{}
	for _, c := range v.You.HoleCards {
		visible[c] = true
	}
	if v.Hand != nil {
		for _, c := range v.Hand.Board {
			visible[c] = true
		}
		if v.Hand.Result != nil {
			for _, s := range v.Hand.Result.Shown {
				for _, c := range s.HoleCards {
					visible[c] = true
				}
			}
		}
	}
	for _, c := range card.NewOrderedDeck() {
		if !visible[c] && containsCard(js, c) {
			t.Fatalf("message to %s (status %s, phase %s) leaks %s:\n%s", g, v.You.Status, v.Table.Phase, c, js)
		}
	}
}
