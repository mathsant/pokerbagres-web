package table

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"

	"github.com/mathsant/pokerbagres-web/internal/account"
)

func react(tbl *Table, g account.GuestID, k ReactionKind) error {
	return tbl.React(context.Background(), g, k)
}

// reactions drains ch and returns the reactions in it.
func reactions(ch <-chan Outbound) []Reaction {
	var out []Reaction
	for len(ch) > 0 {
		if r, ok := (<-ch).(Reaction); ok {
			out = append(out, r)
		}
	}
	return out
}

func TestReactReachesEveryoneWithinTheLimit(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		tbl, _ := liveTable(t, 2)
		a, b := headsUp(t, tbl)
		seq := latest(t, a).StateSeq
		reactions(b)

		if err := react(tbl, guest(2), "clap"); err != nil {
			t.Fatal(err)
		}
		synctest.Wait()
		want := Reaction{Seat: 1, Kind: "clap"}
		for name, ch := range map[string]<-chan Outbound{"other": a, "sender": b} {
			if got := reactions(ch); len(got) != 1 || got[0] != want {
				t.Fatalf("%s got %v, want %v", name, got, want)
			}
		}
		if v := currentView(t, tbl, guest(1)); v.StateSeq != seq {
			t.Fatalf("stateSeq %d, was %d: a reaction is not a change of the table", v.StateSeq, seq)
		}

		interval := DefaultRules().ReactionInterval
		time.Sleep(interval - time.Millisecond)
		if err := react(tbl, guest(2), "fish"); !errors.Is(err, ErrReactionLimit) {
			t.Fatalf("second reaction too soon: %v", err)
		}
		// The limit is per person, and a refused one does not extend it.
		if err := react(tbl, guest(1), "fish"); err != nil {
			t.Fatalf("other person: %v", err)
		}
		time.Sleep(time.Millisecond)
		if err := react(tbl, guest(2), "fish"); err != nil {
			t.Fatalf("after the interval: %v", err)
		}
		synctest.Wait()
		if got := reactions(a); len(got) != 2 {
			t.Fatalf("got %v, want the two accepted", got)
		}
	})
}

func TestReactRefused(t *testing.T) {
	tbl, _ := liveTable(t, 2)
	sit(t, tbl, guest(1), "Ana")
	tests := []struct {
		name string
		g    account.GuestID
		kind ReactionKind
		want error
	}{
		{"unknown kind", guest(1), "middle_finger", ErrInvalidReaction},
		{"empty kind", guest(1), "", ErrInvalidReaction},
		{"not at the table", guest(5), "clap", ErrNotSeated},
	}
	for _, tt := range tests {
		if err := react(tbl, tt.g, tt.kind); !errors.Is(err, tt.want) {
			t.Errorf("%s: %v, want %v", tt.name, err, tt.want)
		}
	}
	// None of the refused ones used up the limit.
	if err := react(tbl, guest(1), "clap"); err != nil {
		t.Fatal(err)
	}
}

func TestWaitingPersonCannotReact(t *testing.T) {
	tbl, _ := syncTable(t, 2, actives(2)...)
	addWaiting(tbl, guest(7), "Caio")
	if err := tbl.react(guest(7), "clap"); !errors.Is(err, ErrNotSeated) {
		t.Fatalf("err = %v", err)
	}
}
