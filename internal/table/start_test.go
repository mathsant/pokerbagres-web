package table

import (
	"context"
	"testing"
)

// TestLoadedTableStartsHandBeforeAnyCommand: a table loaded with two players
// deals a hand before it runs any command, so whoever connects right after a
// restart sees the new hand and not a waiting table (RF-025).
func TestLoadedTableStartsHandBeforeAnyCommand(t *testing.T) {
	for range 300 {
		loaded, _ := syncTable(t, 6, StatusActive, StatusActive)
		s := loaded.snapshot()
		tbl := newTable(s, DefaultRules(), fixedDeck, newMemStore(), discardLog)
		tbl.start(context.Background())
		var phase Phase
		if err := tbl.exec(context.Background(), func() error { phase = tbl.phase; return nil }); err != nil {
			t.Fatal(err)
		}
		tbl.stop()
		if phase != PhasePlaying {
			t.Fatalf("first command saw phase %s, want %s", phase, PhasePlaying)
		}
	}
}
