package transport

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"

	"github.com/mathsant/pokerbagres-web/internal/poker"
	"github.com/mathsant/pokerbagres-web/internal/table"
)

type wsClient struct {
	t    *testing.T
	conn *websocket.Conn
}

// dial opens the table socket with the cookies of c.
func dial(t *testing.T, s *testServer, c *http.Client, code string) *wsClient {
	t.Helper()
	conn, err := dialErr(t, s, c, code)
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	return &wsClient{t: t, conn: conn}
}

func dialErr(t *testing.T, s *testServer, c *http.Client, code string) (*websocket.Conn, error) {
	t.Helper()
	return dialPath(t, s, c, "/ws/tables/"+code)
}

func dialPath(t *testing.T, s *testServer, c *http.Client, path string) (*websocket.Conn, error) {
	t.Helper()
	h := http.Header{}
	req, _ := http.NewRequest("GET", s.URL, nil)
	for _, ck := range c.Jar.Cookies(req.URL) {
		h.Add("Cookie", ck.Name+"="+ck.Value)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	url := "ws" + strings.TrimPrefix(s.URL, "http") + path
	conn, _, err := websocket.Dial(ctx, url, &websocket.DialOptions{HTTPHeader: h})
	if err == nil {
		t.Cleanup(func() { _ = conn.CloseNow() })
	}
	return conn, err
}

// read returns the next message as a map with its raw JSON.
func (w *wsClient) read() (map[string]any, string) {
	w.t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	_, b, err := w.conn.Read(ctx)
	if err != nil {
		w.t.Fatalf("read: %v", err)
	}
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		w.t.Fatal(err)
	}
	return m, string(b)
}

// readType skips messages until one of type typ.
func (w *wsClient) readType(typ string) map[string]any {
	w.t.Helper()
	for range 50 {
		if m, _ := w.read(); m["type"] == typ {
			return m
		}
	}
	w.t.Fatalf("no %s message", typ)
	return nil
}

func (w *wsClient) send(m ClientMessage) {
	w.t.Helper()
	b, _ := json.Marshal(m)
	if err := w.conn.Write(context.Background(), websocket.MessageText, b); err != nil {
		w.t.Fatal(err)
	}
}

// closeStatus reads until the server closes and returns the close code.
func (w *wsClient) closeStatus() websocket.StatusCode {
	w.t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	for {
		if _, _, err := w.conn.Read(ctx); err != nil {
			return websocket.CloseStatus(err)
		}
	}
}

func seq(m map[string]any) int64 { return int64(m["stateSeq"].(float64)) }

func seatAt(t *testing.T, s *testServer, c *http.Client, code, nick string) {
	t.Helper()
	if st := call(t, c, "POST", s.URL+"/api/tables/"+code+"/seat", SeatRequest{Nickname: nick}, nil); st != 200 {
		t.Fatalf("seat %s: %d", nick, st)
	}
}

func TestSocketRefused(t *testing.T) {
	s := newTestServer(t)
	host := s.client(t)
	code := createTable(t, s, host, 2)

	tests := []struct {
		name   string
		client *http.Client
		code   string
		status websocket.StatusCode
	}{
		{"no cookie", s.client(t), code, 4403},
		{"not seated", host, code, 4403},
		{"missing table", host, "ZZZZZZZZ", 4404},
	}
	for _, tt := range tests {
		conn, err := dialErr(t, s, tt.client, tt.code)
		if err != nil {
			t.Fatalf("%s: dial: %v", tt.name, err)
		}
		w := &wsClient{t: t, conn: conn}
		if st := w.closeStatus(); st != tt.status {
			t.Errorf("%s: close %d, want %d", tt.name, st, tt.status)
		}
	}
	seatAt(t, s, host, code, "Ana")
	closeTable(t, s, host, code)
	w := &wsClient{t: t, conn: mustDial(t, s, host, code)}
	if st := w.closeStatus(); st != 4410 {
		t.Fatalf("closed table: %d", st)
	}
}

func mustDial(t *testing.T, s *testServer, c *http.Client, code string) *websocket.Conn {
	conn, err := dialErr(t, s, c, code)
	if err != nil {
		t.Fatal(err)
	}
	return conn
}

