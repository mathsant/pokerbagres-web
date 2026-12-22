// Package card defines playing cards and decks for the poker engine. It is
// pure like its parent package: shuffling happens outside.
package card

import (
	"errors"
	"strings"
)

// Rank is a card value from Two (2) to Ace (14).
type Rank uint8

const (
	Two Rank = iota + 2
	Three
	Four
	Five
	Six
	Seven
	Eight
	Nine
	Ten
	Jack
	Queen
	King
	Ace
)

// Suit never breaks ties; it only matters for flushes.
type Suit uint8

const (
	Spades Suit = iota
	Hearts
	Diamonds
	Clubs
)

// Card is a single playing card.
type Card struct {
	Rank Rank
	Suit Suit
}

// Deck is an ordered list of cards; index 0 is used first.
type Deck []Card

// ErrInvalid is returned by Parse for text that is not a card.
var ErrInvalid = errors.New("poker: invalid card")

const (
	rankChars = "23456789TJQKA"
	suitChars = "shdc"
)

// String returns the short form, such as "Ks" or "Td".
func (c Card) String() string {
	if c.Rank < Two || c.Rank > Ace || c.Suit > Clubs {
		return "??"
	}
	return string([]byte{rankChars[c.Rank-Two], suitChars[c.Suit]})
}

// Parse reads the short form produced by String.
func Parse(s string) (Card, error) {
	if len(s) != 2 {
		return Card{}, ErrInvalid
	}
	r := strings.IndexByte(rankChars, s[0])
	su := strings.IndexByte(suitChars, s[1])
	if r < 0 || su < 0 {
		return Card{}, ErrInvalid
	}
	return Card{Rank: Two + Rank(r), Suit: Suit(su)}, nil
}

// NewOrderedDeck returns the 52 cards in a fixed order. Shuffling happens
// outside this package.
func NewOrderedDeck() Deck {
	deck := make(Deck, 0, 52)
	for s := Spades; s <= Clubs; s++ {
		for r := Two; r <= Ace; r++ {
			deck = append(deck, Card{Rank: r, Suit: s})
		}
	}
	return deck
}
