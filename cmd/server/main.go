// Command server runs PokerBagres: the HTTP API, the table WebSocket and the
// built front, in one process (constitution, additional constraints).
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mathsant/pokerbagres-web/db/migrations"
	"github.com/mathsant/pokerbagres-web/internal/account"
	"github.com/mathsant/pokerbagres-web/internal/league"
	"github.com/mathsant/pokerbagres-web/internal/mail"
	"github.com/mathsant/pokerbagres-web/internal/table"
	"github.com/mathsant/pokerbagres-web/internal/tournament/lobby"
	"github.com/mathsant/pokerbagres-web/internal/transport"
	"github.com/mathsant/pokerbagres-web/internal/wallet"
	"github.com/mathsant/pokerbagres-web/web"
)

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	if err := run(log); err != nil {
		log.Error("server stopped", "error", err)
		os.Exit(1)
	}
}

func run(log *slog.Logger) error {
	cfg, err := loadConfig(os.Getenv)
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		return fmt.Errorf("database: %w", err)
	}
	defer pool.Close()
	if err := migrations.Up(ctx, pool); err != nil {
		return fmt.Errorf("migrations: %w", err)
	}

	reg := table.NewRegistry(table.NewPgStore(pool), cfg.Rules, table.CryptoShuffle, log)
	presence := account.NewPresence()
	reg.OnTournamentEnd(presence.Notify)
	var sitAndGo *lobby.Lobby
	if cfg.Tournament.Enabled {
		sitAndGo = lobby.New(pool, cfg.Tournament, reg, presence, log)
		defer sitAndGo.Close()
	} else if err := lobby.CancelAll(ctx, pool, false, log); err != nil {
		return err
	}
	var leagues *league.Service
	if cfg.League.Enabled {
		leagues = league.New(pool, cfg.League, reg, presence, log)
	} else if err := lobby.CancelAll(ctx, pool, true, log); err != nil {
		return err
	}
	if err := reg.Load(ctx); err != nil {
		return err
	}
	if sitAndGo != nil {
		if err := sitAndGo.Open(ctx); err != nil {
			return err
		}
	}
	if leagues != nil {
		leagues.Open()
		defer leagues.Close()
	}
	static := web.Dist()
	if static == nil {
		log.Warn("front not built: run pnpm --dir web build, or use the Vite dev server")
	}
	deps := transport.Deps{
		Registry: reg, Rules: cfg.Rules, CookieSecret: cfg.CookieSecret, SecureCookie: cfg.SecureCookie,
		ClientIPHeader: cfg.ClientIPHeader, Lobby: sitAndGo, Leagues: leagues, Presence: presence,
		Log: log, Ping: pool.Ping, Static: static, PublicURL: cfg.PublicURL,
	}
	if cfg.Rules.Accounts {
		deps.Sessions = account.NewSessions(pool, cfg.SessionDuration, time.Now)
		deps.Accounts = account.NewService(pool, deps.Sessions, cfg.Rules.AccountNickname, cfg.Wallet.Welcome, time.Now)
		if googleOn(cfg.Google) {
			deps.Google = account.NewGoogle(cfg.Google)
		}
		deps.Wallets = wallet.NewService(pool, cfg.Wallet, time.Now)
	}
	if cfg.PasswordLogin {
		var mailer account.Mailer
		if cfg.Passwords.Confirm {
			if mailer, err = mail.NewSMTP(cfg.Mail); err != nil {
				return err
			}
		}
		deps.Passwords = account.NewPasswords(deps.Accounts, mailer, cfg.Passwords, cfg.CookieSecret, log)
		defer deps.Passwords.Wait()
	}
	go cleanFlows(ctx, pool, log)
	srv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           transport.Router(deps),
		ReadHeaderTimeout: 10 * time.Second,
	}

	errc := make(chan error, 1)
	go func() {
		log.Info("listening", "addr", cfg.Addr, "version", version)
		errc <- srv.ListenAndServe()
	}()
	select {
	case err := <-errc:
		return err
	case <-ctx.Done():
	}

	log.Info("shutting down")
	sctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	err = srv.Shutdown(sctx)
	// Tables stop where they are: the running hand is annulled by the next start (R3).
	reg.Shutdown(sctx)
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return err
}

// cleanFlows erases unfinished sign-ups now and every hour. It runs with every
// way in turned off too: no abandoned one may stay for a day (spec 007).
func cleanFlows(ctx context.Context, pool *pgxpool.Pool, log *slog.Logger) {
	tick := time.NewTicker(time.Hour)
	defer tick.Stop()
	for {
		if err := account.DeleteExpiredFlows(ctx, pool, time.Now()); err != nil && ctx.Err() == nil {
			log.Error("delete expired email flows", "error", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}
