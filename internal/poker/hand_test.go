package poker

import (
	"errors"
	"slices"
	"testing"

	"github.com/mathsant/pokerbagres-web/internal/poker/card"
)

func validConfig() HandConfig {
	return HandConfig{
		Stacks:     []int64{1000, 1000, 1000},
		Dealer:     0,
		SmallBlind: 25,
		BigBlind:   50,
		Deck:       card.NewOrderedDeck(),
	}
}

func TestNewHandRejectsInvalidConfig(t *testing.T) {
	repeated := card.NewOrderedDeck()
	repeated[51] = repeated[0]
	badCard := card.NewOrderedDeck()
	badCard[3] = card.Card{Rank: 1, Suit: card.Spades}

	tests := []struct {
		name   string
		change func(*HandConfig)
		want   error
	}{
		{"one player", func(c *HandConfig) { c.Stacks = []int64{1000, 0, 0} }, ErrPlayerCount},
		{"ten players", func(c *HandConfig) { c.Stacks = slices.Repeat([]int64{100}, 10) }, ErrPlayerCount},
		{"ten seats", func(c *HandConfig) { c.Stacks = []int64{100, 100, 0, 0, 0, 0, 0, 0, 0, 0} }, ErrPlayerCount},
		{"negative stack", func(c *HandConfig) { c.Stacks = []int64{100, -1, 100} }, ErrInvalidStack},
		{"dealer on empty seat", func(c *HandConfig) { c.Stacks = []int64{100, 0, 100}; c.Dealer = 1 }, ErrInvalidDealer},
		{"dealer out of range", func(c *HandConfig) { c.Dealer = 3 }, ErrInvalidDealer},
		{"negative dealer", func(c *HandConfig) { c.Dealer = -1 }, ErrInvalidDealer},
		{"zero small blind", func(c *HandConfig) { c.SmallBlind = 0 }, ErrInvalidBlinds},
		{"small above big", func(c *HandConfig) { c.SmallBlind = 60 }, ErrInvalidBlinds},
		{"51 cards", func(c *HandConfig) { c.Deck = c.Deck[:51] }, ErrInvalidDeck},
		{"repeated card", func(c *HandConfig) { c.Deck = repeated }, ErrInvalidDeck},
		{"invalid card", func(c *HandConfig) { c.Deck = badCard }, ErrInvalidDeck},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := validConfig()
			tt.change(&cfg)
			h, err := NewHand(cfg)
			if !errors.Is(err, tt.want) {
				t.Fatalf("err = %v, want %v", err, tt.want)
			}
			if h != nil {
				t.Fatal("hand returned with error")
			}
		})
	}
	if _, err := NewHand(validConfig()); err != nil {
		t.Fatalf("valid config rejected: %v", err)
	}
}

func TestNewHandBlindsAndFirstToAct(t *testing.T) {
	tests := []struct {
		name        string
		stacks      []int64
		dealer      int
		sb, bb, act int
		sbPaid      int64
		bbPaid      int64
	}{
		{"three players", []int64{1000, 1000, 1000}, 0, 1, 2, 0, 25, 50},
		{"empty seats in between", []int64{1000, 0, 1000, 0, 0, 1000, 1000}, 2, 5, 6, 0, 25, 50},
		{"wraps around the table", []int64{1000, 1000, 0, 1000}, 3, 0, 1, 3, 25, 50},
		{"scenario 2: heads-up dealer posts small and acts first", []int64{1000, 1000}, 0, 0, 1, 0, 25, 50},
		{"heads-up with gap", []int64{0, 1000, 0, 1000}, 3, 3, 1, 3, 25, 50},
		{"scenario 11: short big blind goes all-in", []int64{1000, 1000, 30}, 0, 1, 2, 0, 25, 30},
		{"short small blind goes all-in", []int64{1000, 10, 1000}, 0, 1, 2, 0, 10, 50},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h, err := NewHand(HandConfig{Stacks: tt.stacks, Dealer: tt.dealer, SmallBlind: 25, BigBlind: 50, Deck: card.NewOrderedDeck()})
			if err != nil {
				t.Fatal(err)
			}
			if h.smallBlindSeat != tt.sb || h.bigBlindSeat != tt.bb {
				t.Errorf("blinds at %d/%d, want %d/%d", h.smallBlindSeat, h.bigBlindSeat, tt.sb, tt.bb)
			}
			if got := h.players[tt.sb].streetBet; got != tt.sbPaid {
				t.Errorf("small blind paid %d, want %d", got, tt.sbPaid)
			}
			if got := h.players[tt.bb].streetBet; got != tt.bbPaid {
				t.Errorf("big blind paid %d, want %d", got, tt.bbPaid)
			}
			if h.currentBet != 50 {
				t.Errorf("amount to call = %d, want the full big blind 50", h.currentBet)
			}
			if h.toAct != tt.act {
				t.Errorf("first to act = %d, want %d", h.toAct, tt.act)
			}
			if h.street != Preflop {
				t.Errorf("street = %v, want preflop", h.street)
			}
			for _, s := range []int{tt.sb, tt.bb} {
				p := h.players[s]
				if p.stack == 0 != p.allIn {
					t.Errorf("seat %d stack %d allIn %v", s, p.stack, p.allIn)
				}
			}
		})
	}
}

func TestNewHandDealsInOrder(t *testing.T) {
	stacks := []int64{1000, 0, 1000, 1000}
	deck := deckFor(stacks, 2, map[int]string{3: "As Ad", 0: "Ks Kd", 2: "Qs Qd"}, "")
	h, err := NewHand(HandConfig{Stacks: stacks, Dealer: 2, SmallBlind: 25, BigBlind: 50, Deck: deck})
	if err != nil {
		t.Fatal(err)
	}
	for seat, want := range map[int]string{3: "As Ad", 0: "Ks Kd", 2: "Qs Qd"} {
		if !slices.Equal(h.players[seat].holeCards, mustCards(want)) {
			t.Errorf("seat %d got %v, want %v", seat, h.players[seat].holeCards, want)
		}
	}
	if h.players[1] != nil {
		t.Error("empty seat has a player")
	}
	if len(h.board) != 0 {
		t.Errorf("board before flop: %v", h.board)
	}
}

func TestNewHandDoesNotKeepCallerDeck(t *testing.T) {
	cfg := validConfig()
	h, err := NewHand(cfg)
	if err != nil {
		t.Fatal(err)
	}
	first := h.players[1].holeCards[0]
	cfg.Deck[0] = card.Card{Rank: card.Two, Suit: card.Clubs}
	cfg.Stacks[1] = 5
	if h.players[1].holeCards[0] != first || h.players[1].stack != 975 {
		t.Error("hand shares memory with the caller's config")
	}
}

func TestNewHandHistoryStartsWithBlinds(t *testing.T) {
	h, err := NewHand(validConfig())
	if err != nil {
		t.Fatal(err)
	}
	want := []ActionRecord{
		{Seat: 1, Street: Preflop, Type: PostSmallBlind, Amount: 25},
		{Seat: 2, Street: Preflop, Type: PostBigBlind, Amount: 50},
	}
	if !slices.Equal(h.history, want) {
		t.Errorf("history = %v, want %v", h.history, want)
	}
}
