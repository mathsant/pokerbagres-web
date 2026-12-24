package mail

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"net"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/mathsant/pokerbagres-web/internal/mail/mailtest"
)

func serve(t *testing.T, s *mailtest.Server) string {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = l.Close() })
	go func() { _ = s.Serve(l) }()
	return l.Addr().String()
}

func newSMTP(t *testing.T, cfg Config) *SMTP {
	t.Helper()
	cfg.From = "PokerBagres <no-reply@example.com>"
	s, err := NewSMTP(cfg)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestSend(t *testing.T) {
	srv := &mailtest.Server{}
	s := newSMTP(t, Config{Addr: serve(t, srv)})
	text := "Olá! Seu código é 012345.\n\n.linha com ponto\n" + strings.Repeat("ação ", 50) + "\n"
	if err := s.Send(t.Context(), "ana@example.com", "Seu código de confirmação", text); err != nil {
		t.Fatal(err)
	}
	want := mailtest.Message{To: "ana@example.com", Subject: "Seu código de confirmação", Text: text}
	if got := srv.Messages(); len(got) != 1 || got[0] != want {
		t.Fatalf("got %+v", got)
	}
}

// A certificate for 127.0.0.1, and the client side that trusts it.
func certificate(t *testing.T) (server, client *tls.Config) {
	t.Helper()
	srv := httptest.NewTLSServer(nil)
	srv.Close()
	pool := x509.NewCertPool()
	pool.AddCert(srv.Certificate())
	return &tls.Config{Certificates: srv.TLS.Certificates}, &tls.Config{RootCAs: pool, ServerName: "127.0.0.1"}
}

func TestSendTLS(t *testing.T) {
	server, client := certificate(t)
	srv := &mailtest.Server{TLS: server}
	s := newSMTP(t, Config{Addr: serve(t, srv), User: "me", Password: "smtp-secret"})
	s.tls, s.plain = client, false
	if err := s.Send(t.Context(), "ana@example.com", "x", "y"); err != nil {
		t.Fatal(err)
	}
	if want := "PLAIN " + base64.StdEncoding.EncodeToString([]byte("\x00me\x00smtp-secret")); srv.Auth() != want {
		t.Fatalf("auth = %q", srv.Auth())
	}

	// A server that nobody vouches for gets neither password nor message.
	other := &mailtest.Server{TLS: server}
	s = newSMTP(t, Config{Addr: serve(t, other), User: "me", Password: "smtp-secret"})
	s.plain = false
	if err := s.Send(t.Context(), "ana@example.com", "x", "y"); err == nil || other.Auth() != "" || len(other.Messages()) != 0 {
		t.Fatalf("unknown certificate: %v", err)
	}
}

func TestSendNeedsTLS(t *testing.T) {
	srv := &mailtest.Server{}
	s := newSMTP(t, Config{Addr: serve(t, srv)})
	s.plain = false
	if err := s.Send(t.Context(), "ana@example.com", "x", "y"); err == nil || len(srv.Messages()) != 0 {
		t.Fatalf("sent without TLS: %v", err)
	}
	for addr, plain := range map[string]bool{"localhost:25": true, "127.0.0.1:25": true, "localhost.evil.example:25": false, "smtp.example.com:587": false} {
		if s := newSMTP(t, Config{Addr: addr, User: "u", Password: "p"}); s.plain != plain {
			t.Errorf("%s: plain = %v", addr, s.plain)
		}
	}
}

func TestSendErrors(t *testing.T) {
	srv := &mailtest.Server{Refuse: "550 <ana@example.com> does not exist"}
	err := newSMTP(t, Config{Addr: serve(t, srv)}).Send(t.Context(), "ana@example.com", "x", "y")
	if err == nil || strings.Contains(err.Error(), "ana") || !strings.Contains(err.Error(), "550") {
		t.Fatalf("refused: %v", err)
	}

	// A server that accepts and says nothing.
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = l.Close() }()
	ctx, cancel := context.WithTimeout(t.Context(), 100*time.Millisecond)
	defer cancel()
	start := time.Now()
	if err := newSMTP(t, Config{Addr: l.Addr().String()}).Send(ctx, "ana@example.com", "x", "y"); err == nil || time.Since(start) > 5*time.Second {
		t.Fatalf("silent server: %v after %s", err, time.Since(start))
	}
}

func TestNewSMTPErrors(t *testing.T) {
	good := Config{Addr: "smtp.example.com:587", User: "u", Password: "p", From: "a@example.com"}
	for name, change := range map[string]func(*Config){
		"SMTP_ADDR":     func(c *Config) { c.Addr = "smtp.example.com" },
		"MAIL_FROM":     func(c *Config) { c.From = "nobody" },
		"SMTP_USER":     func(c *Config) { c.User = "" },
		"SMTP_PASSWORD": func(c *Config) { c.Password = "" },
	} {
		cfg := good
		change(&cfg)
		if _, err := NewSMTP(cfg); err == nil || !strings.Contains(err.Error(), name) {
			t.Errorf("%s: %v", name, err)
		}
	}
}
