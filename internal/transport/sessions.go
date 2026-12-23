package transport

import (
	"errors"
	"net/http"
	"sync"

	"github.com/coder/websocket"

	"github.com/mathsant/pokerbagres-web/internal/account"
	"github.com/mathsant/pokerbagres-web/internal/table"
)

// needAccounts refuses the routes of accounts while they are off.
func (s *server) needAccounts(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !s.Rules.Accounts {
			s.writeError(w, table.ErrAccountsDisabled)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		next.ServeHTTP(w, r)
	})
}

// signedIn returns the account of the request; ok is false for a guest. It may
// renew the session cookie, so call it before writing the answer.
func (s *server) signedIn(w http.ResponseWriter, r *http.Request) (a account.Account, ok bool, err error) {
	c, err := r.Cookie(account.SessionCookieName)
	if err != nil || !s.Rules.Accounts {
		return account.Account{}, false, nil
	}
	a, _, renewed, err := s.Sessions.Find(r.Context(), c.Value)
	if errors.Is(err, account.ErrSignedOut) {
		return account.Account{}, false, nil
	}
	if err != nil {
		return account.Account{}, false, err
	}
	if renewed {
		http.SetCookie(w, s.Sessions.Cookie(c.Value, s.SecureCookie))
	}
	return a, true, nil
}

// mustSignIn is signedIn for the routes that need an account: without one it
// answers the request and returns false.
func (s *server) mustSignIn(w http.ResponseWriter, r *http.Request) (account.Account, bool) {
	a, ok, err := s.signedIn(w, r)
	if err == nil && !ok {
		err = account.ErrSignedOut
	}
	if err != nil {
		s.writeError(w, err)
		return account.Account{}, false
	}
	return a, true
}

// sockets knows the open WebSockets of each session, to close them when it
// ends. Requests of many goroutines use it, hence the mutex.
type sockets struct {
	mu   sync.Mutex
	open map[account.SessionID]map[*socket]struct{}
}

// socket is one WebSocket, from before its session is checked.
type socket struct {
	mu    sync.Mutex
	conn  *websocket.Conn
	ended bool
}

// open gives the socket its connection, or returns false when the session
// ended meanwhile.
func (k *socket) open(c *websocket.Conn) bool {
	k.mu.Lock()
	defer k.mu.Unlock()
	k.conn = c
	return !k.ended
}

func (k *socket) end() {
	k.mu.Lock()
	defer k.mu.Unlock()
	k.ended = true
	if k.conn != nil {
		go func(c *websocket.Conn) { _ = c.Close(closeSignedOut, "signed_out") }(k.conn) // waits for the other side
	}
}

// add files k under the session cookie of the request, if any, and returns
// how to take it out.
func (x *sockets) add(r *http.Request, k *socket) (remove func()) {
	c, err := r.Cookie(account.SessionCookieName)
	if err != nil {
		return func() {}
	}
	id := account.SessionOf(c.Value)
	x.mu.Lock()
	defer x.mu.Unlock()
	if x.open == nil {
		x.open = map[account.SessionID]map[*socket]struct{}{}
	}
	if x.open[id] == nil {
		x.open[id] = map[*socket]struct{}{}
	}
	x.open[id][k] = struct{}{}
	return func() {
		x.mu.Lock()
		defer x.mu.Unlock()
		delete(x.open[id], k)
		if len(x.open[id]) == 0 {
			delete(x.open, id)
		}
	}
}

// end closes the sockets of an ended session.
func (x *sockets) end(id account.SessionID) {
	x.mu.Lock()
	defer x.mu.Unlock()
	for k := range x.open[id] {
		k.end()
	}
}