func TestSocketPlay(t *testing.T) {
	s := newTestServer(t)
	ana, bia := s.client(t), s.client(t)
	code := createTable(t, s, ana, 2)
	seatAt(t, s, ana, code, "Ana")
	seatAt(t, s, bia, code, "Bia")

	wa := dial(t, s, ana, code)
	first, _ := wa.read()
	if first["type"] != "table_state" {
		t.Fatalf("first message %v", first["type"])
	}
	wb := dial(t, s, bia, code)
	mb, _ := wb.read()
	wa.readType("table_state") // Bia connected

	hand := mb["hand"].(map[string]any)
	toAct := int(hand["toAct"].(float64))
	actor, other := wa, wb
	if int(mb["you"].(map[string]any)["seat"].(float64)) == toAct {
		actor, other = wb, wa
	}
	st := seq(mb)

	// An action with an old seq is refused, only to the sender.
	actor.send(ClientMessage{Type: "player_action", ActionSeq: st - 1, Action: "call"})
	rej := actor.readType("action_rejected")
	if rej["reason"] != "stale" {
		t.Fatalf("reason %v", rej["reason"])
	}
	// Out of turn.
	other.send(ClientMessage{Type: "player_action", ActionSeq: st, Action: "call"})
	if rej := other.readType("action_rejected"); rej["reason"] != "not_your_turn" {
		t.Fatalf("reason %v", rej["reason"])
	}
	// A valid action: both get the new state.
	actor.send(ClientMessage{Type: "player_action", ActionSeq: st, Action: "call"})
	if m := actor.readType("table_state"); seq(m) != st+1 {
		t.Fatalf("actor seq %d", seq(m))
	}
	if m := other.readType("table_state"); seq(m) != st+1 {
		t.Fatalf("other seq %d", seq(m))
	}

	// Reconnecting gives the whole state at once.
	_ = wa.conn.Close(websocket.StatusNormalClosure, "")
	wa2 := dial(t, s, ana, code)
	if m, _ := wa2.read(); m["type"] != "table_state" || seq(m) != st+1 || m["you"].(map[string]any)["holeCards"] == nil {
		t.Fatalf("after reconnect: %v", m)
	}

	// The host closes: everyone gets table_closed then close 4410.
	wa2.send(ClientMessage{Type: "close_table", ActionSeq: st + 1})
	for _, w := range []*wsClient{wa2, wb} {
		m := w.readType("table_closed")
		if len(m["scoreboard"].([]any)) != 2 {
			t.Fatalf("scoreboard %v", m["scoreboard"])
		}
		if code := w.closeStatus(); code != 4410 {
			t.Fatalf("close %d", code)
		}
	}
}

func TestSocketRemoved(t *testing.T) {
	s := newTestServer(t)
	ana, bia := s.client(t), s.client(t)
	code := createTable(t, s, ana, 3)
	seatAt(t, s, ana, code, "Ana")
	wa := dial(t, s, ana, code)
	wa.read()
	seatAt(t, s, bia, code, "Bia")
	wb := dial(t, s, bia, code)
	wb.read()
	// A hand is running and a removal would wait for its end: the player to
	// act folds, so the removal happens at once, between hands.
	tbl, _ := s.reg.Get(context.Background(), code)
	v := viewOf(t, tbl, hostGuest(t, s, ana))
	g := hostGuest(t, s, bia)
	if v.Hand.ToAct == v.You.Seat {
		g = hostGuest(t, s, ana)
	}
	if err := tbl.Do(context.Background(), g, table.PlayerAction{ActionSeq: v.StateSeq, Action: poker.Action{Type: poker.Fold}}); err != nil {
		t.Fatal(err)
	}
	v = viewOf(t, tbl, hostGuest(t, s, ana))
	wa.send(ClientMessage{Type: "remove_player", ActionSeq: v.StateSeq, Seat: 1})
	wb.readType("removed")
	if st := wb.closeStatus(); st != 4403 {
		t.Fatalf("close %d", st)
	}
}

