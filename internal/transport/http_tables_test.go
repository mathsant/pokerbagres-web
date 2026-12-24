package transport

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/mathsant/pokerbagres-web/internal/account"
	"github.com/mathsant/pokerbagres-web/internal/table"
	"github.com/mathsant/pokerbagres-web/internal/table/tabletest"
)

var testSecret = []byte("0123456789abcdef0123456789abcdef")

type testServer struct {
	*httptest.Server
	reg *table.Registry
}

func newTestServer(t *testing.T) *testServer {
	t.Helper()
	return newTestServerWith(t, fastRules())
}

func newTestServerWith(t *testing.T, rules table.Rules) *testServer {
	t.Helper()
	reg := table.NewRegistry(tabletest.NewMemStore(), rules, table.CryptoShuffle, discard)
	static := fstest.MapFS{"index.html": {Data: []byte("<!doctype html><title>PokerBagres</title>")}, "assets/app.js": {Data: []byte("1")}}
	h := Router(Deps{
		Registry: reg, Rules: rules, CookieSecret: testSecret, Log: discard,
		Ping: func(context.Context) error { return nil }, Static: fs.FS(static),
	})
	srv := httptest.NewServer(h)
	t.Cleanup(func() {
		srv.Close()
		reg.Shutdown(context.Background())
	})
	return &testServer{Server: srv, reg: reg}
}

// client is one browser: it keeps its cookies.
func (s *testServer) client(t *testing.T) *http.Client {
	t.Helper()
	jar, _ := cookiejar.New(nil)
	return &http.Client{Jar: jar}
}

func call(t *testing.T, c *http.Client, method, url string, body any, out any) int {
	t.Helper()
	var r *bytes.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		r = bytes.NewReader(b)
	} else {
		r = bytes.NewReader(nil)
	}
	req, _ := http.NewRequest(method, url, r)
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	if out != nil {
		if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
			t.Fatalf("%s %s: decode: %v", method, url, err)
		}
	}
	return resp.StatusCode
}

func createTable(t *testing.T, s *testServer, c *http.Client, seats int) string {
	t.Helper()
	var out CreateTableResponse
	if st := call(t, c, "POST", s.URL+"/api/tables", CreateTableRequest{Name: "Mesa de terça", SmallBlind: 25, BigBlind: 50, Seats: seats}, &out); st != 201 {
		t.Fatalf("create: %d", st)
	}
	return out.Code
}

func TestConfigEndpoint(t *testing.T) {
	s := newTestServer(t)
	var cfg ConfigResponse
	if st := call(t, http.DefaultClient, "GET", s.URL+"/api/config", nil, &cfg); st != 200 {
		t.Fatalf("status %d", st)
	}
	if len(cfg.BlindOptions) != 4 || cfg.BlindOptions[1] != (BlindOption{25, 50}) || cfg.MinSeats != 2 || cfg.MaxSeats != 6 || cfg.StartingStackBB != 100 {
		t.Fatalf("config = %+v", cfg)
	}
}

func TestCreateTable(t *testing.T) {
	s := newTestServer(t)
	c := s.client(t)
	var out CreateTableResponse
	st := call(t, c, "POST", s.URL+"/api/tables", CreateTableRequest{Name: "Mesa", SmallBlind: 25, BigBlind: 50, Seats: 6}, &out)
	if st != 201 || len(out.Code) != 8 || out.InviteURL != s.URL+"/m/"+out.Code {
		t.Fatalf("create: %d %+v", st, out)
	}
	u, _ := http.NewRequest("GET", s.URL, nil)
	cookies := c.Jar.Cookies(u.URL)
	if len(cookies) != 1 || cookies[0].Name != account.CookieName {
		t.Fatalf("cookies = %v", cookies)
	}
	var sum TableSummary
	call(t, c, "GET", s.URL+"/api/tables/"+out.Code, nil, &sum)
	if !sum.You.IsHost || sum.You.Seated {
		t.Fatalf("creator: %+v", sum.You)
	}

	tests := []struct {
		name string
		req  CreateTableRequest
		code string
	}{
		{"empty name", CreateTableRequest{Name: " ", SmallBlind: 25, BigBlind: 50, Seats: 6}, "invalid_name"},
		{"bad blinds", CreateTableRequest{Name: "x", SmallBlind: 25, BigBlind: 75, Seats: 6}, "invalid_blinds"},
		{"bad seats", CreateTableRequest{Name: "x", SmallBlind: 25, BigBlind: 50, Seats: 8}, "invalid_seats"},
	}
	for _, tt := range tests {
		var e ErrorResponse
		if st := call(t, c, "POST", s.URL+"/api/tables", tt.req, &e); st != 400 || e.Error != tt.code {
			t.Errorf("%s: %d %+v", tt.name, st, e)
		}
	}
}

