package table

import (
	"errors"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"

	"github.com/mathsant/pokerbagres-web/internal/account"
	"github.com/mathsant/pokerbagres-web/internal/bot"
	"github.com/mathsant/pokerbagres-web/internal/poker"
)

// hostDo runs a command as the host (guest 0) on a sync table, with the
// current actionSeq.
func hostDo(tbl *Table, c Command) error { return tbl.do(guest(0), c) }

func addBot(t *testing.T, tbl *Table, seat int, level bot.Level) *Player {
	t.Helper()
	if err := hostDo(tbl, AddBot{ActionSeq: tbl.stateSeq, Seat: seat, Level: level}); err != nil {
		t.Fatalf("AddBot(%d): %v", seat, err)
	}
	p := tbl.seats[seat]
	if p == nil || p.Bot == nil {
		t.Fatalf("seat %d has no bot", seat)
	}
	return p
}

// finishHand plays the running hand to its end, everyone checking or calling.
func finishHand(t *testing.T, tbl *Table) {
	t.Helper()
	for tbl.hand != nil && !tbl.hand.Finished() {
		l, _ := tbl.hand.Legal()
		act(t, tbl, callDown(0, l))
	}
}

func ledgerOf(tbl *Table, g account.GuestID, kind EntryKind) []LedgerEntry {
	var out []LedgerEntry
	for _, e := range tbl.ledger {
		if e.Guest == g && e.Kind == kind {
			out = append(out, e)
		}
	}
	return out
}

func TestAddBot(t *testing.T) {
	tbl, store := syncTable(t, 4, StatusActive)
	saves := store.savesCount()
	b := addBot(t, tbl, 2, bot.Hard)
	if !strings.HasPrefix(string(b.Guest), "bot:") || b.Bot.Level != bot.Hard || b.Status != StatusActive || b.Stack != 5000 {
		t.Fatalf("bot = %+v", b)
	}
	buys := ledgerOf(tbl, b.Guest, BuyIn)
	if len(buys) != 1 || buys[0].Amount != 5000 || b.SatSeq != buys[0].Seq {
		t.Fatalf("buy-ins %+v, SatSeq %d", buys, b.SatSeq)
	}
	if store.savesCount() == saves {
		t.Fatal("adding a bot was not saved")
	}
	if tbl.phase != PhasePlaying {
		t.Fatalf("person and bot: phase = %s, want a hand", tbl.phase)
	}

	tests := []struct {
		name string
		c    Command
		err  error
	}{
		{"seat taken", AddBot{Seat: 2, Level: bot.Easy}, ErrInvalidSeat},
		{"seat outside the table", AddBot{Seat: 4, Level: bot.Easy}, ErrInvalidSeat},
		{"negative seat", AddBot{Seat: -1, Level: bot.Easy}, ErrInvalidSeat},
		{"invalid level", AddBot{Seat: 3, Level: "expert"}, bot.ErrInvalidLevel},
	}
	for _, tt := range tests {
		seq := tbl.stateSeq
		c := withSeq(tt.c, seq)
		if err := hostDo(tbl, c); !errors.Is(err, tt.err) {
			t.Fatalf("%s: err = %v, want %v", tt.name, err, tt.err)
		}
		if tbl.stateSeq != seq {
			t.Fatalf("%s: state changed", tt.name)
		}
	}
}

func withSeq(c Command, seq int64) Command {
	switch c := c.(type) {
	case AddBot:
		c.ActionSeq = seq
		return c
	case SetBotLevel:
		c.ActionSeq = seq
		return c
	case RemoveBot:
		c.ActionSeq = seq
		return c
	case KeepBot:
		c.ActionSeq = seq
		return c
	}
	return c
}

func TestBotCommandsOnlyForTheHost(t *testing.T) {
	tbl, _ := syncTable(t, 4, StatusActive, StatusActive)
	addBot(t, tbl, 2, bot.Easy)
	for _, c := range []Command{
		AddBot{Seat: 3, Level: bot.Easy},
		SetBotLevel{Seat: 2, Level: bot.Hard},
		RemoveBot{Seat: 2},
		KeepBot{Seat: 2},
	} {
		seq := tbl.stateSeq
		if err := tbl.do(guest(1), withSeq(c, seq)); !errors.Is(err, ErrNotHost) {
			t.Fatalf("%T by a guest: err = %v, want ErrNotHost", c, err)
		}
		if tbl.stateSeq != seq {
			t.Fatalf("%T by a guest changed the state", c)
		}
	}
}

