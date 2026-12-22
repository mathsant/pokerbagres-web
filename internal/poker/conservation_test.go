package poker

import (
	"math/rand/v2"
	"testing"
)

// 100,000 random hands with 2 to 9 players and varied stacks: no hand gets
// stuck, no stack goes negative and the chips are always the same.
func TestConservation(t *testing.T) {
	hands := 100_000
	if testing.Short() {
		hands = 5_000
	}
	rng := rand.New(rand.NewPCG(2026, 12))
	for i := range hands {
		cfg := randomConfig(rng)
		var total int64
		for _, s := range cfg.Stacks {
			total += s
		}
		h, err := NewHand(cfg)
		if err != nil {
			t.Fatal(err)
		}
		playRandom(t, rng, h, func() {
			var inPlay int64
			for _, p := range h.players {
				if p != nil {
					if p.stack < 0 {
						t.Fatalf("hand %d: seat %d stack %d", i, p.seat, p.stack)
					}
					inPlay += p.stack + p.totalContributed
				}
			}
			if !h.Finished() && inPlay != total {
				t.Fatalf("hand %d: stacks plus contributions = %d, want %d", i, inPlay, total)
			}
		})
		r, _ := h.Result()
		var final int64
		for s, st := range r.FinalStacks {
			if st < 0 {
				t.Fatalf("hand %d: seat %d ends with %d", i, s, st)
			}
			final += st
		}
		if final != total {
			t.Fatalf("hand %d: chips after %d, before %d", i, final, total)
		}
	}
}