func TestGetTable(t *testing.T) {
	s := newTestServer(t)
	host := s.client(t)
	code := createTable(t, s, host, 3)
	guestC := s.client(t)
	call(t, host, "POST", s.URL+"/api/tables/"+code+"/seat", SeatRequest{Nickname: "Matheus"}, nil)

	var sum TableSummary
	lower := strings.ToLower(code[:4]) + "-" + strings.ToLower(code[4:])
	if st := call(t, guestC, "GET", s.URL+"/api/tables/"+lower, nil, &sum); st != 200 {
		t.Fatalf("status %d", st)
	}
	if sum.Code != code || sum.Name != "Mesa de terça" || sum.SeatCount != 3 || sum.Occupied != 1 ||
		sum.StartingStack != 5000 || sum.HostNickname == nil || *sum.HostNickname != "Matheus" ||
		sum.You.IsHost || sum.You.Seated || len(sum.Players) != 1 {
		t.Fatalf("summary = %+v", sum)
	}

	var e ErrorResponse
	if st := call(t, guestC, "GET", s.URL+"/api/tables/ZZZZZZZZ", nil, &e); st != 404 || e.Error != "table_not_found" {
		t.Fatalf("missing: %d %+v", st, e)
	}
	if st := call(t, guestC, "GET", s.URL+"/api/tables/bad!", nil, &e); st != 404 || e.Error != "table_not_found" {
		t.Fatalf("invalid code: %d %+v", st, e)
	}

	closeTable(t, s, host, code)
	e = ErrorResponse{}
	if st := call(t, guestC, "GET", s.URL+"/api/tables/"+code, nil, &e); st != 410 || e.Error != "table_closed" || len(e.Scoreboard) != 1 {
		t.Fatalf("closed: %d %+v", st, e)
	}
}

