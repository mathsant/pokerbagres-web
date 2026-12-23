package transport

import (
	"strings"
	"testing"
	"time"
)

// Signing in, failing, playing, leaving and deleting write nothing personal
// to the log (spec 006).
func TestLogHasNoPersonalData(t *testing.T) {
	s := newAccountServer(t)
	ana := s.player(t, "Ana")
	s.google.Tamper = func(claims map[string]any) { claims["aud"] = "other" }
	s.signIn(t, s.client(t), "ana", "/")
	s.google.Tamper = nil
	code := s.walletTable(t, ana, 3, "public")
	s.sitWallet(t, ana, code, 5000, nil)
	w := dial(t, s.testServer, ana, code)
	m, _ := w.read()
	s.store.set(true)
	w.send(ClientMessage{Type: "leave", ActionSeq: seq(m)})
	waitFor(t, func() bool { return strings.Contains(s.logs.String(), "save table") })
	s.store.set(false)
	deadline := time.Now().Add(5 * time.Second)
	for call(t, ana, "DELETE", s.URL+"/api/account", DeleteAccountRequest{Confirm: true}, nil) != 204 {
		if time.Now().After(deadline) {
			t.Fatal("could not delete the account")
		}
		time.Sleep(50 * time.Millisecond)
	}
	logs := s.logs.String()
	for _, secret := range []string{"example.com", "google-ana", "Ana", "client-secret", "15000", "10000", "acct:"} {
		if strings.Contains(logs, secret) {
			t.Errorf("the log has %q:\n%s", secret, logs)
		}
	}
}
