package table

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"

	"github.com/mathsant/pokerbagres-web/internal/poker"
	"github.com/mathsant/pokerbagres-web/internal/poker/card"
)

// TestLogLeak captures the log of a whole hand to the showdown, with a
// refused action and a failing store, and looks for any dealt card (RF-040, R9).
func TestLogLeak(t *testing.T) {
	var buf bytes.Buffer
	log := slog.New(slog.NewJSONHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug}))
	tbl, store := syncTable(t, 6, actives(6)...)
	tbl.log = log.With("table_code", tbl.code)
	tbl.maybeStartHand()
	dealt := holeCards(tbl.hand)

	// A refused action, then a failing store when the hand ends.
	l, _ := tbl.hand.Legal()
	_ = tbl.do(tbl.seats[l.Seat].Guest, PlayerAction{ActionSeq: tbl.stateSeq, Action: poker.Action{Type: poker.Check}})
	store.setFail(true)
	for !tbl.hand.Finished() {
		l, _ := tbl.hand.Legal()
		act(t, tbl, callDown(0, l))
	}
	if r, _ := tbl.hand.Result(); len(r.Shown) == 0 {
		t.Fatal("hand did not reach a showdown")
	}

	out := buf.String()
	if !strings.Contains(out, "save table") {
		t.Fatal("the store failure was not logged")
	}
	for seat, cards := range dealt {
		for _, c := range cards {
			if containsCard(out, c) {
				t.Fatalf("log contains card %s of seat %d:\n%s", c, seat, out)
			}
		}
	}
}

// containsCard looks for the short form as a whole token ("As" but not "Ask").
func containsCard(s string, c card.Card) bool {
	short := c.String()
	for i := 0; ; {
		j := strings.Index(s[i:], short)
		if j < 0 {
			return false
		}
		j += i
		before := j == 0 || !isAlnum(s[j-1])
		after := j+2 >= len(s) || !isAlnum(s[j+2])
		if before && after {
			return true
		}
		i = j + 1
	}
}

func isAlnum(b byte) bool {
	return b >= '0' && b <= '9' || b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z'
}

// TestLogHasNoAddress: creating, failing to save and closing a public table
// never write the address of its creator (spec 005, RF-008).
func TestLogHasNoAddress(t *testing.T) {
	const address = "203.0.113.77"
	var buf bytes.Buffer
	log := slog.New(slog.NewJSONHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug}))
	store := newMemStore()
	r := NewRegistry(store, publicRules(), fixedDeck, log)
	store.setFail(true)
	if _, err := r.Create(t.Context(), guest(0), publicCfg(address)); err == nil || strings.Contains(err.Error(), address) {
		t.Fatalf("create with the store down: %v", err)
	}
	store.setFail(false)
	tbl := mustCreate(t, r, guest(0), publicCfg(address))
	for i := range 4 {
		_, _ = r.Create(t.Context(), guest(i+1), publicCfg(address))
	}
	if _, err := r.Create(t.Context(), guest(9), publicCfg(address)); err == nil || strings.Contains(err.Error(), address) {
		t.Fatalf("over the limit: %v", err)
	}
	store.setFail(true)
	sit(t, tbl, guest(0), "Ana") // logs the failed save
	closeNow(t, tbl)
	r.Shutdown(t.Context())
	if !strings.Contains(buf.String(), "save table") {
		t.Fatal("the store failure was not logged")
	}
	if strings.Contains(buf.String(), address) {
		t.Fatalf("log carries the address:\n%s", buf.String())
	}
}
