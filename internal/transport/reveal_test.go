package transport

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/mathsant/pokerbagres-web/internal/poker"
	"github.com/mathsant/pokerbagres-web/internal/poker/card"
	"github.com/mathsant/pokerbagres-web/internal/table"
)

func TestCreateRevealTableHTTP(t *testing.T) {
	s := newTestServerWith(t, publicRules())
	c := s.client(t)
	req := CreateTableRequest{Name: "Mesa", SmallBlind: 25, BigBlind: 50, Seats: 6, RevealHands: true}
	for _, reveal := range []bool{true, false} {
		req.RevealHands = reveal
		var out CreateTableResponse
		if st := call(t, c, "POST", s.URL+"/api/tables", req, &out); st != 201 {
			t.Fatalf("create: %d", st)
		}
		var sum TableSummary
		if call(t, c, "GET", s.URL+"/api/tables/"+out.Code, nil, &sum); sum.RevealHands != reveal {
			t.Fatalf("invite says %v, want %v", sum.RevealHands, reveal)
		}
	}
	req.RevealHands, req.Visibility = true, "public"
	wantError(t, c, "POST", s.URL+"/api/tables", req, 400, "reveal_not_allowed")
}

func TestCreateRevealWalletTableHTTP(t *testing.T) {
	s := newAccountServer(t)
	req := walletReq(6, "private")
	req.RevealHands = true
	wantError(t, s.player(t, "Ana"), "POST", s.URL+"/api/tables", req, 400, "reveal_not_allowed")
}

func TestRevealedMessage(t *testing.T) {
	as, _ := card.Parse("As")
	kd, _ := card.Parse("Kd")
	v := table.TableView{
		Table: table.TableInfo{RevealHands: true},
		Hand: &table.HandView{
			Result: &poker.HandResult{},
			Revealed: []table.RevealedHand{{
				Nickname:  "Ana",
				DealtHand: poker.DealtHand{Seat: 2, HoleCards: []card.Card{as, kd}, Folded: true},
			}},
		},
	}
	b, _ := json.Marshal(toTableState(v))
	if want := `"revealed":[{"seat":2,"nickname":"Ana","holeCards":["As","Kd"],"folded":true,"rank":null}]`; !strings.Contains(string(b), want) {
		t.Fatalf("no %s in %s", want, b)
	}
	v.Hand.Revealed = nil
	if b, _ = json.Marshal(toTableState(v)); strings.Contains(string(b), "revealed") {
		t.Fatalf("revealed without the option: %s", b)
	}
}
