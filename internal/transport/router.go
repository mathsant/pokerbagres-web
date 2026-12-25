package transport

import (
	"bytes"
	"context"
	"fmt"
	"html"
	"io/fs"
	"log/slog"
	"net/http"
	"path"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"github.com/mathsant/pokerbagres-web/internal/account"
	"github.com/mathsant/pokerbagres-web/internal/league"
	"github.com/mathsant/pokerbagres-web/internal/table"
	"github.com/mathsant/pokerbagres-web/internal/tournament/lobby"
	"github.com/mathsant/pokerbagres-web/internal/wallet"
)

// Deps is what the handlers need.
type Deps struct {
	Registry *table.Registry
	Rules    table.Rules
	// These three are nil when Rules.Accounts is off.
	Accounts *account.Service
	Sessions *account.Sessions
	Wallets  *wallet.Service
	// Google is nil when people sign in only with email and password.
	Google *account.Google
	// Lobby is nil when the Sit & Go is off.
	Lobby *lobby.Lobby
	// Leagues is nil when they are off.
	Leagues *league.Service
	// Presence is of the accounts; needed with Lobby or Leagues.
	Presence *account.Presence
	// Passwords is nil when people sign in only with Google.
	Passwords    *account.Passwords
	CookieSecret []byte
	SecureCookie bool
	// ClientIPHeader is where the proxy puts the client address; "" uses the
	// address of the connection.
	ClientIPHeader string
	Log            *slog.Logger
	// Ping checks the database for /healthz.
	Ping func(ctx context.Context) error
	// Static is the built front (web/dist). Nil serves no front.
	Static fs.FS
	// PublicURL is the origin of the site, for the image in the preview of a
	// shared link; "" leaves it out.
	PublicURL string
}

type server struct {
	Deps
	sockets sockets
	// privateTables counts the private tables each address creates.
	privateTables *account.Limiter
}

// Router returns the whole HTTP handler: /api, /ws, /healthz and the SPA.
func Router(d Deps) http.Handler {
	s := &server{Deps: d, privateTables: account.NewLimiter(d.Rules.PrivateTablesPerAddress, time.Hour, time.Now)}
	r := chi.NewRouter()
	r.Use(middleware.Recoverer, securityHeaders)

	r.Get("/healthz", s.healthz)
	r.Route("/api", func(r chi.Router) {
		sameSite := http.NewCrossOriginProtection()
		sameSite.SetDenyHandler(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			writeJSON(w, http.StatusForbidden, ErrorResponse{Error: "cross_origin"})
		}))
		r.Use(sameSite.Handler)
		r.Get("/config", s.getConfig)
		r.Get("/tables", s.listTables)
		r.Post("/tables", s.createTable)
		r.Get("/tables/{code}", s.getTable)
		r.Post("/tables/{code}/seat", s.seat)
		r.Post("/tables/{code}/start", s.startMatch)
		r.Group(func(r chi.Router) {
			r.Use(s.needSitAndGo)
			r.Get("/sit-and-go", s.listTournaments)
			r.Post("/sit-and-go/{id}/entry", s.joinTournament)
			r.Delete("/sit-and-go/{id}/entry", s.leaveTournament)
			r.Get("/sit-and-go/results/{code}", s.tournamentResult)
		})
		r.Route("/leagues", s.leagueRoutes)
		r.Group(func(r chi.Router) {
			r.Use(s.needAccounts)
			r.Group(func(r chi.Router) {
				r.Use(s.needGoogle)
				r.Get("/auth/google", s.beginLogin)
				r.Get("/auth/google/callback", s.finishLogin)
			})
			r.Post("/auth/logout", s.logout)
			r.Get("/me", s.getMe)
			r.Post("/account", s.createAccount)
			r.Patch("/account", s.renameAccount)
			r.Delete("/account", s.deleteAccount)
			r.Post("/wallet/refill", s.collectRefill)
			r.Get("/wallet/entries", s.listEntries)
			r.Group(func(r chi.Router) {
				r.Use(s.needPasswords)
				r.Post("/auth/password", s.passwordLogin)
				r.Get("/auth/email", s.emailStep)
				r.Delete("/auth/email", s.cancelEmail)
				r.Post("/auth/email/signup", s.emailSignup)
				r.Post("/auth/email/reset", s.emailReset)
				r.Post("/auth/email/create-password", s.emailCreatePassword)
				r.Post("/auth/email/resend", s.resendCode)
				r.Post("/auth/email/confirm", s.confirmCode)
				r.Put("/account/password", s.changePassword)
			})
		})
		r.NotFound(func(w http.ResponseWriter, _ *http.Request) {
			writeJSON(w, http.StatusNotFound, ErrorResponse{Error: "not_found"})
		})
	})
	r.Get("/ws/tables/{code}", s.tableSocket)
	r.Get("/ws/me", s.meSocket)
	if d.Static != nil {
		r.NotFound(spa(d.Static, d.PublicURL))
	}
	return r
}

