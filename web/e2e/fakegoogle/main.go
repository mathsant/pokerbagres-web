// Command fakegoogle runs the fake Google of the tests, for Playwright and for
// trying accounts by hand (specs/006-accounts-wallet/quickstart.md).
package main

import (
	"log"
	"net/http"
	"time"

	"github.com/mathsant/pokerbagres-web/internal/account/googletest"
)

// Only this computer can reach it: anyone can sign in as anyone.
const addr = "127.0.0.1:8091"

func main() {
	srv := &http.Server{
		Addr:              addr,
		Handler:           googletest.New("http://" + addr).Handler(),
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("fake Google at http://%s", addr)
	log.Fatal(srv.ListenAndServe())
}
