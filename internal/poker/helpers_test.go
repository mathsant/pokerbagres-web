package poker

import (
	"math/rand/v2"
	"slices"
	"strings"
	"testing"

	"github.com/mathsant/pokerbagres-web/internal/poker/card"
)

// mustCards parses "Ks 7h Td" into cards and panics on bad input.
func mustCards(s string) []card.Card {
	var cards []card.Card
	for f := range strings.FieldsSeq(s) {
		c, err := card.Parse(f)
		if err != nil {
			panic("mustCards: " + f)
		}
		cards = append(cards, c)
	}
	return cards
}

// deckFor builds a full deck so that the given seats receive the given hole
// cards and the board comes out as given. Deal order: two passes of one card
// per player starting left of the dealer, then burn+3, burn+1, burn+1.
// Seats missing from holes, burns and missing board cards get the unused
// cards in NewOrderedDeck order.
func deckFor(stacks []int64, dealer int, holes map[int]string, board string) card.Deck {
	used := map[card.Card]bool{}
	mark := func(cs []card.Card) {
		for _, c := range cs {
			if used[c] {
				panic("deckFor: repeated card " + c.String())
			}
			used[c] = true
		}
	}
	holeCards := map[int][]card.Card{}
	for seat, s := range holes {
		holeCards[seat] = mustCards(s)
		mark(holeCards[seat])
	}
	boardCards := mustCards(board)
	mark(boardCards)

	var spare []card.Card
	for _, c := range card.NewOrderedDeck() {
		if !used[c] {
			spare = append(spare, c)
		}
	}
	take := func() card.Card {
		c := spare[0]
		spare = spare[1:]
		return c
	}

	var order []int
	for k := 1; k <= len(stacks); k++ {
		seat := (dealer + k) % len(stacks)
		if stacks[seat] > 0 {
			order = append(order, seat)
		}
	}
	var deck card.Deck
	for pass := range 2 {
		for _, seat := range order {
			if hc, ok := holeCards[seat]; ok {
				deck = append(deck, hc[pass])
			} else {
				deck = append(deck, take())
			}
		}
	}
	boardAt := func(i int) card.Card {
		if i < len(boardCards) {
			return boardCards[i]
		}
		return take()
	}
	deck = append(deck, take(), boardAt(0), boardAt(1), boardAt(2))
	deck = append(deck, take(), boardAt(3))
	deck = append(deck, take(), boardAt(4))
	deck = append(deck, spare...)
	return deck
}

func TestDeckForIsValid(t *testing.T) {
	stacks := []int64{100, 0, 200, 300}
	deck := deckFor(stacks, 2, map[int]string{0: "As Ad", 2: "Ks Kd"}, "2c 3c 4c 5c 6c")
	if len(deck) != 52 {
		t.Fatalf("len = %d", len(deck))
	}
	sorted := slices.Clone(deck)
	slices.SortFunc(sorted, func(a, b card.Card) int { return int(a.Suit)*20 + int(a.Rank) - int(b.Suit)*20 - int(b.Rank) })
	if !slices.Equal(sorted, card.NewOrderedDeck()) {
		t.Fatal("deck is not a permutation of the 52 cards")
	}
	// order from dealer 2: seat 3, seat 0, seat 2
	if deck[1] != mustCards("As")[0] || deck[4] != mustCards("Ad")[0] {
		t.Errorf("seat 0 hole cards misplaced: %v", deck[:6])
	}
	if !slices.Equal(deck[7:10], mustCards("2c 3c 4c")) || deck[11] != mustCards("5c")[0] || deck[13] != mustCards("6c")[0] {
		t.Errorf("board misplaced: %v", deck[6:14])
	}
}

// randomConfig picks 2 to 9 players in 9 seats with gaps, random stacks and a
// valid dealer, with a shuffled deck.
func randomConfig(rng *rand.Rand) HandConfig {
	stacks := make([]int64, 9)
	players := 2 + rng.IntN(8)
	for _, seat := range rng.Perm(9)[:players] {
		stacks[seat] = 1 + rng.Int64N(20000)
	}
	var occupied []int
	for s, st := range stacks {
		if st > 0 {
			occupied = append(occupied, s)
		}
	}
	deck := card.NewOrderedDeck()
	rng.Shuffle(len(deck), func(i, j int) { deck[i], deck[j] = deck[j], deck[i] })
	return HandConfig{
		Stacks:     stacks,
		Dealer:     occupied[rng.IntN(len(occupied))],
		SmallBlind: 25,
		BigBlind:   50,
		Deck:       deck,
	}
}

// randomAction picks one of the legal actions, with a random amount for bets and raises.
func randomAction(rng *rand.Rand, l LegalActions) Action {
	t := l.Types[rng.IntN(len(l.Types))]
	// fold less often so that more hands reach the later streets
	if t == Fold && rng.IntN(3) > 0 {
		t = l.Types[1]
	}
	a := Action{Type: t}
	if t == Bet || t == Raise {
		a.Amount = l.MinTo + rng.Int64N(l.MaxTo-l.MinTo+1)
	}
	return a
}

// playRandom plays a hand to the end with random legal actions, calling
// onStep after the start and after every action.
func playRandom(t *testing.T, rng *rand.Rand, h *Hand, onStep func()) []step {
	t.Helper()
	var steps []step
	onStep()
	for i := 0; !h.Finished(); i++ {
		if i > 500 {
			t.Fatal("hand did not finish after 500 actions")
		}
		l, ok := h.Legal()
		if !ok {
			t.Fatal("hand not finished but no one to act")
		}
		a := randomAction(rng, l)
		if err := h.Apply(l.Seat, a); err != nil {
			t.Fatalf("legal action %+v refused: %v", a, err)
		}
		steps = append(steps, step{l.Seat, a})
		onStep()
	}
	return steps
}