func TestSeat(t *testing.T) {
	// Short clocks: the removal waits for the end of the running hand.
	rules := fastRules()
	rules.TurnTime, rules.ReserveTime = 20*time.Millisecond, 20*time.Millisecond
	s := newTestServerWith(t, rules)
	host := s.client(t)
	code := createTable(t, s, host, 2)
	url := s.URL + "/api/tables/" + code + "/seat"

	var seat SeatResponse
	if st := call(t, host, "POST", url, SeatRequest{Nickname: "Ana"}, &seat); st != 200 || seat.Seat != 0 {
		t.Fatalf("host sits: %d %+v", st, seat)
	}
	if st := call(t, host, "POST", url, SeatRequest{Nickname: "Ana"}, &seat); st != 200 || seat.Seat != 0 {
		t.Fatalf("again: %d %+v", st, seat)
	}
	bia := s.client(t)
	tests := []struct {
		name   string
		nick   string
		status int
		code   string
	}{
		{"invalid nickname", "", 400, "invalid_nickname"},
		{"nickname taken", " ANA", 409, "nickname_taken"},
	}
	for _, tt := range tests {
		var e ErrorResponse
		if st := call(t, bia, "POST", url, SeatRequest{Nickname: tt.nick}, &e); st != tt.status || e.Error != tt.code {
			t.Errorf("%s: %d %+v", tt.name, st, e)
		}
	}
	if st := call(t, bia, "POST", url, SeatRequest{Nickname: "Bia"}, &seat); st != 200 || seat.Seat != 1 {
		t.Fatalf("Bia sits: %d %+v", st, seat)
	}
	var sum TableSummary
	call(t, bia, "GET", s.URL+"/api/tables/"+code, nil, &sum)
	if !sum.You.Seated {
		t.Fatal("Bia not seated by cookie")
	}
	var e ErrorResponse
	if st := call(t, s.client(t), "POST", url, SeatRequest{Nickname: "Caio"}, &e); st != 409 || e.Error != "table_full" {
		t.Fatalf("full: %d %+v", st, e)
	}
	if st := call(t, bia, "POST", s.URL+"/api/tables/ZZZZZZZZ/seat", SeatRequest{Nickname: "Bia"}, &e); st != 404 {
		t.Fatalf("missing: %d", st)
	}

	// Removed: Bia is taken off by the host and cannot sit again.
	tbl, _ := s.reg.Get(context.Background(), code)
	v := viewOf(t, tbl, hostGuest(t, s, host))
	if err := tbl.Do(context.Background(), hostGuest(t, s, host), table.RemovePlayer{ActionSeq: v.StateSeq, Seat: 1}); err != nil {
		t.Fatal(err)
	}
	waitFor(t, func() bool {
		var sum TableSummary
		call(t, bia, "GET", s.URL+"/api/tables/"+code, nil, &sum)
		return sum.You.Removed
	})
	if st := call(t, bia, "POST", url, SeatRequest{Nickname: "Bia"}, &e); st != 403 || e.Error != "removed" {
		t.Fatalf("removed: %d %+v", st, e)
	}

	closeTable(t, s, host, code)
	if st := call(t, s.client(t), "POST", url, SeatRequest{Nickname: "Duda"}, &e); st != 410 || e.Error != "table_closed" {
		t.Fatalf("closed: %d %+v", st, e)
	}
}

func TestStaticAndHealth(t *testing.T) {
	s := newTestServer(t)
	for _, path := range []string{"/", "/m/ABCDEFGH", "/new"} {
		resp, err := http.Get(s.URL + path)
		if err != nil {
			t.Fatal(err)
		}
		var b bytes.Buffer
		_, _ = b.ReadFrom(resp.Body)
		_ = resp.Body.Close()
		if resp.StatusCode != 200 || !strings.Contains(b.String(), "PokerBagres") {
			t.Fatalf("%s: %d %q", path, resp.StatusCode, b.String())
		}
	}
	resp, _ := http.Get(s.URL + "/assets/app.js")
	_ = resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatalf("asset: %d", resp.StatusCode)
	}
	resp, _ = http.Get(s.URL + "/healthz")
	_ = resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatalf("healthz: %d", resp.StatusCode)
	}
	resp, _ = http.Get(s.URL + "/api/nothing")
	_ = resp.Body.Close()
	if resp.StatusCode != 404 {
		t.Fatalf("unknown api route: %d", resp.StatusCode)
	}
}

// hostGuest reads the guest id from a client's cookie.
func hostGuest(t *testing.T, s *testServer, c *http.Client) account.GuestID {
	t.Helper()
	req, _ := http.NewRequest("GET", s.URL, nil)
	for _, ck := range c.Jar.Cookies(req.URL) {
		if ck.Name == account.CookieName {
			id, err := account.Verify(ck.Value, testSecret)
			if err != nil {
				t.Fatal(err)
			}
			return id
		}
	}
	t.Fatal("no guest cookie")
	return ""
}

func viewOf(t *testing.T, tbl *table.Table, g account.GuestID) table.TableView {
	t.Helper()
	ch, done, err := tbl.Connect(context.Background(), g)
	if err != nil {
		t.Fatal(err)
	}
	defer done()
	return (<-ch).(table.TableView)
}

// closeTable closes the table as its (seated) host would.
func closeTable(t *testing.T, s *testServer, host *http.Client, code string) {
	t.Helper()
	tbl, err := s.reg.Get(context.Background(), code)
	if err != nil {
		t.Fatal(err)
	}
	g := hostGuest(t, s, host)
	err = tbl.Do(context.Background(), g, table.CloseTable{ActionSeq: viewOf(t, tbl, g).StateSeq})
	if err != nil && !errors.Is(err, table.ErrClosed) {
		t.Fatal(err)
	}
	waitFor(t, func() bool {
		_, err := s.reg.Get(context.Background(), code)
		return errors.Is(err, table.ErrClosed)
	})
}

