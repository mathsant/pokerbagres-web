// Package mailtest is a fake mail server for tests: it speaks just enough SMTP
// to receive messages, and keeps them.
package mailtest

import (
	"bufio"
	"crypto/tls"
	"io"
	"mime"
	"mime/quotedprintable"
	"net"
	"net/mail"
	"net/textproto"
	"strings"
	"sync"
)

// Message is one received email.
type Message struct {
	To, Subject, Text string
}

// Server keeps the messages it receives.
type Server struct {
	// Refuse answers RCPT with this line instead of accepting it.
	Refuse string
	// TLS, when set, offers STARTTLS and PLAIN authentication.
	TLS *tls.Config

	mu       sync.Mutex
	messages []Message
	auth     string
}

// Messages returns what arrived, oldest first.
func (s *Server) Messages() []Message {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]Message(nil), s.messages...)
}

// Auth returns the credentials of the last login, as the client sent them.
func (s *Server) Auth() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.auth
}

// Serve receives messages until l is closed.
func (s *Server) Serve(l net.Listener) error {
	for {
		c, err := l.Accept()
		if err != nil {
			return err
		}
		go s.session(c)
	}
}

func (s *Server) session(c net.Conn) {
	defer func() { _ = c.Close() }()
	r, secure, to := bufio.NewReader(c), false, ""
	reply := func(lines ...string) { _, _ = io.WriteString(c, strings.Join(lines, "\r\n")+"\r\n") }
	reply("220 fake")
	for {
		line, err := r.ReadString('\n')
		if err != nil {
			return
		}
		line = strings.TrimSpace(line)
		verb, arg, _ := strings.Cut(line, " ")
		switch strings.ToUpper(verb) {
		case "EHLO":
			switch {
			case s.TLS == nil:
				reply("250-fake", "250 8BITMIME")
			case !secure:
				reply("250-fake", "250 STARTTLS")
			default:
				reply("250-fake", "250 AUTH PLAIN")
			}
		case "STARTTLS":
			reply("220 go")
			t := tls.Server(c, s.TLS)
			c, r, secure = t, bufio.NewReader(t), true
		case "AUTH":
			s.mu.Lock()
			s.auth = arg
			s.mu.Unlock()
			reply("235 ok")
		case "RCPT":
			if s.Refuse != "" {
				reply(s.Refuse)
				continue
			}
			to = strings.Trim(strings.TrimPrefix(arg, "TO:"), "<>")
			reply("250 ok")
		case "DATA":
			reply("354 go")
			m, err := read(textproto.NewReader(r).DotReader())
			if err != nil {
				reply("554 malformed")
				continue
			}
			m.To = to
			s.mu.Lock()
			s.messages = append(s.messages, m)
			s.mu.Unlock()
			reply("250 ok")
		case "QUIT":
			reply("221 bye")
			return
		default:
			reply("250 ok")
		}
	}
}

func read(r io.Reader) (Message, error) {
	raw, err := io.ReadAll(r) // all of it, or the session loses its place
	if err != nil {
		return Message{}, err
	}
	m, err := mail.ReadMessage(strings.NewReader(string(raw)))
	if err != nil {
		return Message{}, err
	}
	subject, err := new(mime.WordDecoder).DecodeHeader(m.Header.Get("Subject"))
	if err != nil {
		return Message{}, err
	}
	text, err := io.ReadAll(quotedprintable.NewReader(m.Body))
	return Message{Subject: subject, Text: strings.ReplaceAll(string(text), "\r\n", "\n")}, err
}
