// Package googletest is a fake Google: a minimal OpenID Connect issuer for
// tests. It signs in anyone as whoever they say.
package googletest

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"html/template"
	"math/big"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

var b64 = base64.RawURLEncoding

// Issuer is the fake Google, served at URL.
type Issuer struct {
	URL string
	// Tamper changes the claims of the next tokens, to test refusals.
	Tamper func(claims map[string]any)
	// WrongKey signs with a key that is not published.
	WrongKey bool

	key, other *rsa.PrivateKey
	mu         sync.Mutex
	codes      map[string]grant
}

type grant struct{ person, clientID, redirectURI, nonce, challenge string }

// New returns an issuer that will be reachable at baseURL.
func New(baseURL string) *Issuer {
	return &Issuer{URL: baseURL, key: newKey(), other: newKey(), codes: map[string]grant{}}
}

func newKey() *rsa.PrivateKey {
	k, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		panic(err)
	}
	return k
}

// Handler serves discovery, keys, the sign-in page and tokens.
func (i *Issuer) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /.well-known/openid-configuration", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, map[string]any{
			"issuer": i.URL, "authorization_endpoint": i.URL + "/auth", "token_endpoint": i.URL + "/token",
			"jwks_uri": i.URL + "/keys", "id_token_signing_alg_values_supported": []string{"RS256"},
		})
	})
	mux.HandleFunc("GET /keys", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, map[string]any{"keys": []map[string]string{{
			"kty": "RSA", "alg": "RS256", "use": "sig", "kid": "test",
			"n": b64.EncodeToString(i.key.N.Bytes()), "e": b64.EncodeToString(big.NewInt(int64(i.key.E)).Bytes()),
		}}})
	})
	mux.HandleFunc("GET /auth", i.auth)
	mux.HandleFunc("POST /token", i.token)
	return mux
}

var page = template.Must(template.New("").Parse(`<!doctype html><title>Fake Google</title>
<h1>Fake Google</h1><form>
{{range $k, $v := .}}<input type="hidden" name="{{$k}}" value="{{index $v 0}}">{{end}}
<label>Person <input name="person" autofocus></label> <button>Sign in</button></form>
<form>{{range $k, $v := .}}<input type="hidden" name="{{$k}}" value="{{index $v 0}}">{{end}}
<button name="cancel" value="1">Cancel</button></form>`))

func (i *Issuer) auth(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	back, err := url.Parse(q.Get("redirect_uri"))
	if err != nil || !back.IsAbs() || q.Get("code_challenge_method") != "S256" {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	answer := url.Values{"state": {q.Get("state")}}
	switch {
	case q.Get("cancel") != "":
		answer.Set("error", "access_denied")
	case q.Get("person") != "":
		code := rand.Text()
		i.mu.Lock()
		i.codes[code] = grant{q.Get("person"), q.Get("client_id"), q.Get("redirect_uri"), q.Get("nonce"), q.Get("code_challenge")}
		i.mu.Unlock()
		answer.Set("code", code)
	default:
		_ = page.Execute(w, q)
		return
	}
	back.RawQuery = answer.Encode()
	http.Redirect(w, r, back.String(), http.StatusFound)
}

func (i *Issuer) token(w http.ResponseWriter, r *http.Request) {
	code := r.PostFormValue("code")
	i.mu.Lock()
	g, ok := i.codes[code]
	delete(i.codes, code) // a code works once
	i.mu.Unlock()
	sum := sha256.Sum256([]byte(r.PostFormValue("code_verifier")))
	if !ok || b64.EncodeToString(sum[:]) != g.challenge || r.PostFormValue("redirect_uri") != g.redirectURI {
		w.WriteHeader(http.StatusBadRequest)
		writeJSON(w, map[string]string{"error": "invalid_grant"})
		return
	}
	now := time.Now()
	claims := map[string]any{
		"iss": i.URL, "aud": g.clientID, "sub": "google-" + g.person, "nonce": g.nonce,
		"email": g.person + "@example.com", "email_verified": true,
		"iat": now.Unix(), "exp": now.Add(time.Hour).Unix(),
	}
	if i.Tamper != nil {
		i.Tamper(claims)
	}
	writeJSON(w, map[string]any{"access_token": "none", "token_type": "Bearer", "expires_in": 3600, "id_token": i.sign(claims)})
}

func (i *Issuer) sign(claims map[string]any) string {
	key := i.key
	if i.WrongKey {
		key = i.other
	}
	body, _ := json.Marshal(claims)
	msg := b64.EncodeToString([]byte(`{"alg":"RS256","kid":"test"}`)) + "." + b64.EncodeToString(body)
	sum := sha256.Sum256([]byte(msg))
	sig, err := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, sum[:])
	if err != nil {
		panic(err)
	}
	return msg + "." + b64.EncodeToString(sig)
}

// SignIn answers the sign-in page at authURL as person, or cancels when
// person is "", and returns the query of the redirect back to the site.
func SignIn(authURL, person string) (url.Values, error) {
	extra := "&cancel=1"
	if person != "" {
		extra = "&person=" + url.QueryEscape(person)
	}
	c := http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err := c.Get(authURL + extra)
	if err != nil {
		return nil, err
	}
	_ = resp.Body.Close()
	_, query, _ := strings.Cut(resp.Header.Get("Location"), "?")
	return url.ParseQuery(query)
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}