func waitFor(t *testing.T, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for !cond() {
		if time.Now().After(deadline) {
			t.Fatal("condition not met in time")
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func TestTablesWithBotsHTTP(t *testing.T) {
	s := newTestServer(t)
	var cfg ConfigResponse
	call(t, http.DefaultClient, "GET", s.URL+"/api/config", nil, &cfg)
	if strings.Join(cfg.BotLevels, ",") != "easy,medium,hard" || cfg.BotStackBB != 100 {
		t.Fatalf("config = %+v", cfg)
	}

	ana, bia, caio := s.client(t), s.client(t), s.client(t)
	for _, tt := range []struct {
		name string
		req  CreateTableRequest
		code string
	}{
		{"bots fill the table", CreateTableRequest{Name: "x", SmallBlind: 25, BigBlind: 50, Seats: 2, Bots: 2, BotLevel: "easy"}, "invalid_bots"},
		{"negative bots", CreateTableRequest{Name: "x", SmallBlind: 25, BigBlind: 50, Seats: 2, Bots: -1}, "invalid_bots"},
		{"bad level", CreateTableRequest{Name: "x", SmallBlind: 25, BigBlind: 50, Seats: 2, Bots: 1, BotLevel: "expert"}, "invalid_level"},
	} {
		var e ErrorResponse
		if st := call(t, ana, "POST", s.URL+"/api/tables", tt.req, &e); st != 400 || e.Error != tt.code {
			t.Errorf("%s: %d %+v", tt.name, st, e)
		}
	}

	var created CreateTableResponse
	if st := call(t, ana, "POST", s.URL+"/api/tables", CreateTableRequest{Name: "Mesa", SmallBlind: 25, BigBlind: 50, Seats: 2, Bots: 1, BotLevel: "medium"}, &created); st != 201 {
		t.Fatalf("create with bots: %d", st)
	}
	url := s.URL + "/api/tables/" + created.Code
	var sum TableSummary
	call(t, bia, "GET", url, nil, &sum)
	if sum.Occupied != 1 || !sum.CanSit || sum.ReplacesBot || len(sum.Players) != 1 || !sum.Players[0].IsBot {
		t.Fatalf("summary with a free seat = %+v", sum)
	}

	var seat SeatResponse
	if st := call(t, ana, "POST", url+"/seat", SeatRequest{Nickname: "Ana"}, &seat); st != 200 || seat.Seat != 1 || seat.Waiting {
		t.Fatalf("Ana: %d %+v", st, seat)
	}
	call(t, bia, "GET", url, nil, &sum)
	if !sum.CanSit || !sum.ReplacesBot {
		t.Fatalf("full with a bot = %+v", sum)
	}
	if st := call(t, bia, "POST", url+"/seat", SeatRequest{Nickname: "Bia"}, &seat); st != 200 || seat.Seat != -1 || !seat.Waiting {
		t.Fatalf("Bia: %d %+v", st, seat)
	}
	call(t, bia, "GET", url, nil, &sum)
	if !sum.You.Waiting || sum.You.Seated {
		t.Fatalf("Bia waiting: %+v", sum.You)
	}
	var e ErrorResponse
	if st := call(t, caio, "POST", url+"/seat", SeatRequest{Nickname: "Caio"}, &e); st != 409 || e.Error != "table_full" {
		t.Fatalf("Caio: %d %+v", st, e)
	}
}

func publicRules() table.Rules {
	r := fastRules()
	r.PublicTables = true
	r.BlockedTerms = []string{"droga"}
	return r
}

func publicReq(name string) CreateTableRequest {
	return CreateTableRequest{Name: name, SmallBlind: 25, BigBlind: 50, Seats: 6, Visibility: "public"}
}

// raw returns the status and the whole body, to look for what must not be there.
func raw(t *testing.T, c *http.Client, method, url string, body any) (int, string) {
	t.Helper()
	b, _ := json.Marshal(body)
	req, _ := http.NewRequest(method, url, bytes.NewReader(b))
	resp, err := c.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	var buf bytes.Buffer
	_, _ = buf.ReadFrom(resp.Body)
	return resp.StatusCode, buf.String()
}

func TestPublicTablesOff(t *testing.T) {
	s := newTestServer(t)
	c := s.client(t)
	var cfg ConfigResponse
	call(t, c, "GET", s.URL+"/api/config", nil, &cfg)
	if cfg.PublicTables {
		t.Fatal("config says public tables are on")
	}
	var e ErrorResponse
	if st := call(t, c, "GET", s.URL+"/api/tables", nil, &e); st != 403 || e.Error != "public_tables_disabled" {
		t.Fatalf("list: %d %+v", st, e)
	}
	if st := call(t, c, "POST", s.URL+"/api/tables", publicReq("Mesa"), &e); st != 403 || e.Error != "public_tables_disabled" {
		t.Fatalf("create: %d %+v", st, e)
	}
	createTable(t, s, c, 2) // private ones work
}

func TestPublicTablesHTTP(t *testing.T) {
	s := newTestServerWith(t, publicRules())
	ana, bia := s.client(t), s.client(t)
	var cfg ConfigResponse
	call(t, ana, "GET", s.URL+"/api/config", nil, &cfg)
	if !cfg.PublicTables {
		t.Fatal("config says public tables are off")
	}
	if st, body := raw(t, bia, "GET", s.URL+"/api/tables", nil); st != 200 || strings.TrimSpace(body) != `{"tables":[]}` {
		t.Fatalf("empty list: %d %s", st, body)
	}

	bad := publicReq("Mesa")
	bad.Visibility = "friends"
	for _, tt := range []struct {
		req    CreateTableRequest
		status int
		code   string
	}{
		{bad, 400, "invalid_visibility"},
		{publicReq("Mesa da Dr0ga"), 400, "blocked_name"},
	} {
		st, body := raw(t, ana, "POST", s.URL+"/api/tables", tt.req)
		if st != tt.status || strings.TrimSpace(body) != `{"error":"`+tt.code+`"}` {
			t.Fatalf("%s: %d %s", tt.code, st, body)
		}
	}
	var created CreateTableResponse
	if st := call(t, ana, "POST", s.URL+"/api/tables", publicReq("Aberta"), &created); st != 201 {
		t.Fatalf("create: %d", st)
	}
	var e ErrorResponse
	if st := call(t, ana, "POST", s.URL+"/api/tables", publicReq("Outra"), &e); st != 409 || e.Error != "guest_table_limit" {
		t.Fatalf("guest limit: %d %+v", st, e)
	}
	private := createTable(t, s, ana, 4) // not limited, and never listed

	url := s.URL + "/api/tables/" + created.Code
	seatAt(t, s, ana, created.Code, "Ana")
	seatAt(t, s, ana, private, "Ana")
	dial(t, s, ana, created.Code)
	dial(t, s, ana, private)
	var list OpenTablesResponse
	waitFor(t, func() bool {
		call(t, bia, "GET", s.URL+"/api/tables", nil, &list)
		return len(list.Tables) > 0
	})
	want := OpenTable{Code: created.Code, Name: "Aberta", SmallBlind: 25, BigBlind: 50, SeatCount: 6, People: 1, CanSit: true, ChipKind: "table"}
	if len(list.Tables) != 1 || list.Tables[0] != want {
		t.Fatalf("list = %+v", list.Tables)
	}

	var sum TableSummary
	call(t, bia, "GET", url, nil, &sum)
	if sum.Visibility != "public" || sum.HostNickname != nil || sum.You.LostSeat {
		t.Fatalf("summary = %+v", sum)
	}
	call(t, bia, "GET", s.URL+"/api/tables/"+private, nil, &sum)
	if sum.Visibility != "private" || sum.HostNickname == nil {
		t.Fatalf("private summary = %+v", sum)
	}

	st, body := raw(t, bia, "POST", url+"/seat", SeatRequest{Nickname: "DROGA"})
	if st != 400 || strings.TrimSpace(body) != `{"error":"blocked_nickname"}` {
		t.Fatalf("nickname: %d %s", st, body)
	}
	seatAt(t, s, bia, created.Code, "Bia") // no invite needed

	// Bia may not sit at a second public table.
	caio := s.client(t)
	var other CreateTableResponse
	call(t, caio, "POST", s.URL+"/api/tables", publicReq("Segunda"), &other)
	st, body = raw(t, bia, "POST", s.URL+"/api/tables/"+other.Code+"/seat", SeatRequest{Nickname: "Bia"})
	if st != 409 || strings.TrimSpace(body) != `{"error":"seated_elsewhere","table":{"code":"`+created.Code+`","name":"Aberta"}}` {
		t.Fatalf("elsewhere: %d %s", st, body)
	}

	// Nothing public carries who created the table or from where.
	for _, u := range []string{s.URL + "/api/tables", url} {
		_, body := raw(t, bia, "GET", u, nil)
		for _, secret := range []string{"127.0.0.1", string(hostGuest(t, s, ana)), string(hostGuest(t, s, bia))} {
			if strings.Contains(body, secret) {
				t.Fatalf("%s carries %q: %s", u, secret, body)
			}
		}
	}
}

func TestPublicTableAddressLimit(t *testing.T) {
	s := newTestServerWith(t, publicRules())
	for i := range 6 {
		var e ErrorResponse
		st := call(t, s.client(t), "POST", s.URL+"/api/tables", publicReq("Mesa"), &e)
		if i < 5 && st != 201 {
			t.Fatalf("table %d: %d %+v", i, st, e)
		}
		if i == 5 && (st != 429 || e.Error != "address_table_limit") {
			t.Fatalf("sixth table: %d %+v", st, e)
		}
	}
}

func TestPrivateTableAddressLimit(t *testing.T) {
	rules := publicRules()
	rules.PrivateTablesPerAddress = 2
	s := newTestServerWith(t, rules)
	req := CreateTableRequest{Name: "Mesa", SmallBlind: 25, BigBlind: 50, Seats: 6}
	bad := req
	bad.Seats = 8
	// A refused table does not count, and a new browser is not a new address.
	for i, tt := range []struct {
		req    CreateTableRequest
		status int
		code   string
	}{
		{bad, 400, "invalid_seats"},
		{req, 201, ""},
		{bad, 400, "invalid_seats"},
		{req, 201, ""},
		{req, 429, "private_table_limit"},
		{publicReq("Mesa"), 201, ""}, // these have their own limit
	} {
		var e ErrorResponse
		if st := call(t, s.client(t), "POST", s.URL+"/api/tables", tt.req, &e); st != tt.status || e.Error != tt.code {
			t.Fatalf("request %d: %d %+v, want %d %q", i, st, e, tt.status, tt.code)
		}
	}
}

func TestSecurityHeaders(t *testing.T) {
	s := newTestServer(t)
	for _, path := range []string{"/", "/assets/app.js", "/api/config", "/api/nothing"} {
		resp, err := http.Get(s.URL + path)
		if err != nil {
			t.Fatal(err)
		}
		_ = resp.Body.Close()
		h := resp.Header
		if !strings.Contains(h.Get("Content-Security-Policy"), "frame-ancestors 'none'") ||
			h.Get("X-Content-Type-Options") != "nosniff" || h.Get("Referrer-Policy") != "same-origin" {
			t.Errorf("%s: headers = %v", path, h)
		}
	}
}

func TestGoogleLoginOff(t *testing.T) {
	rules := fastRules()
	rules.Accounts = true
	s := newTestServerWith(t, rules)
	var cfg ConfigResponse
	if st := call(t, http.DefaultClient, "GET", s.URL+"/api/config", nil, &cfg); st != 200 || !cfg.Accounts || cfg.GoogleLogin {
		t.Fatalf("config: %d %+v", st, cfg)
	}
	for _, path := range []string{"/api/auth/google", "/api/auth/google/callback"} {
		var e ErrorResponse
		if st := call(t, http.DefaultClient, "GET", s.URL+path, nil, &e); st != 403 || e.Error != "google_login_disabled" {
			t.Errorf("%s: %d %+v", path, st, e)
		}
	}
}