func TestBotAddedDuringHandPlaysTheNext(t *testing.T) {
	tbl, _ := syncTable(t, 4, StatusActive, StatusActive)
	tbl.maybeStartHand()
	b := addBot(t, tbl, 3, bot.Medium)
	if tbl.dealt[3] {
		t.Fatal("bot added during the hand was dealt into it")
	}
	if v := tbl.buildView(guest(0)); !v.Seats[3].JoiningNextHand {
		t.Fatal("bot added during the hand is not marked as joining the next")
	}
	finishHand(t, tbl)
	tbl.endPause(tbl.handSeq)
	if !tbl.dealt[3] || !b.Played {
		t.Fatalf("bot not dealt into the next hand (dealt %v, played %v)", tbl.dealt, b.Played)
	}
}

func TestSetBotLevel(t *testing.T) {
	tbl, store := syncTable(t, 4, StatusActive)
	b := addBot(t, tbl, 1, bot.Medium) // the hand starts: person and bot
	if tbl.phase != PhasePlaying {
		t.Fatal("no hand")
	}
	for _, lv := range []bot.Level{bot.Hard, bot.Easy} { // the last one wins
		if err := hostDo(tbl, SetBotLevel{ActionSeq: tbl.stateSeq, Seat: 1, Level: lv}); err != nil {
			t.Fatal(err)
		}
	}
	if b.Bot.Level != bot.Medium {
		t.Fatalf("level changed during the hand to %s", b.Bot.Level)
	}
	if got := store.lastSave().Players; got[len(got)-1].BotLevel != bot.Easy {
		t.Fatalf("saved level = %s, want the one after the hand", got[len(got)-1].BotLevel)
	}
	finishHand(t, tbl)
	if b.Bot.Level != bot.Easy {
		t.Fatalf("level after the hand = %s, want easy", b.Bot.Level)
	}

	// Between hands the change is immediate.
	if err := hostDo(tbl, SetBotLevel{ActionSeq: tbl.stateSeq, Seat: 1, Level: bot.Hard}); err != nil {
		t.Fatal(err)
	}
	if b.Bot.Level != bot.Hard {
		t.Fatalf("level between hands = %s", b.Bot.Level)
	}
	for _, tt := range []struct {
		c   Command
		err error
	}{
		{SetBotLevel{Seat: 0, Level: bot.Easy}, ErrInvalidSeat}, // a person
		{SetBotLevel{Seat: 2, Level: bot.Easy}, ErrInvalidSeat}, // empty
		{SetBotLevel{Seat: 1, Level: "x"}, bot.ErrInvalidLevel},
	} {
		if err := hostDo(tbl, withSeq(tt.c, tbl.stateSeq)); !errors.Is(err, tt.err) {
			t.Fatalf("%+v: err = %v, want %v", tt.c, err, tt.err)
		}
	}
}

func TestRemoveBotDuringHand(t *testing.T) {
	tbl, store := syncTable(t, 4, StatusActive, StatusActive)
	b := addBot(t, tbl, 2, bot.Medium) // starts a hand with the bot in it
	if !tbl.dealt[2] {
		t.Fatal("bot not in the hand")
	}
	if err := hostDo(tbl, RemoveBot{ActionSeq: tbl.stateSeq, Seat: 2}); err != nil {
		t.Fatal(err)
	}
	if err := hostDo(tbl, RemoveBot{ActionSeq: tbl.stateSeq, Seat: 2}); !errors.Is(err, ErrNotAllowedNow) {
		t.Fatalf("second removal: %v", err)
	}
	if tbl.seats[2] != b || !tbl.buildView(guest(0)).Seats[2].LeavingAfterHand {
		t.Fatal("bot left during the hand, want it to play it out")
	}
	if !store.lastSave().Players[2].ExitAfterHand {
		t.Fatal("removal not saved")
	}
	// Undo, then remove again.
	if err := hostDo(tbl, KeepBot{ActionSeq: tbl.stateSeq, Seat: 2}); err != nil {
		t.Fatal(err)
	}
	if err := hostDo(tbl, KeepBot{ActionSeq: tbl.stateSeq, Seat: 2}); !errors.Is(err, ErrNotAllowedNow) {
		t.Fatalf("keep with nothing to undo: %v", err)
	}
	if err := hostDo(tbl, RemoveBot{ActionSeq: tbl.stateSeq, Seat: 2}); err != nil {
		t.Fatal(err)
	}
	// The bot is never folded on purpose: it keeps acting until the end.
	hand := tbl.hand
	finishHand(t, tbl)
	if folded(hand, 2) {
		t.Fatal("removed bot folded")
	}
	if tbl.seats[2] != nil || b.Status != StatusLeft || b.Seat != -1 {
		t.Fatalf("bot after the hand: seat %v, %+v", tbl.seats[2], b)
	}
	if outs := ledgerOf(tbl, b.Guest, CashOut); len(outs) != 1 {
		t.Fatalf("cash-outs = %+v", outs)
	}
}

