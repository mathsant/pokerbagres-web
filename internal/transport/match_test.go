package transport

import (
	"testing"
	"time"

	"github.com/mathsant/pokerbagres-web/internal/poker"
	"github.com/mathsant/pokerbagres-web/internal/table"
)

func noRebuyReq() CreateTableRequest {
	return CreateTableRequest{Name: "Campeonato", SmallBlind: 25, BigBlind: 50, Seats: 3, NoRebuy: true}
}

// A whole match over HTTP and the socket, started by a host with no seat.
func TestNoRebuyTableHTTP(t *testing.T) {
	rules := publicRules()
	rules.FoldPause, rules.ShowdownPause = 10*time.Millisecond, 10*time.Millisecond
	s := newTestServerWith(t, rules)
	host, ana, bia, late := s.client(t), s.client(t), s.client(t), s.client(t)
	var out CreateTableResponse
	if st := call(t, host, "POST", s.URL+"/api/tables", noRebuyReq(), &out); st != 201 {
		t.Fatalf("create: %d", st)
	}
	url := s.URL + "/api/tables/" + out.Code
	wantError(t, host, "POST", url+"/start", nil, 409, "not_enough_players")
	seatAt(t, s, ana, out.Code, "Ana")
	seatAt(t, s, bia, out.Code, "Bia")
	wantError(t, ana, "POST", url+"/start", nil, 403, "not_host")
	var sum TableSummary
	if call(t, host, "GET", url, nil, &sum); !sum.NoRebuy || sum.MatchStarted || !sum.CanStart {
		t.Fatalf("before: %+v", sum)
	}
	ws := dial(t, s, ana, out.Code)
	m := ws.readType("table_state")
	if match := m["match"].(map[string]any); match["status"] != "waiting" || match["canStart"] != false {
		t.Fatalf("match = %v", match)
	}
	ws.send(ClientMessage{Type: "start_match", ActionSeq: seq(m)})
	if r := ws.readType("action_rejected"); r["reason"] != "not_host" {
		t.Fatalf("rejected = %v", r)
	}
	if st := call(t, host, "POST", url+"/start", nil, nil); st != 204 {
		t.Fatalf("start: %d", st)
	}
	wantError(t, host, "POST", url+"/start", nil, 409, "match_started")
	wantError(t, late, "POST", url+"/seat", SeatRequest{Nickname: "Caio"}, 409, "match_started")
	if call(t, late, "GET", url, nil, &sum); !sum.MatchStarted || sum.CanSit || sum.CanStart {
		t.Fatalf("after: %+v", sum)
	}

	m = ws.readType("table_state")
	for m["match"].(map[string]any)["status"] != "running" {
		m = ws.readType("table_state")
	}
	for m["you"].(map[string]any)["legal"] == nil { // wait for the turn, if it is not the first
		tbl, _ := s.reg.Get(t.Context(), out.Code)
		g := hostGuest(t, s, bia)
		if v := viewOf(t, tbl, g); v.You.Legal != nil {
			_ = tbl.Do(t.Context(), g, table.PlayerAction{ActionSeq: v.StateSeq, Action: poker.Action{Type: poker.Call}})
		}
		m = ws.readType("table_state")
	}
	ws.send(ClientMessage{Type: "leave", ActionSeq: seq(m)})
	closed := ws.readType("table_closed")
	rows := closed["scoreboard"].([]any)
	first, second := rows[0].(map[string]any), rows[1].(map[string]any)
	if first["nickname"] != "Bia" || first["position"] != 1.0 || second["position"] != 2.0 {
		t.Fatalf("scoreboard = %v", rows)
	}
}

func TestNoRebuyWalletTableHTTP(t *testing.T) {
	s := newAccountServer(t)
	ana := s.player(t, "Ana")
	req := walletReq(6, "private")
	req.NoRebuy = true
	var out CreateTableResponse
	if st := call(t, ana, "POST", s.URL+"/api/tables", req, &out); st != 201 {
		t.Fatalf("create: %d", st)
	}
	url := s.URL + "/api/tables/" + out.Code
	var sum TableSummary
	want := 100 * req.BigBlind
	if call(t, ana, "GET", url, nil, &sum); sum.BuyIn == nil || sum.BuyIn.Min != want || sum.BuyIn.Max != want {
		t.Fatalf("buy-in = %+v", sum.BuyIn)
	}
	wantError(t, ana, "POST", url+"/seat", SeatRequest{Amount: want - 1}, 400, "invalid_buy_in")
	if st := call(t, ana, "POST", url+"/seat", SeatRequest{Amount: want}, nil); st != 200 {
		t.Fatalf("sit: %d", st)
	}
	wantError(t, ana, "POST", url+"/start", nil, 409, "not_enough_players")
}

func TestNoRebuyPublicList(t *testing.T) {
	s := newTestServerWith(t, publicRules())
	host := s.client(t)
	req := publicReq("Campeonato aberto")
	req.NoRebuy, req.Seats, req.Bots, req.BotLevel = true, 6, 2, "easy"
	var out CreateTableResponse
	if st := call(t, host, "POST", s.URL+"/api/tables", req, &out); st != 201 {
		t.Fatalf("create: %d", st)
	}
	seatAt(t, s, host, out.Code, "Ana")
	ws := dial(t, s, host, out.Code)
	m := ws.readType("table_state")
	ws.send(ClientMessage{Type: "start_match", ActionSeq: seq(m)})
	ws.readType("table_state")
	var list OpenTablesResponse
	call(t, host, "GET", s.URL+"/api/tables", nil, &list)
	if len(list.Tables) != 1 || !list.Tables[0].NoRebuy || !list.Tables[0].MatchStarted || list.Tables[0].CanSit {
		t.Fatalf("list = %+v", list.Tables)
	}
}
