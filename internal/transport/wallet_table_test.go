package transport

import (
	"context"
	"encoding/json"
	"net/http"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/coder/websocket"

	"github.com/mathsant/pokerbagres-web/internal/poker/card"
)

func walletReq(seats int, visibility string) CreateTableRequest {
	return CreateTableRequest{Name: "Contas", SmallBlind: 25, BigBlind: 50, Seats: seats, ChipKind: "wallet", Visibility: visibility}
}

func (s *accountServer) walletTable(t *testing.T, host *http.Client, seats int, visibility string) string {
	t.Helper()
	var out CreateTableResponse
	if st := call(t, host, "POST", s.URL+"/api/tables", walletReq(seats, visibility), &out); st != 201 {
		t.Fatalf("create: %d", st)
	}
	return out.Code
}

func (s *accountServer) sitWallet(t *testing.T, c *http.Client, code string, amount int64, out any) int {
	t.Helper()
	return call(t, c, "POST", s.URL+"/api/tables/"+code+"/seat", SeatRequest{Amount: amount}, out)
}

func TestWalletTableHTTP(t *testing.T) {
	s := newAccountServer(t)
	ana, bia, guest := s.player(t, "Ana"), s.player(t, "Bia"), s.client(t)
	tables := s.URL + "/api/tables"

	wantError(t, guest, "POST", tables, walletReq(4, "private"), 401, "account_required")
	bad := walletReq(4, "private")
	bad.ChipKind = "gold"
	wantError(t, ana, "POST", tables, bad, 400, "invalid_chip_kind")
	bad = walletReq(4, "private")
	bad.Bots, bad.BotLevel = 1, "easy"
	wantError(t, ana, "POST", tables, bad, 400, "bots_not_allowed")

	code := s.walletTable(t, ana, 4, "public")
	seat := tables + "/" + code + "/seat"
	var sum TableSummary
	if st := call(t, bia, "GET", tables+"/"+code, nil, &sum); st != 200 || sum.ChipKind != "wallet" || sum.BuyIn == nil || *sum.BuyIn != (BuyIn{Min: 2000, Max: 5000}) {
		t.Fatalf("summary: %d %+v", st, sum)
	}
	wantError(t, guest, "POST", seat, SeatRequest{Amount: 5000}, 401, "account_required")
	wantError(t, bia, "POST", seat, SeatRequest{Amount: 1999}, 400, "invalid_buy_in")
	wantError(t, bia, "POST", seat, SeatRequest{Amount: 5001}, 400, "invalid_buy_in")

	for range 2 { // the second answer is the same seat, with no new charge
		var out SeatResponse
		if st := s.sitWallet(t, bia, code, 5000, &out); st != 200 || out.Seat != 0 {
			t.Fatalf("sit: %d %+v", st, out)
		}
	}
	if me := s.me(t, bia); me.Balance != 10000 || me.InPlay == nil || *me.InPlay != (InPlay{Code: code, Name: "Contas", Stack: 5000}) {
		t.Fatalf("me = %+v", me)
	}

	// One table at a time: another wallet table, or a public one as a guest.
	private := s.walletTable(t, ana, 4, "private")
	if e := wantError(t, bia, "POST", tables+"/"+private+"/seat", SeatRequest{Amount: 5000}, 409, "seated_elsewhere"); e.Table.Code != code {
		t.Fatalf("elsewhere = %+v", e.Table)
	}
	var open CreateTableResponse
	if st := call(t, guest, "POST", tables, publicReq("Aberta"), &open); st != 201 {
		t.Fatalf("public table: %d", st)
	}
	wantError(t, bia, "POST", tables+"/"+open.Code+"/seat", SeatRequest{Nickname: "Bia"}, 409, "seated_elsewhere")

	// The list says which chips each table uses.
	dial(t, s.testServer, bia, code).read()
	seatAt(t, s.testServer, guest, open.Code, "Zé")
	dial(t, s.testServer, guest, open.Code).read()
	var list OpenTablesResponse
	call(t, guest, "GET", tables, nil, &list)
	kinds := map[string]string{}
	for _, o := range list.Tables {
		kinds[o.Code] = o.ChipKind
	}
	if len(kinds) != 2 || kinds[code] != "wallet" || kinds[open.Code] != "table" {
		t.Fatalf("list = %+v", list)
	}
}

