package table

import (
	"slices"
	"strings"
	"testing"

	"github.com/mathsant/pokerbagres-web/internal/account"
	"github.com/mathsant/pokerbagres-web/internal/bot"
	"github.com/mathsant/pokerbagres-web/internal/poker"
	"github.com/mathsant/pokerbagres-web/internal/poker/card"
)

// policy picks the action for the player to act.
type policy func(step int, l poker.LegalActions) poker.Action

func callDown(_ int, l poker.LegalActions) poker.Action {
	if slices.Contains(l.Types, poker.Check) {
		return poker.Action{Type: poker.Check}
	}
	return poker.Action{Type: poker.Call}
}

func everyoneFolds(_ int, _ poker.LegalActions) poker.Action {
	return poker.Action{Type: poker.Fold}
}

// shoveThenCallThenFold: the first player goes all-in, the second calls with
// everything, the others fold, and the board runs out with cards exposed.
func shoveThenCallThenFold(step int, l poker.LegalActions) poker.Action {
	switch step {
	case 0:
		return poker.Action{Type: poker.AllIn}
	case 1:
		if slices.Contains(l.Types, poker.AllIn) {
			return poker.Action{Type: poker.AllIn}
		}
		return poker.Action{Type: poker.Call}
	}
	return poker.Action{Type: poker.Fold}
}

// foldSome: two early players fold, the rest call down to the showdown.
func foldSome(step int, l poker.LegalActions) poker.Action {
	if step < 2 {
		return poker.Action{Type: poker.Fold}
	}
	return callDown(step, l)
}

func TestViewNeverLeaksCards(t *testing.T) {
	tests := []struct {
		name   string
		policy policy
	}{
		{"showdown", callDown},
		{"showdown with folds", foldSome},
		{"everyone folds", everyoneFolds},
		{"all-in with board to come", shoveThenCallThenFold},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tbl, _ := syncTable(t, 6, actives(6)...)
			tbl.maybeStartHand()
			if tbl.hand == nil {
				t.Fatal("hand did not start")
			}
			dealt := holeCards(tbl.hand)
			if len(dealt) != 6 {
				t.Fatalf("dealt to %d seats", len(dealt))
			}
			checkAllViews(t, tbl, dealt)
			for step := 0; !tbl.hand.Finished(); step++ {
				l, _ := tbl.hand.Legal()
				act(t, tbl, tt.policy(step, l))
				checkAllViews(t, tbl, dealt)
			}
			if tbl.phase != PhaseShowdownPause {
				t.Fatalf("phase = %s after the hand", tbl.phase)
			}
		})
	}
}

// checkAllViews checks the view of every seated player: no hidden card of
// another player, never the cards of who folded, legal only on the turn.
func checkAllViews(t *testing.T, tbl *Table, dealt map[int][]card.Card) {
	t.Helper()
	public := map[card.Card]bool{}
	for _, c := range viewCards(spectatorView(tbl)) {
		public[c] = true
	}
	folded := map[int]bool{}
	for _, r := range tbl.hand.View(poker.Spectator).History {
		if r.Type == poker.Fold {
			folded[r.Seat] = true
		}
	}
	toAct := tbl.hand.View(poker.Spectator).ToAct
	for seat, p := range tbl.seats {
		if p == nil {
			continue
		}
		v := tbl.buildView(p.Guest)
		for _, c := range viewCards(v) {
			if public[c] || slices.Contains(dealt[seat], c) {
				continue
			}
			t.Fatalf("seat %d sees hidden card %s (street %s)", seat, c, tbl.hand.Street())
		}
		for other := range folded {
			if other == seat {
				continue
			}
			for _, c := range dealt[other] {
				if slices.Contains(viewCards(v), c) {
					t.Fatalf("seat %d sees card %s of folded seat %d", seat, c, other)
				}
			}
		}
		if (v.You.Legal != nil) != (seat == toAct) {
			t.Fatalf("seat %d: legal present = %v, toAct = %d", seat, v.You.Legal != nil, toAct)
		}
		if len(v.Seats) != tbl.seatCount {
			t.Fatalf("seats has %d entries, want %d", len(v.Seats), tbl.seatCount)
		}
	}
}

// spectatorView is the view of someone with no seat in the hand.
func spectatorView(tbl *Table) TableView {
	return tbl.buildView("nobody")
}

