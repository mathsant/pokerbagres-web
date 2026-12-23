package bot

import (
	"fmt"
	"math/rand/v2"
	"os"
	"sync"
	"testing"

	"github.com/mathsant/pokerbagres-web/internal/poker"
	"github.com/mathsant/pokerbagres-web/internal/poker/card"
)

// Simulation sizes (research B15): small by default so `go test -race ./...`
// stays fast; BOT_SIM=full runs the sizes of the definition of done.
func simSize(normal, full int) int {
	if os.Getenv("BOT_SIM") == "full" {
		return full
	}
	return normal
}

func shuffled(rng *rand.Rand) card.Deck {
	d := card.NewOrderedDeck()
	rng.Shuffle(len(d), func(i, j int) { d[i], d[j] = d[j], d[i] })
	return d
}

// playHand plays one hand where every seat is a bot of levels[seat]. It fails
// the test on any action the engine refuses.
func playHand(t *testing.T, cfg poker.HandConfig, levels []Level, rng *rand.Rand) poker.HandResult {
	t.Helper()
	h, err := poker.NewHand(cfg)
	if err != nil {
		t.Fatalf("new hand: %v", err)
	}
	for steps := 0; !h.Finished(); steps++ {
		if steps > 500 {
			t.Fatal("hand does not end")
		}
		l, ok := h.Legal()
		if !ok {
			t.Fatal("no one to act in a running hand")
		}
		v := h.View(l.Seat)
		a := Decide(v, levels[l.Seat], rng)
		if err := h.Apply(l.Seat, a); err != nil {
			t.Fatalf("seat %d (%s) %s %d: %v (legal %+v)", l.Seat, levels[l.Seat], a.Type, a.Amount, err, l)
		}
	}
	r, _ := h.Result()
	return r
}

// shards splits a simulation into parallel subtests, each with its own seed,
// so BOT_SIM=full uses every core and still gives the same result every run.
// The bot-sim job of ci.yml lists the shards: change both together.
const shards = 8

// The three levels, mixed at tables of 2 to 6, play complete hands: every
// action is accepted and no chip appears or disappears.
func TestSimValidity(t *testing.T) {
	hands := simSize(400, 100_000) / shards
	all := []Level{Easy, Medium, Hard}
	for shard := range shards {
		t.Run(fmt.Sprintf("shard_%d", shard), func(t *testing.T) {
			t.Parallel()
			rng := rand.New(rand.NewPCG(2026, uint64(shard)))
			for i := range hands {
				n := 2 + rng.IntN(5)
				stacks := make([]int64, n)
				levels := make([]Level, n)
				var total int64
				for s := range n {
					stacks[s] = 50 * int64(1+rng.IntN(200)) // 1 to 200 big blinds
					levels[s] = all[rng.IntN(len(all))]
					total += stacks[s]
				}
				cfg := poker.HandConfig{Stacks: stacks, Dealer: rng.IntN(n), SmallBlind: 25, BigBlind: 50, Deck: shuffled(rng)}
				r := playHand(t, cfg, levels, rng)
				var final int64
				for _, s := range r.FinalStacks {
					final += s
				}
				if final != total {
					t.Fatalf("hand %d: chips after %d, before %d", i, final, total)
				}
			}
		})
	}
}

// Mirrored heads-up: each deck is played twice with the seats swapped, so the
// cards even out and what is left is how well each level plays.
func mirroredNet(t *testing.T, strong, weak Level, pairs int, seed uint64) int64 {
	t.Helper()
	rng := rand.New(rand.NewPCG(seed, 7))
	var net int64
	for range pairs {
		deck := shuffled(rng)
		for swap := range 2 {
			levels := []Level{strong, weak}
			strongSeat := 0
			if swap == 1 {
				levels = []Level{weak, strong}
				strongSeat = 1
			}
			cfg := poker.HandConfig{Stacks: []int64{5000, 5000}, Dealer: 0, SmallBlind: 25, BigBlind: 50, Deck: deck}
			r := playHand(t, cfg, levels, rng)
			net += r.FinalStacks[strongSeat] - 5000
		}
	}
	return net
}

func TestSimRanking(t *testing.T) {
	pairs := simSize(1_200, 20_000) / shards
	tests := []struct{ strong, weak Level }{{Hard, Medium}, {Medium, Easy}}
	for _, tt := range tests {
		t.Run(string(tt.strong)+"_vs_"+string(tt.weak), func(t *testing.T) {
			t.Parallel()
			nets := make([]int64, shards)
			var wg sync.WaitGroup
			for shard := range shards {
				wg.Go(func() { nets[shard] = mirroredNet(t, tt.strong, tt.weak, pairs, 11+uint64(shard)) })
			}
			wg.Wait()
			var net int64
			for _, n := range nets {
				net += n
			}
			total := pairs * shards
			t.Logf("%s against %s over %d mirrored pairs: %+d chips (%.1f bb/100 hands)",
				tt.strong, tt.weak, total, net, float64(net)/50/float64(2*total)*100)
			if net <= 0 {
				t.Fatalf("%s ended %+d against %s, want ahead", tt.strong, net, tt.weak)
			}
		})
	}
}
