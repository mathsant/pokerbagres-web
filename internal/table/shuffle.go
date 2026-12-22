package table

import (
	"crypto/rand"
	"math/big"

	"github.com/mathsant/pokerbagres-web/internal/poker/card"
)

// Shuffler returns a deck for the next hand. Tests pass a fixed one.
type Shuffler func() card.Deck

// CryptoShuffle is Fisher–Yates over the ordered deck with crypto/rand (R11).
func CryptoShuffle() card.Deck {
	d := card.NewOrderedDeck()
	for i := len(d) - 1; i > 0; i-- {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(i+1)))
		if err != nil {
			panic("table: crypto/rand failed: " + err.Error())
		}
		j := int(n.Int64())
		d[i], d[j] = d[j], d[i]
	}
	return d
}
