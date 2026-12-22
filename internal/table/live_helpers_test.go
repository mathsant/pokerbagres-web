package table

import (
	"context"
	"testing"
	"time"

	"github.com/mathsant/pokerbagres-web/internal/account"
)

// liveTable creates an empty open table with its goroutine running. host is
// guest(0). Inside a synctest bubble it must be created inside the bubble.
func liveTable(t *testing.T, seatCount int) (*Table, *memStore) {
	t.Helper()
	return liveTableWith(t, seatCount, DefaultRules())
}

func liveTableWith(t *testing.T, seatCount int, rules Rules) (*Table, *memStore) {
	t.Helper()
	store := newMemStore()
	nt := NewTable{Code: "LIVECODE", Name: "Mesa", SmallBlind: 25, BigBlind: 50, SeatCount: seatCount, Host: guest(0)}
	id, err := store.CreateTable(context.Background(), nt)
	if err != nil {
		t.Fatal(err)
	}
	s, _ := store.LoadTable(context.Background(), nt.Code)
	s.Table.ID = id
	tbl := newTable(s, rules, fixedDeck, store, discardLog)
	tbl.start(context.Background())
	t.Cleanup(tbl.stop)
	return tbl, store
}

func sit(t *testing.T, tbl *Table, g account.GuestID, nick string) int {
	t.Helper()
	seat, err := tbl.Sit(context.Background(), g, nick)
	if err != nil {
		t.Fatalf("Sit(%s): %v", nick, err)
	}
	return seat
}

func connect(t *testing.T, tbl *Table, g account.GuestID) <-chan Outbound {
	t.Helper()
	ch, _, err := tbl.Connect(context.Background(), g)
	if err != nil {
		t.Fatalf("Connect(%s): %v", g, err)
	}
	return ch
}

// next waits (in real time) for the next message.
func next(t *testing.T, ch <-chan Outbound) Outbound {
	t.Helper()
	select {
	case m, ok := <-ch:
		if !ok {
			t.Fatal("connection closed")
		}
		return m
	case <-time.After(2 * time.Second):
		t.Fatal("no message")
	}
	return nil
}

func nextView(t *testing.T, ch <-chan Outbound) TableView {
	t.Helper()
	m := next(t, ch)
	v, ok := m.(TableView)
	if !ok {
		t.Fatalf("message %T, want TableView", m)
	}
	return v
}

// latest drains what is queued and returns the last view, without waiting.
// Use it after synctest.Wait.
func latest(t *testing.T, ch <-chan Outbound) TableView {
	t.Helper()
	var v *TableView
	for {
		select {
		case m, ok := <-ch:
			if !ok {
				if v == nil {
					t.Fatal("connection closed with no view")
				}
				return *v
			}
			if tv, ok := m.(TableView); ok {
				v = &tv
			}
		default:
			if v == nil {
				t.Fatal("no view queued")
			}
			return *v
		}
	}
}

// empty reports whether nothing is queued, without taking anything.
func empty(ch <-chan Outbound) bool { return len(ch) == 0 }

func do(tbl *Table, g account.GuestID, c Command) error {
	return tbl.Do(context.Background(), g, c)
}
