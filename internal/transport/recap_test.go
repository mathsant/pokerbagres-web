package transport

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/mathsant/pokerbagres-web/internal/account"
	"github.com/mathsant/pokerbagres-web/internal/poker"
	"github.com/mathsant/pokerbagres-web/internal/poker/card"
	"github.com/mathsant/pokerbagres-web/internal/table"
)

// The recap comes when a private table closes, by the socket and by the link,
// to anyone. It has the cards of the showdown and none of who folded, even at
// a table that reveals the hands; no message of the open table has it.
func TestRecapMessages(t *testing.T) {
	for _, reveal := range []bool{false, true} {
		t.Run(fmt.Sprintf("reveal %v", reveal), func(t *testing.T) {
			rules := fastRules()
			rules.RecapMinHands = 1
			s := newTestServerWith(t, rules)
			ctx := context.Background()
			code, err := s.reg.Create(ctx, "p0", table.CreateConfig{Name: "Mesa de terça", SmallBlind: 25, BigBlind: 50, Seats: 3, RevealHands: reveal})
			if err != nil {
				t.Fatal(err)
			}
			tbl, _ := s.reg.Get(ctx, code)
			var conns []<-chan table.Outbound
			for i := range 3 {
				g := account.GuestID(fmt.Sprintf("p%d", i))
				if _, err := tbl.Sit(ctx, g, fmt.Sprintf("P%d", i)); err != nil {
					t.Fatal(err)
				}
				ch, _, err := tbl.Connect(ctx, g)
				if err != nil {
					t.Fatal(err)
				}
				conns = append(conns, ch)
			}

			// Hand 1 has two people. In hand 2 the first to act folds and the
			// others go to the showdown.
			hidden, open := map[card.Card]bool{}, map[card.Card]bool{}
			var closed string
			last := make([]table.TableView, 3)
			folded := -1
			done := false
			for !done {
				for i, ch := range conns {
					for len(ch) > 0 {
						m := <-ch
						b, err := json.Marshal(outboundMessage(m))
						if err != nil {
							t.Fatal(err)
						}
						if strings.Contains(string(b), `"recap"`) {
							t.Fatalf("an open table sent a recap: %s", b)
						}
						if v, ok := m.(table.TableView); ok {
							last[i] = v
						}
					}
				}
				v := last[0]
				if v.Hand == nil || v.Table.Phase != table.PhasePlaying {
					if v.Table.HandSeq == 2 && v.Table.Phase == table.PhaseShowdownPause {
						for _, w := range last {
							for _, c := range w.You.HoleCards {
								if w.You.Seat == folded {
									hidden[c] = true
								} else {
									open[c] = true
								}
							}
						}
						for _, c := range v.Hand.Board {
							open[c] = true
						}
						done = true
					}
					continue
				}
				me := last[v.Hand.ToAct]
				if me.StateSeq != v.StateSeq || me.You.Legal == nil {
					continue
				}
				a := checkOrCall(*me.You.Legal)
				if v.Table.HandSeq == 1 || folded < 0 {
					a = poker.Action{Type: poker.Fold}
				}
				if v.Table.HandSeq == 2 && folded < 0 {
					folded = v.Hand.ToAct
				}
				g := account.GuestID(fmt.Sprintf("p%d", v.Hand.ToAct))
				if err := tbl.Do(ctx, g, table.PlayerAction{ActionSeq: v.StateSeq, Action: a}); err != nil {
					t.Fatal(err)
				}
			}
			if len(hidden) != 2 {
				t.Fatalf("%d hidden cards", len(hidden))
			}

			for {
				host := viewOf(t, tbl, "p0")
				if err := tbl.Do(ctx, "p0", table.CloseTable{ActionSeq: host.StateSeq}); err == nil {
					break
				}
			}
			for m := range conns[1] {
				if c, ok := m.(table.Closed); ok {
					b, _ := json.Marshal(outboundMessage(c))
					closed = string(b)
				}
			}

			var e ErrorResponse
			if st := call(t, s.client(t), "GET", s.URL+"/api/tables/"+code, nil, &e); st != http.StatusGone || e.Error != "table_closed" {
				t.Fatalf("%d %+v", st, e)
			}
			if e.Recap == nil || e.Recap.TableName != "Mesa de terça" || e.Recap.Hands != 2 || !strings.HasSuffix(e.Recap.StartedAt, "Z") {
				t.Fatalf("recap %+v", e.Recap)
			}
			byLink, _ := json.Marshal(e.Recap)
			if !strings.Contains(closed, `"recap":`+string(byLink)) {
				t.Fatalf("by the socket:\n%s\nby the link:\n%s", closed, byLink)
			}
			if !slices.ContainsFunc(e.Recap.Awards, func(a Award) bool {
				return a.Kind == "biggest_pot" && len(a.Board) == 5 && len(a.Players[0].HoleCards) == 2 && a.Players[0].Rank != nil
			}) {
				t.Fatalf("awards %s", byLink)
			}
			for c := range hidden {
				if !open[c] && containsCard(closed, c) {
					t.Fatalf("%s was folded and is in %s", c, closed)
				}
			}
		})
	}
}

// Below the minimum, the end of a table is what it was.
func TestNoRecapAfterAShortNight(t *testing.T) {
	s := newTestServer(t)
	host := s.client(t)
	code := createTable(t, s, host, 2)
	call(t, host, "POST", s.URL+"/api/tables/"+code+"/seat", SeatRequest{Nickname: "Ana"}, nil)
	closeTable(t, s, host, code)
	var e ErrorResponse
	if st := call(t, s.client(t), "GET", s.URL+"/api/tables/"+code, nil, &e); st != 410 || e.Recap != nil || len(e.Scoreboard) != 1 {
		t.Fatalf("%d %+v", st, e)
	}
}
