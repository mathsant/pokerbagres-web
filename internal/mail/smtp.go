// Package mail sends the few emails of the site.
package mail

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/tls"
	"errors"
	"fmt"
	"mime"
	"mime/quotedprintable"
	"net"
	"net/mail"
	"net/smtp"
	"net/textproto"
	"strings"
	"time"
)

// Config is the account of the site at a mail service.
type Config struct {
	Addr     string // host:port
	User     string
	Password string
	From     string // "Name <address>"
}

// SMTP sends through any service that speaks it.
type SMTP struct {
	addr, host, port string
	user, password   string
	from             *mail.Address
	tls              *tls.Config
	// plain allows a connection without TLS: only to this computer.
	plain bool
}

// timeout is the longest a message takes when the caller sets no deadline.
const timeout = 15 * time.Second

// NewSMTP checks the configuration. It does not connect: the site starts
// without the mail service.
func NewSMTP(cfg Config) (*SMTP, error) {
	host, port, err := net.SplitHostPort(cfg.Addr)
	if err != nil || host == "" || port == "" {
		return nil, errors.New("SMTP_ADDR must be the host:port of the mail service")
	}
	from, err := mail.ParseAddress(cfg.From)
	if err != nil {
		return nil, errors.New("MAIL_FROM must be an address such as PokerBagres <no-reply@example.com>")
	}
	local := host == "localhost" || host == "127.0.0.1"
	if !local && cfg.User == "" {
		return nil, errors.New("SMTP_USER is required")
	}
	if !local && cfg.Password == "" {
		return nil, errors.New("SMTP_PASSWORD is required")
	}
	return &SMTP{
		addr: cfg.Addr, host: host, port: port, user: cfg.User, password: cfg.Password, from: from,
		tls: &tls.Config{ServerName: host, MinVersion: tls.VersionTLS12}, plain: local,
	}, nil
}

// Send delivers one plain text message to the mail service. Its errors never
// have the address or the text.
func (s *SMTP) Send(ctx context.Context, to, subject, text string) error {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	msg, err := s.message(to, subject, text)
	if err != nil {
		return redact("message", err)
	}
	conn, err := new(net.Dialer).DialContext(ctx, "tcp", s.addr)
	if err != nil {
		return redact("connect", err)
	}
	defer func() { _ = conn.Close() }()
	deadline, _ := ctx.Deadline()
	_ = conn.SetDeadline(deadline)
	if s.port == "465" { // TLS from the first byte
		conn = tls.Client(conn, s.tls)
	}
	c, err := smtp.NewClient(conn, s.host)
	if err != nil {
		return redact("greeting", err)
	}
	if s.port != "465" {
		if ok, _ := c.Extension("STARTTLS"); ok {
			if err := c.StartTLS(s.tls); err != nil {
				return redact("starttls", err)
			}
		} else if !s.plain {
			return errors.New("mail: the server has no STARTTLS")
		}
	}
	if s.user != "" {
		if err := c.Auth(smtp.PlainAuth("", s.user, s.password, s.host)); err != nil {
			return redact("auth", err)
		}
	}
	if err := c.Mail(s.from.Address); err != nil {
		return redact("sender", err)
	}
	if err := c.Rcpt(to); err != nil {
		return redact("recipient", err)
	}
	w, err := c.Data()
	if err != nil {
		return redact("data", err)
	}
	if _, err := w.Write(msg); err != nil {
		return redact("data", err)
	}
	if err := w.Close(); err != nil {
		return redact("data", err)
	}
	_ = c.Quit() // the message is already accepted
	return nil
}

func (s *SMTP) message(to, subject, text string) ([]byte, error) {
	_, domain, _ := strings.Cut(s.from.Address, "@")
	var b bytes.Buffer
	for _, h := range [][2]string{
		{"From", s.from.String()},
		{"To", (&mail.Address{Address: to}).String()},
		{"Subject", mime.QEncoding.Encode("utf-8", subject)},
		{"Date", time.Now().Format(time.RFC1123Z)},
		{"Message-ID", "<" + rand.Text() + "@" + domain + ">"},
		{"MIME-Version", "1.0"},
		{"Content-Type", "text/plain; charset=utf-8"},
		{"Content-Transfer-Encoding", "quoted-printable"},
		{"Auto-Submitted", "auto-generated"},
	} {
		fmt.Fprintf(&b, "%s: %s\r\n", h[0], h[1])
	}
	b.WriteString("\r\n")
	q := quotedprintable.NewWriter(&b)
	if _, err := q.Write([]byte(strings.ReplaceAll(text, "\n", "\r\n"))); err != nil {
		return nil, err
	}
	err := q.Close()
	return b.Bytes(), err
}

// redact keeps the step and the code of an error: the answer of a mail server
// may quote the address.
func redact(step string, err error) error {
	var p *textproto.Error
	if errors.As(err, &p) {
		return fmt.Errorf("mail: %s refused with code %d", step, p.Code)
	}
	var n net.Error
	if errors.As(err, &n) && n.Timeout() {
		return fmt.Errorf("mail: %s timed out", step)
	}
	return fmt.Errorf("mail: %s failed (%T)", step, err)
}