// Leaving and coming back, and running out of chips in the wallet.
func TestWalletReturnAndFunds(t *testing.T) {
	s := newAccountServer(t)
	ana := s.player(t, "Ana")
	code := s.walletTable(t, ana, 4, "private")
	seat := s.URL + "/api/tables/" + code + "/seat"
	s.sitWallet(t, ana, code, 3000, nil)
	w := dial(t, s.testServer, ana, code)
	m, _ := w.read()
	w.send(ClientMessage{Type: "leave", ActionSeq: seq(m)})
	waitFor(t, func() bool { return s.me(t, ana).Balance == 15000 })
	if e := wantError(t, ana, "POST", seat, SeatRequest{Amount: 2999}, 409, "return_stack"); e.Min != 3000 || e.ForMs <= 0 || e.ForMs > 30*60*1000 {
		t.Fatalf("return = %+v", e)
	}
	var sum TableSummary
	if call(t, ana, "GET", s.URL+"/api/tables/"+code, nil, &sum); sum.BuyIn.Min != 3000 || sum.BuyIn.Max != 5000 || sum.BuyIn.ReturnForMs <= 0 {
		t.Fatalf("buy-in = %+v", sum.BuyIn)
	}

	big := walletReq(2, "private")
	big.SmallBlind, big.BigBlind = 100, 200
	var out CreateTableResponse
	call(t, ana, "POST", s.URL+"/api/tables", big, &out)
	wantError(t, ana, "POST", s.URL+"/api/tables/"+out.Code+"/seat", SeatRequest{Amount: 16000}, 409, "insufficient_funds")
	if s.me(t, ana).Balance != 15000 {
		t.Fatal("a refused buy-in changed the balance")
	}
}

// Many requests at the same moment, at two tables, sit and charge once; many
// to leave pay back once.
func TestWalletConcurrentSitAndLeave(t *testing.T) {
	s := newAccountServer(t)
	ana := s.player(t, "Ana")
	codes := []string{s.walletTable(t, ana, 4, "private"), s.walletTable(t, ana, 4, "private")}
	var wg sync.WaitGroup
	for i := range 16 {
		wg.Go(func() {
			resp, err := ana.Post(s.URL+"/api/tables/"+codes[i%2]+"/seat", "application/json", strings.NewReader(`{"amount":5000}`))
			if err != nil {
				t.Error(err)
				return
			}
			_ = resp.Body.Close()
			if resp.StatusCode != 200 && resp.StatusCode != 409 {
				t.Errorf("sit: %d", resp.StatusCode)
			}
		})
	}
	wg.Wait()
	me := s.me(t, ana)
	if me.Balance != 10000 || me.InPlay == nil || me.InPlay.Stack != 5000 {
		t.Fatalf("after sitting: %+v", me)
	}

	socks := make([]*wsClient, 4)
	leave := make([]ClientMessage, len(socks))
	for i := range socks {
		socks[i] = dial(t, s.testServer, ana, me.InPlay.Code)
		m, _ := socks[i].read()
		leave[i] = ClientMessage{Type: "leave", ActionSeq: seq(m)}
	}
	for i := range socks {
		wg.Go(func() { socks[i].send(leave[i]) })
	}
	wg.Wait()
	waitFor(t, func() bool { return s.me(t, ana).Balance == 15000 })
	var page WalletEntriesResponse
	call(t, ana, "GET", s.URL+"/api/wallet/entries", nil, &page)
	kinds := make([]string, len(page.Entries))
	for i, e := range page.Entries {
		kinds[i] = e.Kind
	}
	if !slices.Equal(kinds, []string{"table_cash_out", "table_buy_in", "welcome"}) {
		t.Fatalf("entries = %v", kinds)
	}
}