func folded(h *poker.Hand, seat int) bool {
	for _, r := range h.View(poker.Spectator).History {
		if r.Seat == seat && r.Type == poker.Fold {
			return true
		}
	}
	return false
}

func TestRemoveBotBetweenHands(t *testing.T) {
	tbl, _ := syncTable(t, 4, StatusSittingOut) // no hand will start
	b := addBot(t, tbl, 1, bot.Easy)
	if err := hostDo(tbl, RemoveBot{ActionSeq: tbl.stateSeq, Seat: 1}); err != nil {
		t.Fatal(err)
	}
	if tbl.seats[1] != nil || b.Status != StatusLeft {
		t.Fatal("bot not removed at once between hands")
	}
	addBot(t, tbl, 2, bot.Easy)
	if err := hostDo(tbl, RemovePlayer{ActionSeq: tbl.stateSeq, Seat: 2}); !errors.Is(err, ErrInvalidSeat) {
		t.Fatalf("RemovePlayer on a bot: %v, want ErrInvalidSeat", err)
	}
	for _, c := range []Command{RemoveBot{Seat: 1}, RemoveBot{Seat: 0}, KeepBot{Seat: 0}} {
		if err := hostDo(tbl, withSeq(c, tbl.stateSeq)); !errors.Is(err, ErrInvalidSeat) {
			t.Fatalf("%+v: err = %v, want ErrInvalidSeat", c, err)
		}
	}
}

func TestBotNamesAreUnique(t *testing.T) {
	for seed := range uint64(30) {
		tbl, _ := syncTable(t, 6, StatusSittingOut)
		tbl.botRand = rand.New(rand.NewPCG(seed, 1))
		tbl.seats[0].Nickname, tbl.seats[0].NicknameKey = "Traíra", "traira" // a person with a fish name
		keys := map[string]bool{"traira": true}
		for s := 1; s < 6; s++ {
			b := addBot(t, tbl, s, bot.Easy)
			if keys[b.NicknameKey] {
				t.Fatalf("seed %d: name %q repeats", seed, b.Nickname)
			}
			if !slices.Contains(tbl.rules.BotNames, b.Nickname) {
				t.Fatalf("seed %d: name %q is not in the list", seed, b.Nickname)
			}
			keys[b.NicknameKey] = true
		}
	}
}

func TestPersonCannotTakeABotName(t *testing.T) {
	tbl, _ := syncTable(t, 3, StatusSittingOut)
	b := addBot(t, tbl, 1, bot.Easy)
	if _, err := tbl.sit(guest(5), strings.ToUpper(b.Nickname)); !errors.Is(err, ErrNicknameTaken) {
		t.Fatalf("person with the bot's name %q: err = %v", b.Nickname, err)
	}
}

func TestBustedBotBuysInAgain(t *testing.T) {
	// Heads-up, dealer seat 0: cards go to seat 1 first. The person (seat 0)
	// has aces, the bot (seat 1) seven-two, and the board helps nobody.
	tbl, _ := syncTable(t, 2, StatusActive, StatusActive)
	tbl.shuffle = deckFrom(t, "7c", "As", "2d", "Ah", "5h", "Kd", "Qh", "9s", "6c", "4c", "8d", "3h")
	b := makeBot(t, tbl, 1, bot.Medium)
	b.SatSeq = 2
	tbl.maybeStartHand()
	for !tbl.hand.Finished() {
		l, _ := tbl.hand.Legal()
		if slices.Contains(l.Types, poker.AllIn) {
			act(t, tbl, poker.Action{Type: poker.AllIn})
			continue
		}
		act(t, tbl, callDown(0, l))
	}
	if r, _ := tbl.hand.Result(); r.FinalStacks[1] != 0 {
		t.Fatalf("final stacks %v: the bot should have lost everything", r.FinalStacks)
	}
	if b.Status != StatusActive || b.Stack != 5000 {
		t.Fatalf("busted bot: status %s stack %d, want active with a new 5000", b.Status, b.Stack)
	}
	if buys := ledgerOf(tbl, b.Guest, BuyIn); len(buys) != 2 || buys[1].Amount != 5000 {
		t.Fatalf("bot buy-ins = %+v, want the first and a new one", buys)
	}
	if b.SatSeq != 2 {
		t.Fatalf("SatSeq changed to %d", b.SatSeq)
	}
	if err := checkConservation([]int64{tbl.seats[0].Stack, b.Stack}, 0, tbl.ledger); err != nil {
		t.Fatal(err)
	}
}