func TestViewOutsideTheHand(t *testing.T) {
	// seat 0..3 active, 4 sitting out, 5 empty.
	tbl, _ := syncTable(t, 6, StatusActive, StatusActive, StatusActive, StatusActive, StatusSittingOut)
	tbl.maybeStartHand()
	dealt := holeCards(tbl.hand)
	if _, ok := dealt[4]; ok {
		t.Fatal("sitting out player was dealt")
	}
	v := tbl.buildView(guest(4))
	if v.You.HoleCards != nil || v.You.Legal != nil || v.You.BestHand != nil {
		t.Fatalf("sitting out player has private data: %+v", v.You)
	}
	if v.You.Seat != 4 || v.You.Status != StatusSittingOut {
		t.Fatalf("you = %+v", v.You)
	}
	for _, c := range viewCards(v) {
		for _, cards := range dealt {
			if slices.Contains(cards, c) {
				t.Fatalf("sitting out player sees %s", c)
			}
		}
	}
	if v.Seats[5] != nil {
		t.Fatalf("empty seat = %+v, want nil", v.Seats[5])
	}
	if v.Seats[4] == nil || v.Seats[4].InHand {
		t.Fatalf("sitting out seat = %+v", v.Seats[4])
	}
	if v.Clock == nil || v.Clock.Seat != v.Hand.ToAct || v.Clock.TurnRemaining <= 0 {
		t.Fatalf("clock = %+v", v.Clock)
	}
	if len(v.Scoreboard) != 5 {
		t.Fatalf("scoreboard has %d rows", len(v.Scoreboard))
	}
}

func TestViewBusted(t *testing.T) {
	tbl, _ := syncTable(t, 3, StatusActive, StatusActive, StatusBusted)
	tbl.maybeStartHand()
	v := tbl.buildView(guest(2))
	if v.You.HoleCards != nil || v.You.Status != StatusBusted {
		t.Fatalf("busted you = %+v", v.You)
	}
	if v.Table.Phase != PhasePlaying {
		t.Fatalf("phase = %s", v.Table.Phase)
	}
}

func TestViewWaiting(t *testing.T) {
	tbl, _ := syncTable(t, 4, StatusActive)
	tbl.maybeStartHand()
	v := tbl.buildView(guest(0))
	if v.Table.Phase != PhaseWaiting || v.Hand != nil || v.Clock != nil {
		t.Fatalf("waiting view: phase %s, hand %v, clock %v", v.Table.Phase, v.Hand, v.Clock)
	}
	if !v.You.IsHost {
		t.Fatal("guest 0 is the host")
	}
}

// A table with bots and a person waiting for a bot's seat: no view, the
// waiting person's included, carries a hidden card, and bot cards stay hidden
// until the engine shows them.
func TestViewWithBotsNeverLeaksCards(t *testing.T) {
	for _, tt := range []struct {
		name   string
		policy policy
	}{{"showdown", callDown}, {"showdown with folds", foldSome}, {"all-in", shoveThenCallThenFold}} {
		t.Run(tt.name, func(t *testing.T) {
			tbl, _ := syncTable(t, 6, actives(6)...)
			for _, s := range []int{1, 3, 5} {
				makeBot(t, tbl, s, bot.Medium)
			}
			w := addWaiting(tbl, "waiting", "Wil")
			tbl.maybeStartHand()
			dealt := holeCards(tbl.hand)
			check := func() {
				checkAllViews(t, tbl, dealt)
				public := map[card.Card]bool{}
				for _, c := range viewCards(spectatorView(tbl)) {
					public[c] = true
				}
				for _, c := range viewCards(tbl.buildView(w.Guest)) {
					if !public[c] {
						t.Fatalf("waiting person sees hidden card %s", c)
					}
				}
			}
			check()
			for step := 0; !tbl.hand.Finished(); step++ {
				l, _ := tbl.hand.Legal()
				act(t, tbl, tt.policy(step, l))
				check()
			}
		})
	}
}

func TestViewBotSeats(t *testing.T) {
	tbl, _ := syncTable(t, 6, StatusActive, StatusActive, StatusActive)
	b := makeBot(t, tbl, 1, bot.Medium)
	tbl.maybeStartHand()

	// Changes asked during the hand: the view keeps the level of the hand.
	b.Bot.nextLevel = bot.Hard
	b.exitAfterHand = true
	// A bot seated during the hand joins the next one.
	late := &Player{Guest: "bot:late", Nickname: "Piaba", NicknameKey: "piaba", Seat: 4, Stack: 5000, Status: StatusActive, Bot: &BotInfo{Level: bot.Easy}}
	tbl.players = append(tbl.players, late)
	tbl.seats[4] = late
	addWaiting(tbl, "w1", "Wil")

	v := tbl.buildView(guest(0))
	s1 := v.Seats[1]
	if s1.Bot == nil || s1.Bot.Level != bot.Medium || !s1.LeavingAfterHand || s1.Connected {
		t.Fatalf("bot seat = %+v (bot %+v)", s1, s1.Bot)
	}
	if s := v.Seats[0]; s.Bot != nil || s.JoiningNextHand {
		t.Fatalf("person seat = %+v", s)
	}
	if s := v.Seats[4]; !s.JoiningNextHand || s.InHand || s.Bot == nil || s.Bot.Level != bot.Easy {
		t.Fatalf("late bot seat = %+v", s)
	}
	if v.WaitingCount != 1 {
		t.Fatalf("waiting count = %d", v.WaitingCount)
	}

	w := tbl.buildView("w1")
	if w.You.Seat != -1 || w.You.Status != StatusWaiting || w.You.HoleCards != nil || w.You.Legal != nil {
		t.Fatalf("waiting you = %+v", w.You)
	}
}