// The answer of the database is lost: repeating the request charges once.
func TestWalletSeatTryAgain(t *testing.T) {
	s := newAccountServer(t)
	ana := s.player(t, "Ana")
	code := s.walletTable(t, ana, 4, "private")
	s.store.set(true)
	for range 2 {
		wantError(t, ana, "POST", s.URL+"/api/tables/"+code+"/seat", SeatRequest{Amount: 5000}, 503, "try_again")
	}
	s.store.set(false)
	if st := s.sitWallet(t, ana, code, 5000, nil); st != 200 {
		t.Fatalf("after the database is back: %d", st)
	}
	if me := s.me(t, ana); me.Balance != 10000 || me.InPlay.Stack != 5000 {
		t.Fatalf("me = %+v", me)
	}
}

func TestWalletSocket(t *testing.T) {
	s := newAccountServer(t)
	ana, bia := s.player(t, "Ana"), s.player(t, "Bia")
	code := s.walletTable(t, ana, 3, "private")
	s.sitWallet(t, ana, code, 5000, nil)
	if st := dial(t, s.testServer, s.client(t), code).closeStatus(); st != 4401 {
		t.Fatalf("guest: %d", st)
	}
	if st := dial(t, s.testServer, bia, code).closeStatus(); st != 4403 {
		t.Fatalf("not seated: %d", st)
	}
	wa := dial(t, s.testServer, ana, code)
	m, _ := wa.read()
	if tb := m["table"].(map[string]any); tb["chipKind"] != "wallet" || tb["closing"] != false || tb["saving"] != false {
		t.Fatalf("table = %+v", tb)
	}
	for _, tt := range []struct {
		msg    ClientMessage
		reason string
	}{
		{ClientMessage{Type: "add_bot", Seat: 1, Level: "easy"}, "bots_not_allowed"},
		{ClientMessage{Type: "rebuy", Amount: 5000}, "not_allowed_now"},
	} {
		tt.msg.ActionSeq = seq(m)
		wa.send(tt.msg)
		if r := wa.readType("action_rejected"); r["reason"] != tt.reason {
			t.Fatalf("%s: %v", tt.msg.Type, r["reason"])
		}
	}

	// The same account in another device has the same seat; signing out here
	// closes only this session, and the seat stays.
	phone := s.client(t)
	s.signIn(t, phone, "ana", "/")
	wp := dial(t, s.testServer, phone, code)
	if m, _ := wp.read(); m["you"].(map[string]any)["seat"] != float64(0) {
		t.Fatalf("phone: %+v", m["you"])
	}
	if st := call(t, ana, "POST", s.URL+"/api/auth/logout", nil, nil); st != 204 {
		t.Fatalf("logout: %d", st)
	}
	if st := wa.closeStatus(); st != 4401 {
		t.Fatalf("socket of the ended session: %d", st)
	}
	s.sitWallet(t, bia, code, 5000, nil)
	if m := wp.readType("table_state"); m["type"] == nil {
		t.Fatal("the other device was dropped")
	}

	// Closing waits for the end of the hand that is running.
	var state map[string]any
	for state == nil || state["table"].(map[string]any)["phase"] != "playing" {
		state = wp.readType("table_state")
	}
	wp.send(ClientMessage{Type: "close_table", ActionSeq: seq(state)})
	state = wp.readType("table_state")
	if tb := state["table"].(map[string]any); tb["closing"] != true || tb["phase"] != "playing" {
		t.Fatalf("after close_table: %+v", tb)
	}
}

