package poker

import (
	"errors"

	"github.com/mathsant/pokerbagres-web/internal/poker/card"
)

// Errors returned by NewHand.
var (
	ErrPlayerCount   = errors.New("poker: a hand needs 2 to 9 players with chips in at most 9 seats")
	ErrInvalidStack  = errors.New("poker: stack must not be negative")
	ErrInvalidDealer = errors.New("poker: dealer must be a seat with a player with chips")
	ErrInvalidBlinds = errors.New("poker: blinds must be positive with small blind <= big blind")
	ErrInvalidDeck   = errors.New("poker: deck must have the 52 distinct cards")
)

const maxSeats = 9

// Street is the phase of a hand.
type Street uint8

const (
	Preflop Street = iota
	Flop
	Turn
	River
	Finished
)

var streetNames = [...]string{"preflop", "flop", "turn", "river", "finished"}

func (s Street) String() string {
	if int(s) < len(streetNames) {
		return streetNames[s]
	}
	return "unknown"
}

// HandConfig is everything needed to start a hand.
type HandConfig struct {
	// Stacks has one entry per seat; 0 means the seat is empty or out of chips.
	Stacks     []int64
	Dealer     int
	SmallBlind int64
	BigBlind   int64
	// Deck is used from index 0. The hand keeps its own copy.
	Deck card.Deck
}

type player struct {
	seat             int
	stack            int64
	holeCards        []card.Card
	streetBet        int64
	totalContributed int64
	folded           bool
	allIn            bool
	hasActed         bool // acted since the last full raise
	lastAction       ActionType
}

// Hand is one hand in progress. It is not safe for concurrent use: a single
// owner (the table goroutine) drives it.
type Hand struct {
	players        []*player // by seat; nil for empty seats
	order          []int     // seats in the hand, starting left of the dealer
	dealer         int
	smallBlindSeat int
	bigBlindSeat   int
	smallBlind     int64
	bigBlind       int64

	deck card.Deck
	next int // index of the next card to draw

	street        Street
	board         []card.Card
	toAct         int // -1 when no one acts
	lastActor     int // where the search for the next actor starts
	currentBet    int64
	lastRaiseSize int64
	cardsExposed  bool // hole cards of players still in the hand are public
	history       []ActionRecord
	refund        *Refund
	result        *HandResult
}

// NewHand validates cfg, posts the blinds and deals two cards to each player.
func NewHand(cfg HandConfig) (*Hand, error) {
	if err := validate(cfg); err != nil {
		return nil, err
	}
	h := &Hand{
		players:       make([]*player, len(cfg.Stacks)),
		dealer:        cfg.Dealer,
		smallBlind:    cfg.SmallBlind,
		bigBlind:      cfg.BigBlind,
		deck:          append(card.Deck(nil), cfg.Deck...),
		street:        Preflop,
		currentBet:    cfg.BigBlind,
		lastRaiseSize: cfg.BigBlind,
	}
	n := len(cfg.Stacks)
	for k := 1; k <= n; k++ {
		seat := (cfg.Dealer + k) % n
		if cfg.Stacks[seat] > 0 {
			h.players[seat] = &player{seat: seat, stack: cfg.Stacks[seat]}
			h.order = append(h.order, seat)
		}
	}
	if len(h.order) == 2 {
		h.smallBlindSeat, h.bigBlindSeat = cfg.Dealer, h.order[0]
	} else {
		h.smallBlindSeat, h.bigBlindSeat = h.order[0], h.order[1]
	}
	h.post(h.smallBlindSeat, cfg.SmallBlind, PostSmallBlind)
	h.post(h.bigBlindSeat, cfg.BigBlind, PostBigBlind)

	for range 2 {
		for _, seat := range h.order {
			h.players[seat].holeCards = append(h.players[seat].holeCards, h.draw())
		}
	}
	h.lastActor = h.bigBlindSeat
	h.progress()
	return h, nil
}

func validate(cfg HandConfig) error {
	if len(cfg.Stacks) > maxSeats {
		return ErrPlayerCount
	}
	withChips := 0
	for _, s := range cfg.Stacks {
		if s < 0 {
			return ErrInvalidStack
		}
		if s > 0 {
			withChips++
		}
	}
	if withChips < 2 {
		return ErrPlayerCount
	}
	if cfg.Dealer < 0 || cfg.Dealer >= len(cfg.Stacks) || cfg.Stacks[cfg.Dealer] == 0 {
		return ErrInvalidDealer
	}
	if cfg.SmallBlind <= 0 || cfg.SmallBlind > cfg.BigBlind {
		return ErrInvalidBlinds
	}
	if len(cfg.Deck) != 52 {
		return ErrInvalidDeck
	}
	seen := map[card.Card]bool{}
	for _, c := range cfg.Deck {
		if c.Rank < card.Two || c.Rank > card.Ace || c.Suit > card.Clubs || seen[c] {
			return ErrInvalidDeck
		}
		seen[c] = true
	}
	return nil
}

// post takes a blind, or everything the player has if it is short.
func (h *Hand) post(seat int, amount int64, t ActionType) {
	p := h.players[seat]
	h.pay(p, min(amount, p.stack))
	p.lastAction = t
	h.history = append(h.history, ActionRecord{Seat: seat, Street: Preflop, Type: t, Amount: p.streetBet})
}

// pay moves chips from the stack to the current bet.
func (h *Hand) pay(p *player, amount int64) {
	p.stack -= amount
	p.streetBet += amount
	p.totalContributed += amount
	if p.stack == 0 {
		p.allIn = true
	}
}

func (h *Hand) draw() card.Card {
	c := h.deck[h.next]
	h.next++
	return c
}

// Street returns the current phase of the hand.
func (h *Hand) Street() Street { return h.street }

// Finished reports whether the hand is over and settled.
func (h *Hand) Finished() bool { return h.street == Finished }
