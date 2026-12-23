package transport

import (
	"net/http"
	"strings"
	"testing"
)

func TestCreateAccountErrors(t *testing.T) {
	s := newAccountServer(t)
	s.player(t, "Ana")
	url := s.URL + "/api/account"
	c := s.client(t)
	wantError(t, c, "POST", url, NicknameRequest{Nickname: "Bia"}, 401, "signup_expired")
	s.signIn(t, c, "bia", "/")
	wantError(t, c, "POST", url, NicknameRequest{Nickname: "  "}, 400, "invalid_nickname")
	wantError(t, c, "POST", url, NicknameRequest{Nickname: "Droga"}, 400, "blocked_nickname")
	wantError(t, c, "POST", url, NicknameRequest{Nickname: "ÀNA"}, 409, "nickname_in_use")
	if n := s.rows(t, "accounts"); n != 1 {
		t.Fatalf("%d accounts", n)
	}

	// The same person in two tabs: the second gets the account of the first.
	tab := s.client(t)
	s.signIn(t, tab, "bia", "/")
	if st := call(t, c, "POST", url, NicknameRequest{Nickname: "Bia"}, nil); st != 201 {
		t.Fatalf("create: %d", st)
	}
	var me Me
	if st := call(t, tab, "POST", url, NicknameRequest{Nickname: "Outra"}, &me); st != 200 || me.Account.Nickname != "Bia" || me.Balance != 15000 {
		t.Fatalf("second tab: %d %+v", st, me)
	}
}

func TestRenameAndDeleteAccount(t *testing.T) {
	s := newAccountServer(t)
	ana := s.player(t, "Ana")
	s.player(t, "Bia")
	url := s.URL + "/api/account"
	wantError(t, s.client(t), "PATCH", url, NicknameRequest{Nickname: "X"}, 401, "signed_out")
	wantError(t, ana, "PATCH", url, NicknameRequest{Nickname: "bia"}, 409, "nickname_in_use")
	wantError(t, ana, "PATCH", url, NicknameRequest{Nickname: "1234567890123"}, 400, "invalid_nickname")
	var me Me
	if st := call(t, ana, "PATCH", url, NicknameRequest{Nickname: " Aninha "}, &me); st != 200 || me.Account.Nickname != "Aninha" {
		t.Fatalf("rename: %d %+v", st, me)
	}

	code := s.walletTable(t, ana, 4, "private")
	if st := s.sitWallet(t, ana, code, 5000, nil); st != 200 {
		t.Fatalf("sit: %d", st)
	}
	if e := wantError(t, ana, "PATCH", url, NicknameRequest{Nickname: "X"}, 409, "seated"); e.Table == nil || e.Table.Code != code {
		t.Fatalf("table = %+v", e.Table)
	}
	wantError(t, ana, "DELETE", url, DeleteAccountRequest{Confirm: true}, 409, "seated")
	w := dial(t, s.testServer, ana, code)
	m, _ := w.read()
	w.send(ClientMessage{Type: "leave", ActionSeq: seq(m)})
	waitFor(t, func() bool { return s.me(t, ana).InPlay == nil })

	wantError(t, ana, "DELETE", url, DeleteAccountRequest{}, 400, "invalid_request")
	if st := call(t, ana, "DELETE", url, DeleteAccountRequest{Confirm: true}, nil); st != 204 {
		t.Fatalf("delete: %d", st)
	}
	if _, body := raw(t, ana, "GET", s.URL+"/api/me", nil); strings.TrimSpace(body) != `{"account":null}` {
		t.Fatalf("me after deleting: %s", body)
	}
	bia := s.client(t)
	s.signIn(t, bia, "bia", "/")
	if st := s.sitWallet(t, bia, code, 5000, nil); st != 200 {
		t.Fatalf("Bia sits: %d", st)
	}
	m, js := dial(t, s.testServer, bia, code).read()
	row := m["scoreboard"].([]any)[1].(map[string]any)
	if row["isDeleted"] != true && m["scoreboard"].([]any)[0].(map[string]any)["isDeleted"] != true || strings.Contains(js, "Aninha") {
		t.Fatalf("the scoreboard still has the name: %s", js)
	}
}

func TestOtherSitesCannotWrite(t *testing.T) {
	s := newAccountServer(t)
	ana := s.player(t, "Ana")
	for _, header := range []struct{ key, value string }{{"Origin", "https://evil.example"}, {"Sec-Fetch-Site", "cross-site"}} {
		req, _ := http.NewRequest("DELETE", s.URL+"/api/account", strings.NewReader(`{"confirm":true}`))
		req.Header.Set(header.key, header.value)
		resp, err := ana.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		_ = resp.Body.Close()
		if resp.StatusCode != 403 {
			t.Errorf("%s: %d", header.key, resp.StatusCode)
		}
	}
	if s.me(t, ana).Account.Nickname != "Ana" {
		t.Fatal("the account is gone")
	}
}
