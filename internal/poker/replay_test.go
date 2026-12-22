package poker

import (
	"math/rand/v2"
	"reflect"
	"testing"
)

// scenario 14: the same deck and the same actions give the same hand.
func TestReplay(t *testing.T) {
	rng := rand.New(rand.NewPCG(3, 5))
	for range 500 {
		cfg := randomConfig(rng)
		first, err := NewHand(cfg)
		if err != nil {
			t.Fatal(err)
		}
		var views []PlayerView
		snapshot := func(h *Hand) func() {
			return func() {
				for s := Spectator; s < len(h.players); s++ {
					views = append(views, h.View(s))
				}
			}
		}
		steps := playRandom(t, rng, first, snapshot(first))
		want := views

		views = nil
		second, err := NewHand(cfg)
		if err != nil {
			t.Fatal(err)
		}
		snapshot(second)()
		for _, s := range steps {
			play(t, second, s)
			snapshot(second)()
		}
		if !reflect.DeepEqual(views, want) {
			t.Fatal("replay produced different views")
		}
		r1, _ := first.Result()
		r2, _ := second.Result()
		if !reflect.DeepEqual(r1, r2) {
			t.Fatalf("replay produced a different result:\n%+v\n%+v", r1, r2)
		}
	}
}
