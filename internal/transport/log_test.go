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
	table := s.walletTable(t, ana, 3, "public")
	s.sitWallet(t, ana, table, 5000, nil)
	w := dial(t, s.testServer, ana, table)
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
	// With email: every way it can go wrong.
	bia := s.passwordPlayer(t, "Bia")
	code := s.code(t)
	s.mail.down = true
	s.advance(time.Minute)
	c := s.client(t)
	for path, body := range map[string]any{
		"/api/auth/email/signup":  EmailPasswordRequest{Email: "caio@example.com", Password: goodPassword},
		"/api/auth/email/reset":   ResetPasswordRequest{Email: "bia@example.com"},
		"/api/auth/email/confirm": ConfirmCodeRequest{Code: code, Password: otherPassword},
		"/api/auth/password":      EmailPasswordRequest{Email: "bia@example.com", Password: otherPassword},
	} {
		call(t, c, "POST", s.URL+path, body, nil)
	}
	call(t, bia, "PUT", s.URL+"/api/account/password", ChangePasswordRequest{Current: otherPassword, Password: goodPassword}, nil)
	s.passwords.Wait()
	logs := s.logs.String()
	if !strings.Contains(logs, "send code") {
		t.Error("the failure of the mail service is not in the log")
	}
	for _, secret := range []string{"example.com", "google-ana", "Ana", "client-secret", "15000", "10000", "acct:", "Bia", "bagres", "argon2", code} {
		if strings.Contains(logs, secret) {
			t.Errorf("the log has %q:\n%s", secret, logs)
		}
	}
}
