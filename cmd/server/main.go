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
	"github.com/mathsant/pokerbagres-web/internal/table"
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
	if err := reg.Load(ctx); err != nil {
		return err
	}
	static := web.Dist()
	if static == nil {
		log.Warn("front not built: run pnpm --dir web build, or use the Vite dev server")
	}
	deps := transport.Deps{
		Registry: reg, Rules: cfg.Rules, CookieSecret: cfg.CookieSecret, SecureCookie: cfg.SecureCookie,
		ClientIPHeader: cfg.ClientIPHeader,
		Log:            log, Ping: pool.Ping, Static: static,
	}
	if cfg.Rules.Accounts {
		deps.Sessions = account.NewSessions(pool, cfg.SessionDuration, time.Now)
		deps.Accounts = account.NewService(pool, deps.Sessions, cfg.Rules.AccountNickname, cfg.Wallet.Welcome, time.Now)
		deps.Google = account.NewGoogle(cfg.Google)
		deps.Wallets = wallet.NewService(pool, cfg.Wallet, time.Now)
	}
	srv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           transport.Router(deps),
		ReadHeaderTimeout: 10 * time.Second,
	}

	errc := make(chan error, 1)
	go func() {
		log.Info("listening", "addr", cfg.Addr)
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
