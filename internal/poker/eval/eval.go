// Package eval finds the best five-card poker hand and compares hands.
// It depends only on package card.
package eval

import (
	"cmp"
	"slices"

	"github.com/mathsant/pokerbagres-web/internal/poker/card"
)

// Category is the kind of poker hand, from weakest to strongest.
type Category uint8

const (
	HighCard Category = iota
	OnePair
	TwoPair
	ThreeOfAKind
	Straight
	Flush
	FullHouse
	FourOfAKind
	StraightFlush
)

var categoryNames = [...]string{
	"high_card", "one_pair", "two_pair", "three_of_a_kind", "straight",
	"flush", "full_house", "four_of_a_kind", "straight_flush",
}

func (c Category) String() string {
	if int(c) < len(categoryNames) {
		return categoryNames[c]
	}
	return "unknown"
}

// HandRank is the value of the best five cards.
//
// Ranks holds, in tie-break order, the ranks that define the hand followed by
// the kickers: for two pair K-K-7-7-J it is [K, 7, J]; for a straight only
// its highest card (Five for A-2-3-4-5). Suits never count.
type HandRank struct {
	Category Category
	Ranks    []card.Rank
	Cards    []card.Card
}

// Compare orders two hands like cmp.Compare: negative when a is weaker.
func Compare(a, b HandRank) int {
	if c := cmp.Compare(a.Category, b.Category); c != 0 {
		return c
	}
	return slices.Compare(a.Ranks, b.Ranks)
}

// Evaluate returns the best five-card hand out of 5 to 7 cards. With fewer
// cards (before the flop) it ranks what there is, and Cards has fewer than 5.
func Evaluate(cards []card.Card) HandRank {
	sorted := slices.Clone(cards)
	slices.SortStableFunc(sorted, func(a, b card.Card) int { return cmp.Compare(b.Rank, a.Rank) })

	var bySuit [4][]card.Card
	for _, c := range sorted {
		bySuit[c.Suit] = append(bySuit[c.Suit], c)
	}
	var flush []card.Card
	for _, suited := range bySuit {
		if len(suited) >= 5 {
			flush = suited
		}
	}
	if flush != nil {
		if high, five, ok := findStraight(flush); ok {
			return HandRank{Category: StraightFlush, Ranks: []card.Rank{high}, Cards: five}
		}
	}

	groups := groupByRank(sorted)
	switch {
	case len(groups[0]) == 4:
		return withKickers(FourOfAKind, sorted, groups[:1], 1)
	case len(groups[0]) == 3 && len(groups) > 1 && len(groups[1]) >= 2:
		full := append(slices.Clone(groups[0]), groups[1][:2]...)
		return HandRank{Category: FullHouse, Ranks: []card.Rank{groups[0][0].Rank, groups[1][0].Rank}, Cards: full}
	case flush != nil:
		five := slices.Clone(flush[:5])
		return HandRank{Category: Flush, Ranks: ranksOf(five), Cards: five}
	}
	if high, five, ok := findStraight(sorted); ok {
		return HandRank{Category: Straight, Ranks: []card.Rank{high}, Cards: five}
	}
	switch {
	case len(groups[0]) == 3:
		return withKickers(ThreeOfAKind, sorted, groups[:1], 2)
	case len(groups[0]) == 2 && len(groups) > 1 && len(groups[1]) == 2:
		return withKickers(TwoPair, sorted, groups[:2], 1)
	case len(groups[0]) == 2:
		return withKickers(OnePair, sorted, groups[:1], 3)
	}
	return withKickers(HighCard, sorted, nil, 5)
}

// groupByRank splits cards sorted by rank into same-rank groups, largest
// group first and higher rank first among equal sizes.
func groupByRank(sorted []card.Card) [][]card.Card {
	var groups [][]card.Card
	for _, c := range sorted {
		if n := len(groups); n > 0 && groups[n-1][0].Rank == c.Rank {
			groups[n-1] = append(groups[n-1], c)
			continue
		}
		groups = append(groups, []card.Card{c})
	}
	slices.SortStableFunc(groups, func(a, b []card.Card) int { return cmp.Compare(len(b), len(a)) })
	return groups
}

// withKickers builds a hand from the given groups plus the n highest other cards.
func withKickers(cat Category, sorted []card.Card, groups [][]card.Card, n int) HandRank {
	var five []card.Card
	var ranks []card.Rank
	used := map[card.Rank]bool{}
	for _, g := range groups {
		five = append(five, g...)
		ranks = append(ranks, g[0].Rank)
		used[g[0].Rank] = true
	}
	for _, c := range sorted {
		if n == 0 {
			break
		}
		if !used[c.Rank] {
			five = append(five, c)
			ranks = append(ranks, c.Rank)
			n--
		}
	}
	return HandRank{Category: cat, Ranks: ranks, Cards: five}
}

// findStraight looks for five consecutive ranks in cards sorted by rank.
// The ace also counts as one, below Two.
func findStraight(sorted []card.Card) (card.Rank, []card.Card, bool) {
	byRank := map[card.Rank]card.Card{}
	for _, c := range sorted {
		if _, ok := byRank[c.Rank]; !ok {
			byRank[c.Rank] = c
		}
	}
	for high := card.Ace; high >= card.Five; high-- {
		five := make([]card.Card, 0, 5)
		for r := high; r > high-5; r-- {
			want := r
			if r == card.Five-4 { // one below Two: the ace plays low
				want = card.Ace
			}
			c, ok := byRank[want]
			if !ok {
				break
			}
			five = append(five, c)
		}
		if len(five) == 5 {
			return high, five, true
		}
	}
	return 0, nil, false
}

func ranksOf(cards []card.Card) []card.Rank {
	ranks := make([]card.Rank, len(cards))
	for i, c := range cards {
		ranks[i] = c.Rank
	}
	return ranks
}
