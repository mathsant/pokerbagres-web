package eval

import (
	"math/rand/v2"
	"slices"
	"strings"
	"testing"

	"github.com/mathsant/pokerbagres-web/internal/poker/card"
)

func TestEvaluate(t *testing.T) {
	tests := []struct {
		name     string
		cards    string
		category Category
		ranks    []card.Rank
	}{
		{"high card", "As Jd 9c 7h 4s 3d 2c", HighCard, []card.Rank{card.Ace, card.Jack, card.Nine, card.Seven, card.Four}},
		{"one pair", "Ks Kd 9c 7h 4s 3d 2c", OnePair, []card.Rank{card.King, card.Nine, card.Seven, card.Four}},
		{"scenario 4: two pair kings and sevens", "Ks 7h Kd 7c 2s Jh 4s", TwoPair, []card.Rank{card.King, card.Seven, card.Jack}},
		{"two pair out of three pairs", "Ah Ad 8c 8d 3s 3h Kc", TwoPair, []card.Rank{card.Ace, card.Eight, card.King}},
		{"three of a kind", "9s 9h 9d Ac 7s 4h 2s", ThreeOfAKind, []card.Rank{card.Nine, card.Ace, card.Seven}},
		{"straight", "9s 8h 7d 6c 5s Kh 2s", Straight, []card.Rank{card.Nine}},
		{"scenario 5: wheel beats pair of kings", "As 2d 3s 4s 5h Kd Kc", Straight, []card.Rank{card.Five}},
		{"broadway", "As Kd Qs Jh Tc 2d 3c", Straight, []card.Rank{card.Ace}},
		{"no wrap around", "Qs Kd As 2h 3c 8d 9c", HighCard, []card.Rank{card.Ace, card.King, card.Queen, card.Nine, card.Eight}},
		{"flush takes the five highest", "As Js 9s 7s 4s 2s Kd", Flush, []card.Rank{card.Ace, card.Jack, card.Nine, card.Seven, card.Four}},
		{"full house", "Ks Kh Kd 7c 7s 2h 4s", FullHouse, []card.Rank{card.King, card.Seven}},
		{"full house from two trips", "Ks Kh Kd 7c 7s 7h 4s", FullHouse, []card.Rank{card.King, card.Seven}},
		{"four of a kind", "9s 9h 9d 9c 7s 7h 4s", FourOfAKind, []card.Rank{card.Nine, card.Seven}},
		{"straight flush", "9h 8h 7h 6h 5h Ah Ad", StraightFlush, []card.Rank{card.Nine}},
		{"steel wheel", "As 2s 3s 4s 5s Kd Kc", StraightFlush, []card.Rank{card.Five}},
		{"royal flush", "As Ks Qs Js Ts 2d 3c", StraightFlush, []card.Rank{card.Ace}},
		{"flush beats straight in same cards", "2h 3h 4h 5h 9h 6d", Flush, []card.Rank{card.Nine, card.Five, card.Four, card.Three, card.Two}},
		{"five cards", "Ks Kd 9c 7h 4s", OnePair, []card.Rank{card.King, card.Nine, card.Seven, card.Four}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Evaluate(mustCards(tt.cards))
			if got.Category != tt.category {
				t.Errorf("category = %v, want %v", got.Category, tt.category)
			}
			if !slices.Equal(got.Ranks, tt.ranks) {
				t.Errorf("ranks = %v, want %v", got.Ranks, tt.ranks)
			}
			checkBestFive(t, mustCards(tt.cards), got)
		})
	}
}

// checkBestFive verifies that rank.Cards are 5 of the given cards and score the same.
func checkBestFive(t *testing.T, cards []card.Card, rank HandRank) {
	t.Helper()
	if len(rank.Cards) != 5 {
		t.Fatalf("Cards has %d cards, want 5", len(rank.Cards))
	}
	for _, c := range rank.Cards {
		if !slices.Contains(cards, c) {
			t.Fatalf("Cards has %v, which is not in the input", c)
		}
	}
	again := Evaluate(rank.Cards)
	if Compare(again, rank) != 0 || again.Category != rank.Category {
		t.Fatalf("Cards %v score %v %v, want %v %v", rank.Cards, again.Category, again.Ranks, rank.Category, rank.Ranks)
	}
}

func TestCompare(t *testing.T) {
	tests := []struct {
		name string
		a, b string
		want int
	}{
		{"kicker decides", "Ah Ad 8c 8d 3s 3h Kc", "Ah Ad 8c 8d 3s 3h Qc", 1},
		{"higher category wins", "2s 3s 4s 5s 7s", "As Ad Ac Kd Kc", -1},
		{"suit does not break ties", "As Kd Qs Jh 9c", "Ah Ks Qd Jc 9s", 0},
		{"wheel is the lowest straight", "As 2d 3s 4c 5h", "2s 3d 4s 5c 6h", -1},
		{"higher pair beats better kickers", "Qs Qd 2c 3h 4s", "Js Jd Ac Kh Qh", 1},
		{"second pair decides", "Ks Kd 9c 9h 2s", "Kh Kc 8s 8d As", 1},
		{"full house compares trips first", "3s 3d 3c 2h 2s", "2d 2c 2h As Ad", 1},
		{"identical boards tie", "As Ad Kc Kd Qs", "Ah Ac Ks Kh Qd", 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Compare(Evaluate(mustCards(tt.a)), Evaluate(mustCards(tt.b)))
			if sign(got) != tt.want {
				t.Errorf("Compare = %d, want sign %d", got, tt.want)
			}
			if back := Compare(Evaluate(mustCards(tt.b)), Evaluate(mustCards(tt.a))); sign(back) != -tt.want {
				t.Errorf("reverse Compare = %d, want sign %d", back, -tt.want)
			}
		})
	}
}

func sign(x int) int {
	switch {
	case x > 0:
		return 1
	case x < 0:
		return -1
	}
	return 0
}

func TestEvaluateRandomSevenCards(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 2))
	deck := card.NewOrderedDeck()
	for range 20000 {
		rng.Shuffle(len(deck), func(i, j int) { deck[i], deck[j] = deck[j], deck[i] })
		seven := slices.Clone(deck[:7])
		checkBestFive(t, seven, Evaluate(seven))
	}
}

func TestCategoryString(t *testing.T) {
	want := []string{"high_card", "one_pair", "two_pair", "three_of_a_kind", "straight", "flush", "full_house", "four_of_a_kind", "straight_flush"}
	for c := HighCard; c <= StraightFlush; c++ {
		if c.String() != want[c] {
			t.Errorf("Category(%d).String() = %q, want %q", c, c.String(), want[c])
		}
	}
}

func TestEvaluateBeforeTheFlop(t *testing.T) {
	tests := []struct {
		cards    string
		category Category
		ranks    []card.Rank
	}{
		{"As Ad", OnePair, []card.Rank{card.Ace}},
		{"Ks 7h", HighCard, []card.Rank{card.King, card.Seven}},
	}
	for _, tt := range tests {
		got := Evaluate(mustCards(tt.cards))
		if got.Category != tt.category || !slices.Equal(got.Ranks, tt.ranks) || len(got.Cards) != 2 {
			t.Errorf("Evaluate(%s) = %v %v %v, want %v %v", tt.cards, got.Category, got.Ranks, got.Cards, tt.category, tt.ranks)
		}
	}
}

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
