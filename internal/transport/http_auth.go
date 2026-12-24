package transport

import (
	"errors"
	"net/http"
	"net/url"
	"time"

	"github.com/mathsant/pokerbagres-web/internal/account"
)

// Short-lived cookies of the way in. Both are sealed: the browser cannot
// change them.
const (
	loginCookie  = "pb_login"  // the attempt sent to Google
	signupCookie = "pb_signup" // who signed in and has no account yet
	loginTTL     = 10 * time.Minute
	signupTTL    = 30 * time.Minute
)

func (s *server) setSealed(w http.ResponseWriter, name string, v any, ttl time.Duration) error {
	sealed, err := account.Seal(name, v, time.Now().Add(ttl), s.CookieSecret)
	if err != nil {
		return err
	}
	http.SetCookie(w, account.PrivateCookie(name, sealed, ttl, s.SecureCookie))
	return nil
}

func (s *server) openSealed(r *http.Request, name string, v any) error {
	c, err := r.Cookie(name)
	if err != nil {
		return account.ErrInvalidSeal
	}
	return account.Open(name, c.Value, v, time.Now(), s.CookieSecret)
}

func (s *server) eraseCookie(w http.ResponseWriter, name string) {
	http.SetCookie(w, account.PrivateCookie(name, "", 0, s.SecureCookie))
}

var errGoogleLoginDisabled = errors.New("transport: google login disabled")

// needGoogle refuses the routes of Google while it is off.
func (s *server) needGoogle(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if s.Google == nil {
			s.writeError(w, errGoogleLoginDisabled)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// beginLogin sends the browser to Google.
func (s *server) beginLogin(w http.ResponseWriter, r *http.Request) {
	returnTo := account.SafeReturnTo(r.URL.Query().Get("returnTo"))
	page, attempt, err := s.Google.Begin(r.Context(), returnTo)
	if err == nil {
		err = s.setSealed(w, loginCookie, attempt, loginTTL)
	}
	if err != nil {
		s.Log.Error("begin login", "error", err)
		redirect(w, r, returnTo, "login", "failed")
		return
	}
	http.Redirect(w, r, page, http.StatusFound)
}

// finishLogin is where Google sends the browser back. Whatever happens the
// person lands on a page of the site.
func (s *server) finishLogin(w http.ResponseWriter, r *http.Request) {
	s.eraseCookie(w, loginCookie) // an attempt works once
	var attempt account.Attempt
	if err := s.openSealed(r, loginCookie, &attempt); err != nil {
		redirect(w, r, "/", "login", "failed")
		return
	}
	who, err := s.Google.Finish(r.Context(), attempt, r.URL.Query())
	if errors.Is(err, account.ErrLoginCancelled) {
		redirect(w, r, attempt.ReturnTo, "login", "cancelled")
		return
	}
	token, known := "", false
	if err == nil {
		token, known, err = s.Accounts.SignIn(r.Context(), who)
	}
	if err == nil && !known {
		// Nothing is stored about them until they choose a nickname.
		err = s.setSealed(w, signupCookie, who, signupTTL)
	}
	switch {
	case errors.Is(err, account.ErrEmailUnverified):
		redirect(w, r, attempt.ReturnTo, "login", "unverified")
	case errors.Is(err, account.ErrEmailInUse):
		redirect(w, r, attempt.ReturnTo, "login", "email_in_use")
	case err != nil:
		if !errors.Is(err, account.ErrLoginInvalid) {
			s.Log.Error("finish login", "error", err)
		}
		redirect(w, r, attempt.ReturnTo, "login", "failed")
	case known:
		http.SetCookie(w, s.Sessions.Cookie(token, s.SecureCookie))
		http.Redirect(w, r, attempt.ReturnTo, http.StatusFound)
	default:
		s.eraseCookie(w, account.EmailCookieName) // the last way in chosen counts
		redirect(w, r, "/signup", "returnTo", attempt.ReturnTo)
	}
}

func redirect(w http.ResponseWriter, r *http.Request, path, key, value string) {
	http.Redirect(w, r, path+"?"+url.Values{key: {value}}.Encode(), http.StatusFound)
}

func (s *server) logout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(account.SessionCookieName); err == nil {
		id := account.SessionOf(c.Value)
		if err := s.Sessions.End(r.Context(), id); err != nil {
			s.writeError(w, err)
			return
		}
		s.sockets.end(id)
		s.eraseCookie(w, account.SessionCookieName)
	}
	w.WriteHeader(http.StatusNoContent)
}
