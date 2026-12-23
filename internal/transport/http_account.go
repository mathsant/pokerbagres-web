package transport

import (
	"net/http"

	"github.com/mathsant/pokerbagres-web/internal/account"
)

func (s *server) getMe(w http.ResponseWriter, r *http.Request) {
	a, ok, err := s.signedIn(w, r)
	if err != nil {
		s.writeError(w, err)
		return
	}
	if !ok {
		writeJSON(w, http.StatusOK, Guest{})
		return
	}
	s.writeMe(w, r, http.StatusOK, a)
}

func (s *server) writeMe(w http.ResponseWriter, r *http.Request, status int, a account.Account) {
	wal, err := s.Wallets.Get(r.Context(), a.ID)
	if err != nil {
		s.writeError(w, err)
		return
	}
	cfg := s.Wallets.Config()
	me := Me{
		Account: AccountInfo{Nickname: a.Nickname, Email: a.Email},
		Balance: wal.Balance,
		Refill:  RefillInfo{Amount: cfg.Refill, AvailableInMs: msCeil(wal.RefillIn), IntervalMs: ms(cfg.RefillInterval)},
	}
	if p := wal.InPlay; p != nil {
		me.InPlay = &InPlay{Code: p.Code, Name: p.Name, Stack: p.Stack}
	}
	writeJSON(w, status, me)
}

// createAccount ends the sign-up that finishLogin began.
func (s *server) createAccount(w http.ResponseWriter, r *http.Request) {
	var req NicknameRequest
	if !decode(w, r, &req) {
		return
	}
	var who account.Identity
	if err := s.openSealed(r, signupCookie, &who); err != nil {
		s.writeError(w, err)
		return
	}
	token, created, err := s.Accounts.Create(r.Context(), who, req.Nickname)
	if err != nil {
		s.writeError(w, err)
		return
	}
	a, _, _, err := s.Sessions.Find(r.Context(), token)
	if err != nil {
		s.writeError(w, err)
		return
	}
	s.eraseCookie(w, signupCookie)
	http.SetCookie(w, s.Sessions.Cookie(token, s.SecureCookie))
	status := http.StatusOK
	if created {
		status = http.StatusCreated
	}
	s.writeMe(w, r, status, a)
}

func (s *server) renameAccount(w http.ResponseWriter, r *http.Request) {
	a, ok := s.mustSignIn(w, r)
	if !ok {
		return
	}
	var req NicknameRequest
	if !decode(w, r, &req) {
		return
	}
	nick, err := s.Accounts.Rename(r.Context(), a.ID, req.Nickname)
	if err != nil {
		s.writeError(w, err)
		return
	}
	a.Nickname = nick
	s.writeMe(w, r, http.StatusOK, a)
}

func (s *server) deleteAccount(w http.ResponseWriter, r *http.Request) {
	a, ok := s.mustSignIn(w, r)
	if !ok {
		return
	}
	var req DeleteAccountRequest
	if !decode(w, r, &req) {
		return
	}
	if !req.Confirm {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "invalid_request"})
		return
	}
	ended, err := s.Accounts.Delete(r.Context(), a.ID)
	if err != nil {
		s.writeError(w, err)
		return
	}
	for _, id := range ended {
		s.sockets.end(id)
	}
	s.Registry.ForgetAccount(r.Context(), a.ID)
	s.eraseCookie(w, account.SessionCookieName)
	w.WriteHeader(http.StatusNoContent)
}