// No message about a wallet table has a card, e-mail, balance or account id
// that is not of its reader.
func TestLeakWalletTable(t *testing.T) {
	s := newAccountServer(t)
	names := []string{"Ana", "Bia", "Caio"}
	var clients []*http.Client
	var socks []*wsClient
	code := ""
	for i, n := range names {
		c := s.player(t, n)
		if i == 0 {
			code = s.walletTable(t, c, 3, "private")
		}
		s.sitWallet(t, c, code, int64(3000+i), nil)
		clients = append(clients, c)
		socks = append(socks, dial(t, s.testServer, c, code))
	}
	// Balances left in the wallets: 12000, 11999 and 11998.
	secrets := []string{"example.com", "google-", "acct", `"email"`, `"balance"`, `"accountId"`, "11999", "11998", "12000"}
	// Each socket keeps all it got; whoever has the turn checks or calls.
	inboxes := make([]*wsInbox, len(socks))
	for i, w := range socks {
		inboxes[i] = &wsInbox{}
		go inboxes[i].fill(w.conn)
	}
	acted := map[int64]bool{}
	waitFor(t, func() bool {
		for i, in := range inboxes {
			m := in.last()
			if m == nil {
				continue
			}
			if m["table"].(map[string]any)["handSeq"].(float64) > 2 {
				return true
			}
			legal, _ := m["you"].(map[string]any)["legal"].(map[string]any)
			if legal == nil || acted[seq(m)] {
				continue
			}
			acted[seq(m)] = true
			action := "call"
			if slices.Contains(legal["types"].([]any), any("check")) {
				action = "check"
			}
			socks[i].send(ClientMessage{Type: "player_action", ActionSeq: seq(m), Action: action})
		}
		return false
	})
	for i, in := range inboxes {
		for _, js := range in.all() {
			for _, secret := range secrets {
				if strings.Contains(js, secret) {
					t.Fatalf("message to %s has %q: %s", names[i], secret, js)
				}
			}
			var m map[string]any
			if err := json.Unmarshal([]byte(js), &m); err != nil {
				t.Fatal(err)
			}
			checkForeignCards(t, m, js)
		}
	}
	for i := range clients {
		_, body := raw(t, clients[i], "GET", s.URL+"/api/tables/"+code, nil)
		for _, secret := range secrets {
			if strings.Contains(body, secret) {
				t.Fatalf("summary has %q: %s", secret, body)
			}
		}
	}
}

// wsInbox keeps the messages of a socket.
type wsInbox struct {
	mu   sync.Mutex
	msgs []string
}

func (in *wsInbox) fill(c *websocket.Conn) {
	for {
		_, b, err := c.Read(context.Background())
		if err != nil {
			return
		}
		in.mu.Lock()
		in.msgs = append(in.msgs, string(b))
		in.mu.Unlock()
	}
}

func (in *wsInbox) all() []string {
	in.mu.Lock()
	defer in.mu.Unlock()
	return slices.Clone(in.msgs)
}

// last returns the newest table_state, nil before the first.
func (in *wsInbox) last() (m map[string]any) {
	if all := in.all(); len(all) > 0 {
		_ = json.Unmarshal([]byte(all[len(all)-1]), &m)
	}
	return m
}

// checkForeignCards fails if js has a card besides the reader's own, the
// board and those of the result.
func checkForeignCards(t *testing.T, m map[string]any, js string) {
	t.Helper()
	visible := map[string]bool{}
	add := func(v any) {
		cs, _ := v.([]any)
		for _, c := range cs {
			visible[c.(string)] = true
		}
	}
	add(m["you"].(map[string]any)["holeCards"])
	if h, _ := m["hand"].(map[string]any); h != nil {
		add(h["board"])
		if r, _ := h["result"].(map[string]any); r != nil {
			for _, sh := range r["shown"].([]any) {
				add(sh.(map[string]any)["holeCards"])
			}
		}
	}
	for _, c := range card.NewOrderedDeck() {
		if !visible[c.String()] && containsCard(js, c) {
			t.Fatalf("leaks %s: %s", c, js)
		}
	}
}