// Whoever takes, during the pause, the seat of someone who played the hand
// sees none of their cards and none of their hand (spec 004, research E9).
func TestViewNewOwnerOfASeatNeverGetsItsCards(t *testing.T) {
	foldOut := func(t *testing.T, tbl *Table) {
		t.Helper()
		for !tbl.hand.Finished() {
			act(t, tbl, poker.Action{Type: poker.Fold})
		}
	}
	check := func(t *testing.T, tbl *Table, g account.GuestID, seat int, dealt map[int][]card.Card) {
		t.Helper()
		p := tbl.player(g)
		if p.Seat != seat || tbl.phase != PhaseShowdownPause {
			t.Fatalf("seat %d in phase %s, want seat %d in the pause", p.Seat, tbl.phase, seat)
		}
		v := tbl.buildView(g)
		if got := viewCards(v); len(got) != 0 {
			t.Fatalf("the new owner of seat %d sees %v; it held %v", seat, got, dealt[seat])
		}
		s := v.Seats[seat]
		if s.InHand || s.AllIn || s.LastAction != "" || s.Stack != p.Stack || v.You.HandNet != nil {
			t.Fatalf("the new owner carries the old hand: %+v", s)
		}
	}

	t.Run("bot that gave up its seat", func(t *testing.T) {
		tbl, _ := syncTable(t, 3, actives(3)...)
		makeBot(t, tbl, 1, bot.Easy)
		tbl.maybeStartHand()
		dealt := holeCards(tbl.hand)
		if _, err := tbl.sit(guest(7), "Caio"); err != nil {
			t.Fatal(err)
		}
		foldOut(t, tbl)
		check(t, tbl, guest(7), 1, dealt)
	})
	t.Run("person who left", func(t *testing.T) {
		tbl, _ := syncTable(t, 3, actives(3)...)
		tbl.maybeStartHand()
		dealt := holeCards(tbl.hand)
		foldOut(t, tbl)
		if err := tbl.doLeave(tbl.seats[2]); err != nil {
			t.Fatal(err)
		}
		if _, err := tbl.sit(guest(7), "Caio"); err != nil {
			t.Fatal(err)
		}
		check(t, tbl, guest(7), 2, dealt)
	})
}

func TestViewHandNet(t *testing.T) {
	tbl, _ := syncTable(t, 3, StatusActive, StatusActive, StatusSittingOut)
	tbl.maybeStartHand()
	if v := tbl.buildView(guest(0)); v.You.HandNet != nil {
		t.Fatalf("net %d while the hand runs", *v.You.HandNet)
	}
	l, _ := tbl.hand.Legal()
	loser := l.Seat
	act(t, tbl, poker.Action{Type: poker.Fold})
	for s, want := range map[int]int64{loser: -25, 1 - loser: 25} {
		v := tbl.buildView(guest(s))
		if v.You.HandNet == nil || *v.You.HandNet != want {
			t.Errorf("seat %d: net %v, want %d", s, v.You.HandNet, want)
		}
	}
	if v := tbl.buildView(guest(2)); v.You.HandNet != nil {
		t.Error("net for someone out of the hand")
	}
}

func TestViewPlayerID(t *testing.T) {
	tbl, _ := syncTable(t, 3, actives(2)...)
	v := tbl.buildView(guest(0))
	a, b := v.Seats[0].PlayerID, v.Seats[1].PlayerID
	if a == "" || a == b || strings.Contains(a, string(guest(0))) {
		t.Fatalf("ids %q and %q", a, b)
	}
	tbl.seats[2], tbl.seats[1] = tbl.seats[1], nil
	tbl.seats[2].Seat = 2
	if got := tbl.buildView(guest(0)).Seats[2].PlayerID; got != b {
		t.Fatalf("id changed with the seat: %q, was %q", got, b)
	}
	tbl.code = "OTHERTBL"
	if got := tbl.buildView(guest(0)).Seats[0].PlayerID; got == a {
		t.Fatal("the same id at another table")
	}
}

// A public table says so, and leaks no card either.
func TestViewPublicTable(t *testing.T) {
	tbl := syncPublicTable(t, 6, actives(4)...)
	tbl.maybeStartHand()
	for !tbl.hand.Finished() {
		dealt := holeCards(tbl.hand)
		for i := range 4 {
			v := tbl.buildView(guest(i))
			if !v.Table.Public {
				t.Fatal("view of a public table is not public")
			}
			if v.Hand.Result != nil {
				continue
			}
			for seat, cards := range dealt {
				if seat == v.You.Seat {
					continue
				}
				for _, c := range cards {
					if slices.Contains(viewCards(v), c) {
						t.Fatalf("guest %d sees %s of seat %d", i, c, seat)
					}
				}
			}
		}
		l, _ := tbl.hand.Legal()
		act(t, tbl, callDown(0, l))
	}
	private, _ := syncTable(t, 4, actives(2)...)
	if private.buildView(guest(0)).Table.Public {
		t.Fatal("private table shown as public")
	}
}
