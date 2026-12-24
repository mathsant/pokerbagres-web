// Command fakemail runs the fake mail server of the tests, for Playwright and
// for trying sign-ups by hand (specs/007-email-password-login/quickstart.md).
package main

import (
	"encoding/json"
	"log"
	"net"
	"net/http"
	"time"

	"github.com/mathsant/pokerbagres-web/internal/mail/mailtest"
)

// Only this computer can reach them: anyone can read every message.
const (
	smtpAddr = "127.0.0.1:8093"
	httpAddr = "127.0.0.1:8092"
)

func main() {
	l, err := net.Listen("tcp", smtpAddr)
	if err != nil {
		log.Fatal(err)
	}
	mail := &mailtest.Server{}
	go func() { log.Fatal(mail.Serve(l)) }()
	srv := &http.Server{
		Addr:              httpAddr,
		ReadHeaderTimeout: 5 * time.Second,
		Handler: http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			enc := json.NewEncoder(w)
			enc.SetIndent("", "  ")
			_ = enc.Encode(append([]mailtest.Message{}, mail.Messages()...))
		}),
	}
	log.Printf("fake SMTP at %s, messages at http://%s", smtpAddr, httpAddr)
	log.Fatal(srv.ListenAndServe())
}