func TestWriteLoopClosesOnDroppedQueue(t *testing.T) {
	out := make(chan table.Outbound)
	done := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}
		writeLoop(r.Context(), c, out, nil)
		close(done)
	}))
	defer srv.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	c, _, err := websocket.Dial(ctx, "ws"+strings.TrimPrefix(srv.URL, "http"), nil)
	if err != nil {
		t.Fatal(err)
	}
	close(out) // the table dropped the connection: its queue was full
	_, _, err = c.Read(ctx)
	if st := websocket.CloseStatus(err); st != websocket.StatusPolicyViolation {
		t.Fatalf("close %d (%v), want 1008", st, err)
	}
	<-done
}

func TestSocketBotCommands(t *testing.T) {
	rules := fastRules()
	rules.BotThinkMin, rules.BotThinkMax = 10*time.Second, 10*time.Second // bots stay still
	s := newTestServerWith(t, rules)
	ana, bia, caio := s.client(t), s.client(t), s.client(t)
	var created CreateTableResponse
	call(t, ana, "POST", s.URL+"/api/tables", CreateTableRequest{Name: "Mesa", SmallBlind: 25, BigBlind: 50, Seats: 3, Bots: 1, BotLevel: "medium"}, &created)
	code := created.Code
	seatAt(t, s, ana, code, "Ana") // seat 1; the hand starts with the bot
	wa := dial(t, s, ana, code)
	m, _ := wa.read()
	seatOf := func(m map[string]any, i int) map[string]any {
		s, _ := m["seats"].([]any)[i].(map[string]any)
		return s
	}
	botOf := func(m map[string]any, i int) string {
		b, _ := seatOf(m, i)["bot"].(map[string]any)
		if b == nil {
			return ""
		}
		return b["level"].(string)
	}
	if botOf(m, 0) != "medium" {
		t.Fatalf("seat 0 = %v", seatOf(m, 0))
	}

	steps := []struct {
		msg   ClientMessage
		check func(m map[string]any) bool
	}{
		{ClientMessage{Type: "add_bot", Seat: 2, Level: "hard"}, func(m map[string]any) bool {
			return botOf(m, 2) == "hard" && seatOf(m, 2)["joiningNextHand"] == true
		}},
		{ClientMessage{Type: "set_bot_level", Seat: 0, Level: "easy"}, func(m map[string]any) bool {
			return botOf(m, 0) == "medium" // the change waits for the next hand
		}},
		{ClientMessage{Type: "remove_bot", Seat: 0}, func(m map[string]any) bool { return seatOf(m, 0)["leavingAfterHand"] == true }},
		{ClientMessage{Type: "keep_bot", Seat: 0}, func(m map[string]any) bool { return seatOf(m, 0)["leavingAfterHand"] == false }},
	}
	for _, st := range steps {
		st.msg.ActionSeq = seq(m)
		wa.send(st.msg)
		m = wa.readType("table_state")
		if !st.check(m) {
			t.Fatalf("%s: state %v", st.msg.Type, m["seats"])
		}
	}
	wa.send(ClientMessage{Type: "set_bot_level", ActionSeq: seq(m), Seat: 2, Level: "expert"})
	if rej := wa.readType("action_rejected"); rej["reason"] != "invalid_level" {
		t.Fatalf("reason %v", rej["reason"])
	}

	// The table is full. Bia takes at once the seat of the bot added during
	// the hand; Caio waits for the bot that is in the hand, and connects.
	var seat SeatResponse
	call(t, bia, "POST", s.URL+"/api/tables/"+code+"/seat", SeatRequest{Nickname: "Bia"}, &seat)
	if seat.Seat != 2 || seat.Waiting {
		t.Fatalf("Bia = %+v, want the seat of the bot out of the hand", seat)
	}
	call(t, caio, "POST", s.URL+"/api/tables/"+code+"/seat", SeatRequest{Nickname: "Caio"}, &seat)
	if !seat.Waiting {
		t.Fatalf("Caio = %+v", seat)
	}
	wb := dial(t, s, caio, code)
	mb, js := wb.read()
	you := mb["you"].(map[string]any)
	if you["status"] != "waiting" || you["seat"].(float64) != -1 || mb["waitingCount"].(float64) != 1 || strings.Contains(js, `"holeCards":["`) {
		t.Fatalf("waiting state: %s", js)
	}
	for _, c := range []ClientMessage{
		{Type: "add_bot", Seat: 2, Level: "easy"},
		{Type: "set_bot_level", Seat: 0, Level: "hard"},
		{Type: "remove_bot", Seat: 0},
		{Type: "keep_bot", Seat: 0},
	} {
		c.ActionSeq = seq(mb)
		wb.send(c)
		if rej := wb.readType("action_rejected"); rej["reason"] != "not_host" {
			t.Fatalf("%s by Caio: %v", c.Type, rej["reason"])
		}
	}
}

