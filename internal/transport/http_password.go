package transport

import (
	"errors"
	"net/http"

	"github.com/mathsant/pokerbagres-web/internal/account"
)

var errPasswordLoginDisabled = errors.New("transport: password login disabled")

// needPasswords refuses the routes of email and password while they are off.
func (s *server) needPasswords(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if s.Passwords == nil {
			s.writeError(w, errPasswordLoginDisabled)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// openSession sends the cookie of a new session and returns whose it is.
func (s *server) openSession(w http.ResponseWriter, r *http.Request, token string) (account.Account, error) {
	a, _, _, err := s.Sessions.Find(r.Context(), token)
	if err != nil {
		return account.Account{}, err
	}
	http.SetCookie(w, s.Sessions.Cookie(token, s.SecureCookie))
	return a, nil
}

func (s *server) endSockets(ended []account.SessionID) {
	for _, id := range ended {
		s.sockets.end(id)
	}
}

func (s *server) passwordLogin(w http.ResponseWriter, r *http.Request) {
	var req EmailPasswordRequest
	if !decode(w, r, &req) {
		return
	}
	token, err := s.Passwords.SignIn(r.Context(), req.Email, req.Password)
	if err != nil {
		s.writeError(w, err)
		return
	}
	a, err := s.openSession(w, r, token)
	if err != nil {
		s.writeError(w, err)
		return
	}
	s.writeMe(w, r, http.StatusOK, a)
}

func (s *server) emailSignup(w http.ResponseWriter, r *http.Request) {
	var req EmailPasswordRequest
	if !decode(w, r, &req) {
		return
	}
	token, step, err := s.Passwords.BeginSignup(r.Context(), clientAddress(r, s.ClientIPHeader), req.Email, req.Password)
	s.writeFlow(w, token, step, err)
}

func (s *server) emailReset(w http.ResponseWriter, r *http.Request) {
	var req ResetPasswordRequest
	if !decode(w, r, &req) {
		return
	}
	token, step, err := s.Passwords.BeginReset(r.Context(), clientAddress(r, s.ClientIPHeader), req.Email)
	s.writeFlow(w, token, step, err)
}

func (s *server) emailCreatePassword(w http.ResponseWriter, r *http.Request) {
	a, ok := s.mustSignIn(w, r)
	if !ok {
		return
	}
	token, step, err := s.Passwords.BeginCreate(r.Context(), clientAddress(r, s.ClientIPHeader), a)
	s.writeFlow(w, token, step, err)
}

// writeFlow answers a new request for a code, and ties it to this browser.
func (s *server) writeFlow(w http.ResponseWriter, token string, step account.Step, err error) {
	if err != nil {
		s.writeError(w, err)
		return
	}
	s.eraseCookie(w, signupCookie) // the last way in chosen counts
	http.SetCookie(w, s.Passwords.FlowCookie(token, s.SecureCookie))
	writeJSON(w, http.StatusOK, emailStep(step))
}

func emailStep(step account.Step) EmailStep {
	return EmailStep{
		Purpose: string(step.Purpose), Email: step.Email, Confirmed: step.Confirmed, ResendInMs: msCeil(step.ResendIn),
	}
}

// flowToken is the one of the request that this browser made, or "".
func flowToken(r *http.Request) string {
	c, err := r.Cookie(account.EmailCookieName)
	if err != nil {
		return ""
	}
	return c.Value
}

func (s *server) emailStep(w http.ResponseWriter, r *http.Request) {
	step, err := s.Passwords.Step(r.Context(), flowToken(r))
	if err != nil && !errors.Is(err, account.ErrFlowExpired) {
		s.writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, emailStep(step))
}

func (s *server) cancelEmail(w http.ResponseWriter, r *http.Request) {
	if err := s.Passwords.Cancel(r.Context(), flowToken(r)); err != nil {
		s.writeError(w, err)
		return
	}
	s.eraseCookie(w, account.EmailCookieName)
	w.WriteHeader(http.StatusNoContent)
}

func (s *server) resendCode(w http.ResponseWriter, r *http.Request) {
	token := flowToken(r)
	step, err := s.Passwords.Resend(r.Context(), clientAddress(r, s.ClientIPHeader), token)
	if err != nil {
		s.writeError(w, err)
		return
	}
	http.SetCookie(w, s.Passwords.FlowCookie(token, s.SecureCookie))
	writeJSON(w, http.StatusOK, emailStep(step))
}

func (s *server) confirmCode(w http.ResponseWriter, r *http.Request) {
	var req ConfirmCodeRequest
	if !decode(w, r, &req) {
		return
	}
	current, ok, err := s.signedIn(w, r)
	if err != nil {
		s.writeError(w, err)
		return
	}
	var signedIn *account.Account
	if ok {
		signedIn = &current
	}
	done, err := s.Passwords.Confirm(r.Context(), flowToken(r), req.Code, req.Password, signedIn)
	if err != nil {
		s.writeError(w, err)
		return
	}
	if done.NeedsNickname {
		writeJSON(w, http.StatusOK, ConfirmCodeResponse{})
		return
	}
	s.endSockets(done.Ended)
	s.eraseCookie(w, account.EmailCookieName)
	if done.Session != "" {
		if current, err = s.openSession(w, r, done.Session); err != nil {
			s.writeError(w, err)
			return
		}
	} else {
		current.HasPassword = true
	}
	me, err := s.meOf(r, current)
	if err != nil {
		s.writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, ConfirmCodeResponse{Me: &me})
}

// createByEmail ends a sign-up whose code was confirmed. It returns false,
// with nothing written, when this browser has none.
func (s *server) createByEmail(w http.ResponseWriter, r *http.Request, nickname string) bool {
	token := flowToken(r)
	if s.Passwords == nil || token == "" {
		return false
	}
	step, err := s.Passwords.Step(r.Context(), token)
	if errors.Is(err, account.ErrFlowExpired) || err == nil && !step.Confirmed {
		return false
	}
	var done account.Confirmed
	var created bool
	if err == nil {
		done, created, err = s.Passwords.Create(r.Context(), clientAddress(r, s.ClientIPHeader), token, nickname)
	}
	var a account.Account
	if err == nil {
		s.endSockets(done.Ended)
		a, err = s.openSession(w, r, done.Session)
	}
	if errors.Is(err, account.ErrFlowExpired) {
		err = account.ErrInvalidSeal // signup_expired, as with Google
	}
	if err != nil {
		s.writeError(w, err)
		return true
	}
	s.eraseCookie(w, account.EmailCookieName)
	status := http.StatusOK
	if created {
		status = http.StatusCreated
	}
	s.writeMe(w, r, status, a)
	return true
}

func (s *server) changePassword(w http.ResponseWriter, r *http.Request) {
	a, ok := s.mustSignIn(w, r)
	if !ok {
		return
	}
	var req ChangePasswordRequest
	if !decode(w, r, &req) {
		return
	}
	c, err := r.Cookie(account.SessionCookieName)
	if err != nil {
		s.writeError(w, account.ErrSignedOut)
		return
	}
	ended, err := s.Passwords.Change(r.Context(), a, account.SessionOf(c.Value), req.Current, req.Password)
	if err != nil {
		s.writeError(w, err)
		return
	}
	s.endSockets(ended)
	s.writeMe(w, r, http.StatusOK, a)
}
