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
	h := http.Header{}
	req, _ := http.NewRequest("GET", s.URL, nil)
	for _, ck := range c.Jar.Cookies(req.URL) {
		h.Add("Cookie", ck.Name+"="+ck.Value)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	url := "ws" + strings.TrimPrefix(s.URL, "http") + "/ws/tables/" + code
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