func TestSocketReactions(t *testing.T) {
	rules := fastRules()
	rules.DealGrace = 2 * time.Second
	s := newTestServerWith(t, rules)
	ana, bia := s.client(t), s.client(t)
	code := createTable(t, s, ana, 2)
	seatAt(t, s, ana, code, "Ana")
	seatAt(t, s, bia, code, "Bia")
	wa := dial(t, s, ana, code)
	first, _ := wa.read()
	wb := dial(t, s, bia, code)
	wb.read()

	// The new fields of the state.
	if g := first["clock"].(map[string]any)["graceRemainingMs"].(float64); g <= 0 || g > 2000 {
		t.Fatalf("graceRemainingMs %v", g)
	}
	id0 := first["seats"].([]any)[0].(map[string]any)["playerId"]
	id1 := first["seats"].([]any)[1].(map[string]any)["playerId"]
	if id0 == "" || id0 == id1 {
		t.Fatalf("playerId %v and %v", id0, id1)
	}

	// No actionSeq is needed; both get it, the sender included.
	wb.send(ClientMessage{Type: "react", Reaction: "fish"})
	for _, w := range []*wsClient{wa, wb} {
		if m := w.readType("reaction"); m["seat"].(float64) != 1 || m["reaction"] != "fish" {
			t.Fatalf("reaction %v", m)
		}
	}
	wb.send(ClientMessage{Type: "react", Reaction: "fish"})
	if m := wb.readType("action_rejected"); m["reason"] != "reaction_limit" {
		t.Fatalf("reason %v", m["reason"])
	}
	wa.send(ClientMessage{Type: "react", Reaction: "<b>oi</b>"})
	if m := wa.readType("action_rejected"); m["reason"] != "invalid_reaction" {
		t.Fatalf("reason %v", m["reason"])
	}
}

func TestSocketPublicTable(t *testing.T) {
	rules := publicRules()
	rules.PublicAbsenceLimit = 700 * time.Millisecond
	rules.TurnTime, rules.ReserveTime = 20*time.Millisecond, 20*time.Millisecond
	s := newTestServerWith(t, rules)
	ana := s.client(t)
	var created CreateTableResponse
	call(t, ana, "POST", s.URL+"/api/tables", publicReq("Aberta"), &created)
	seatAt(t, s, ana, created.Code, "Ana")
	bia := s.client(t)
	seatAt(t, s, bia, created.Code, "Bia")
	w, wb := dial(t, s, ana, created.Code), dial(t, s, bia, created.Code)
	first := wb.readType("table_state")
	if v := first["table"].(map[string]any)["visibility"]; v != "public" {
		t.Fatalf("visibility = %v", v)
	}
	if first["you"].(map[string]any)["isHost"] != false {
		t.Fatal("Bia starts as host")
	}
	for _, typ := range []string{"remove_player", "close_table"} {
		w.send(ClientMessage{Type: typ, ActionSeq: 1, Seat: 1})
		if r := w.readType("action_rejected")["reason"]; r != "not_allowed_in_public" {
			t.Fatalf("%s: %v", typ, r)
		}
	}
	// Neither acts: both end up sitting out, and then lose their seats.
	m := w.readType("seat_lost")
	if len(m) != 2 || m["reason"] != "absent" {
		t.Fatalf("seat_lost = %v", m)
	}
	if st := w.closeStatus(); st != 4403 {
		t.Fatalf("close %d, want 4403", st)
	}
	var sum TableSummary
	call(t, ana, "GET", s.URL+"/api/tables/"+created.Code, nil, &sum)
	if !sum.You.LostSeat || sum.You.Seated {
		t.Fatalf("you = %+v", sum.You)
	}
}