// contentPolicy lets the pages load only what they use: their own files and
// the fonts of Google. wss: is for older Safari, where 'self' leaves out the
// WebSocket of the site. The styles that React and GSAP set need unsafe-inline.
const contentPolicy = "default-src 'self'; script-src 'self'; " +
	"style-src 'self' 'unsafe-inline' https://fonts.googleapis.com; font-src 'self' https://fonts.gstatic.com; " +
	"img-src 'self' data:; connect-src 'self' wss:; " +
	"object-src 'none'; base-uri 'none'; form-action 'self'; frame-ancestors 'none'"

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Security-Policy", contentPolicy)
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "same-origin") // the address of a table is its invite
		next.ServeHTTP(w, r)
	})
}

func (s *server) healthz(w http.ResponseWriter, r *http.Request) {
	if err := s.Ping(r.Context()); err != nil {
		s.Log.Error("healthz", "error", err)
		http.Error(w, "database unavailable", http.StatusServiceUnavailable)
		return
	}
	_, _ = w.Write([]byte("ok"))
}

// spa serves the files of the built front, and index.html for any other
// path, so the client router handles /new and /m/:code (R14).
func spa(static fs.FS, publicURL string) http.HandlerFunc {
	files := http.FileServerFS(static)
	page := pageWithPreview(static, publicURL)
	return func(w http.ResponseWriter, r *http.Request) {
		name := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
		if name != "" {
			if f, err := static.Open(name); err == nil {
				st, _ := f.Stat()
				_ = f.Close()
				if st != nil && !st.IsDir() {
					if strings.HasPrefix(name, "assets/") {
						w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
					}
					if path.Ext(name) == ".webmanifest" {
						// Go does not know the type, and nosniff keeps browsers from guessing.
						w.Header().Set("Content-Type", "application/manifest+json")
					}
					files.ServeHTTP(w, r)
					return
				}
			}
		}
		w.Header().Set("Cache-Control", "no-cache")
		http.ServeContent(w, r, "index.html", time.Time{}, bytes.NewReader(page))
	}
}

// pageWithPreview returns index.html with the image that messaging apps show
// for a shared link. It is built once, from the configuration alone: the same
// bytes answer every path, so the preview of an invite says nothing about its
// table.
func pageWithPreview(static fs.FS, publicURL string) []byte {
	page, err := fs.ReadFile(static, "index.html")
	if err != nil || publicURL == "" {
		return page
	}
	tags := fmt.Sprintf(`<meta property="og:image" content="%s/og.jpg" />
    <meta property="og:image:width" content="1200" />
    <meta property="og:image:height" content="630" />
    <meta property="og:image:alt" content="Mesa de poker do PokerBagres" />
  </head>`, html.EscapeString(publicURL))
	return bytes.Replace(page, []byte("</head>"), []byte(tags), 1)
}
