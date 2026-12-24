package lobby

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math/rand/v2"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mathsant/pokerbagres-web/internal/account"
	"github.com/mathsant/pokerbagres-web/internal/db"
	"github.com/mathsant/pokerbagres-web/internal/dbtest"
	"github.com/mathsant/pokerbagres-web/internal/poker"
	"github.com/mathsant/pokerbagres-web/internal/table"
	"github.com/mathsant/pokerbagres-web/internal/tournament"
	"github.com/mathsant/pokerbagres-web/internal/wallet"
)

type fixture struct {
	pool *pgxpool.Pool
	cfg  tournament.Config
	reg  *table.Registry
	*Lobby
}

// quick has tournaments that end in a moment.
func quick() tournament.Config {
	c := tournament.DefaultConfig()
	c.Enabled = true
	c.StartDelay, c.ResumeDelay, c.AwayTime = time.Millisecond, time.Millisecond, time.Millisecond
	c.LevelTime = 50 * time.Millisecond
	return c
}

func rules() table.Rules {
	r := table.DefaultRules()
	r.Accounts = true
	r.DealGrace, r.FoldPause, r.ShowdownPause, r.RunoutStreetPause = 0, time.Millisecond, time.Millisecond, 0
	return r
}

func setup(t *testing.T, cfg tournament.Config) *fixture {
	t.Helper()
	f := &fixture{pool: dbtest.Schema(t, true), cfg: cfg}
	f.boot(t)
	return f
}

// boot starts the server again over the same database.
func (f *fixture) boot(t *testing.T) {
	t.Helper()
	log := slog.New(slog.DiscardHandler)
	reg := table.NewRegistry(table.NewPgStore(f.pool), rules(), table.CryptoShuffle, log)
	presence := account.NewPresence()
	reg.OnTournamentEnd(presence.Notify)
	l := New(f.pool, f.cfg, reg, presence, log)
	if err := reg.Load(t.Context()); err != nil {
		t.Fatal(err)
	}
	if err := l.Open(t.Context()); err != nil {
		t.Fatal(err)
	}
	f.reg, f.Lobby = reg, l
	t.Cleanup(func() { l.Close(); reg.Shutdown(context.Background()) })
}

// crash stops everything in memory, as a server that dies.
func (f *fixture) crash() {
	f.Close()
	f.reg.Shutdown(context.Background())
}

func (f *fixture) account(t *testing.T, nick string, chips int64) wallet.AccountID {
	t.Helper()
	var id int64
	if err := f.pool.QueryRow(t.Context(), `INSERT INTO accounts (google_subject, email, email_key, nickname, nickname_key)
		VALUES ($1, $1, lower($1), $1, lower($1)) RETURNING id`, nick).Scan(&id); err != nil {
		t.Fatal(err)
	}
	if err := wallet.PostWelcome(t.Context(), db.New(f.pool), wallet.AccountID(id), chips, time.Now()); err != nil {
		t.Fatal(err)
	}
	return wallet.AccountID(id)
}

func (f *fixture) accounts(t *testing.T, n int) []wallet.AccountID {
	t.Helper()
	ids := make([]wallet.AccountID, n)
	for i := range ids {
		ids[i] = f.account(t, fmt.Sprintf("Player%d", i), 15000)
	}
	return ids
}

func (f *fixture) scan(t *testing.T, sql string, args ...any) (n int64) {
	t.Helper()
	if err := f.pool.QueryRow(t.Context(), sql, args...).Scan(&n); err != nil {
		t.Fatalf("%s: %v", sql, err)
	}
	return n
}

func (f *fixture) exec(t *testing.T, sql string) {
	t.Helper()
	if _, err := f.pool.Exec(t.Context(), sql); err != nil {
		t.Fatalf("%s: %v", sql, err)
	}
}

func (f *fixture) balance(t *testing.T, id wallet.AccountID) int64 {
	t.Helper()
	return f.scan(t, "SELECT sum(amount) FROM wallet_entries WHERE account_id = $1", int64(id))
}

// open returns the open tournament of a kind.
func (f *fixture) open(t *testing.T, buyIn int64, seats int) Open {
	t.Helper()
	list, err := f.List(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	for _, o := range list {
		if o.BuyIn == buyIn && o.Seats == seats {
			return o
		}
	}
	t.Fatalf("no tournament %dx%d in %+v", buyIn, seats, list)
	return Open{}
}

func (f *fixture) join(t *testing.T, id wallet.AccountID, tournamentID int64) {
	t.Helper()
	if err := f.Join(t.Context(), id, tournamentID); err != nil {
		t.Fatal(err)
	}
}

func (f *fixture) active(t *testing.T, id wallet.AccountID) *Entry {
	t.Helper()
	e, err := f.Active(t.Context(), id)
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func eventually(t *testing.T, what string, ok func() bool) {
	t.Helper()
	for end := time.Now().Add(20 * time.Second); !ok(); time.Sleep(5 * time.Millisecond) {
		if time.Now().After(end) {
			t.Fatalf("timed out waiting for %s", what)
		}
	}
}

func TestMenu(t *testing.T) {
	f := setup(t, tournament.DefaultConfig())
	list, err := f.List(t.Context())
	if err != nil || len(list) != 4 {
		t.Fatalf("menu = %+v, %v", list, err)
	}
	want := []Open{{0, 500, 2, 0, 1000}, {0, 1000, 4, 0, 2600}, {0, 1000, 6, 0, 3000}, {0, 5000, 6, 0, 15000}}
	for i, o := range list {
		o.ID = 0
		if o != want[i] {
			t.Errorf("offer %d = %+v, want %+v", i, o, want[i])
		}
	}

	// A new configuration: the empty ones follow it, the one with people does not.
	ana := f.account(t, "Ana", 15000)
	f.join(t, ana, f.open(t, 1000, 4).ID)
	f.crash()
	f.cfg.Menu = []tournament.Offer{{BuyIn: 500, Seats: 2}, {BuyIn: 2000, Seats: 3}}
	f.cfg.StartingStack = 9000
	f.boot(t)
	list, _ = f.List(t.Context())
	if len(list) != 3 || list[1].BuyIn != 1000 || list[1].Occupied != 1 || list[2].BuyIn != 2000 {
		t.Fatalf("after the change: %+v", list)
	}
	if n := f.scan(t, "SELECT (structure->>'StartingStack')::bigint FROM tournaments WHERE id = $1", list[1].ID); n != 1500 {
		t.Errorf("the one with people starts with %d", n)
	}
	if n := f.scan(t, "SELECT (structure->>'StartingStack')::bigint FROM tournaments WHERE id = $1", list[0].ID); n != 9000 {
		t.Errorf("the empty one starts with %d", n)
	}
	if err := f.Leave(t.Context(), ana, list[1].ID); err != nil {
		t.Fatal(err)
	}
	if list, _ = f.List(t.Context()); len(list) != 2 {
		t.Errorf("an empty one out of the menu stays: %+v", list)
	}
}

func TestJoinAndLeave(t *testing.T) {
	f := setup(t, tournament.DefaultConfig())
	ctx := t.Context()
	ana, poor := f.account(t, "Ana", 15000), f.account(t, "Bia", 999)
	four, six := f.open(t, 1000, 4), f.open(t, 1000, 6)

	for range 2 { // repeating does not charge again
		f.join(t, ana, four.ID)
		if b := f.balance(t, ana); b != 14000 {
			t.Fatalf("balance %d", b)
		}
	}
	if e := f.active(t, ana); e == nil || e.ID != four.ID || e.Code != "" || e.Occupied != 1 || e.Seats != 4 || e.BuyIn != 1000 {
		t.Fatalf("active = %+v", e)
	}
	if err := f.Join(ctx, ana, six.ID); !errors.Is(err, account.ErrInTournament) {
		t.Fatalf("second tournament: %v", err)
	}
	if err := f.Join(ctx, poor, four.ID); !errors.Is(err, wallet.ErrInsufficientFunds) {
		t.Fatalf("no funds: %v", err)
	}
	if err := f.Join(ctx, poor, 12345); !errors.Is(err, ErrFull) {
		t.Fatalf("no such tournament: %v", err)
	}
	if err := f.Join(ctx, 999, four.ID); !errors.Is(err, wallet.ErrAccountGone) {
		t.Fatalf("no such account: %v", err)
	}
	if o := f.open(t, 1000, 4); o.Occupied != 1 {
		t.Fatalf("refusals took seats: %+v", o)
	}
	for range 2 { // nor give back twice
		if err := f.Leave(ctx, ana, four.ID); err != nil {
			t.Fatal(err)
		}
		if b := f.balance(t, ana); b != 15000 {
			t.Fatalf("balance %d after leaving", b)
		}
	}
	f.join(t, ana, four.ID) // another entry, charged again
	if b := f.balance(t, ana); b != 14000 {
		t.Fatalf("balance %d after coming back", b)
	}
}

// The same request many times at once books one entry and one refund.
func TestSimultaneousRequests(t *testing.T) {
	f := setup(t, tournament.DefaultConfig())
	ana := f.account(t, "Ana", 1000)
	four, six := f.open(t, 1000, 4), f.open(t, 1000, 6)
	together := func(n int, do func(i int) error) (failed int) {
		var wg sync.WaitGroup
		var mu sync.Mutex
		for i := range n {
			wg.Go(func() {
				if do(i) != nil {
					mu.Lock()
					failed++
					mu.Unlock()
				}
			})
		}
		wg.Wait()
		return failed
	}
	if n := together(10, func(int) error { return f.Join(t.Context(), ana, four.ID) }); n != 0 {
		t.Fatalf("%d repeated joins failed", n)
	}
	if n := together(10, func(int) error { return f.Leave(t.Context(), ana, four.ID) }); n != 0 {
		t.Fatalf("%d repeated leaves failed", n)
	}
	if n := f.scan(t, "SELECT count(*) FROM wallet_entries WHERE account_id = $1", int64(ana)); n != 3 || f.balance(t, ana) != 1000 {
		t.Fatalf("%d entries, balance %d", n, f.balance(t, ana))
	}
	if n := together(2, func(i int) error { return f.Join(t.Context(), ana, []int64{four.ID, six.ID}[i]) }); n != 1 {
		t.Fatalf("%d refused of two different tournaments", n)
	}

	// Ten people for two seats.
	var ids []wallet.AccountID
	for i := range 10 {
		ids = append(ids, f.account(t, fmt.Sprintf("P%d", i), 500))
	}
	two := f.open(t, 500, 2)
	if n := together(10, func(i int) error { return f.Join(t.Context(), ids[i], two.ID) }); n != 8 {
		t.Fatalf("%d refused, want 8", n)
	}
	if n := f.scan(t, "SELECT count(*) FROM tournament_players WHERE tournament_id = $1", two.ID); n != 2 {
		t.Fatalf("%d seats taken", n)
	}
	if n := f.scan(t, "SELECT count(*) FROM wallet_entries WHERE tournament_id = $1", two.ID); n != 2 {
		t.Fatalf("%d entries charged", n)
	}
	if o := f.open(t, 500, 2); o.ID == two.ID || o.Occupied != 0 {
		t.Fatalf("no new one: %+v", o)
	}
}

func TestStart(t *testing.T) {
	f := setup(t, tournament.DefaultConfig())
	ids := f.accounts(t, 2)
	two := f.open(t, 500, 2)
	changed, stop := f.presence.Watch(ids[1])
	defer stop()
	f.join(t, ids[1], two.ID)
	<-changed
	f.join(t, ids[0], two.ID)
	<-changed
	e := f.active(t, ids[1])
	if e == nil || e.Code == "" || e.Occupied != 2 {
		t.Fatalf("active = %+v", e)
	}
	if err := f.Leave(t.Context(), ids[0], two.ID); !errors.Is(err, ErrStarted) {
		t.Fatalf("left after it filled up: %v", err)
	}
	tbl, err := f.reg.Get(t.Context(), e.Code)
	if err != nil {
		t.Fatal(err)
	}
	ch, gone, err := tbl.Connect(t.Context(), table.AccountPlayer(ids[1]))
	if err != nil {
		t.Fatal(err)
	}
	defer gone()
	v := (<-ch).(table.TableView)
	if v.You.Seat != 0 || v.Table.Name != "Sit & Go 500" || v.Seats[1].Nickname != "Player0" || v.Seats[0].Stack != 1500 || v.Tournament.StartsIn <= 9*time.Second {
		t.Fatalf("seats out of the order of entry: %+v %+v", v.You, v.Tournament)
	}
}

func TestLeavesWhenAbsent(t *testing.T) {
	cfg := tournament.DefaultConfig()
	cfg.QueueGrace = 300 * time.Millisecond
	f := setup(t, cfg)
	ids := f.accounts(t, 2)
	four := f.open(t, 1000, 4)
	_, stopA := f.presence.Watch(ids[0])
	_, stopB := f.presence.Watch(ids[0]) // two pages
	f.join(t, ids[0], four.ID)
	f.join(t, ids[1], four.ID) // no page at all
	stopA()
	eventually(t, "the one with no page to leave", func() bool { return f.active(t, ids[1]) == nil })
	if f.balance(t, ids[1]) != 15000 {
		t.Error("no refund")
	}
	time.Sleep(cfg.QueueGrace)
	if f.active(t, ids[0]) == nil {
		t.Fatal("left with a page open")
	}
	stopB()
	_, stopC := f.presence.Watch(ids[0]) // back in time
	time.Sleep(2 * cfg.QueueGrace)
	if f.active(t, ids[0]) == nil {
		t.Fatal("left after coming back in time")
	}
	stopC()

	// The wait starts again after a restart.
	f.crash()
	f.boot(t)
	eventually(t, "leaving after the restart", func() bool { return f.active(t, ids[0]) == nil })
	if f.balance(t, ids[0]) != 15000 {
		t.Error("no refund after the restart")
	}
}

// An operation that fails halfway leaves nothing.
func TestAllOrNothing(t *testing.T) {
	f := setup(t, tournament.DefaultConfig())
	ana := f.account(t, "Ana", 15000)
	four := f.open(t, 1000, 4)
	f.exec(t, `CREATE FUNCTION fail() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'down'; END $$`)

	f.exec(t, `CREATE TRIGGER down BEFORE INSERT ON wallet_entries FOR EACH ROW EXECUTE FUNCTION fail()`)
	if f.Join(t.Context(), ana, four.ID) == nil {
		t.Fatal("joined with the wallet down")
	}
	f.exec(t, `DROP TRIGGER down ON wallet_entries`)
	if f.active(t, ana) != nil || f.balance(t, ana) != 15000 {
		t.Fatal("half an entry")
	}

	f.join(t, ana, four.ID)
	f.exec(t, `CREATE TRIGGER down BEFORE DELETE ON tournament_players FOR EACH ROW EXECUTE FUNCTION fail()`)
	if f.Leave(t.Context(), ana, four.ID) == nil {
		t.Fatal("left with the queue down")
	}
	f.exec(t, `DROP TRIGGER down ON tournament_players`)
	if f.active(t, ana) == nil || f.balance(t, ana) != 14000 {
		t.Fatal("half a refund")
	}
}

// Someone at a wallet table may wait for a tournament and play it.
func TestOtherTablesAllowed(t *testing.T) {
	f := setup(t, tournament.DefaultConfig())
	ids := f.accounts(t, 2)
	code, err := f.reg.Create(t.Context(), table.AccountPlayer(ids[0]), table.CreateConfig{Name: "Mesa", SmallBlind: 25, BigBlind: 50, Seats: 6, Wallet: true})
	if err != nil {
		t.Fatal(err)
	}
	tbl, err := f.reg.Get(t.Context(), code)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tbl.SitWithWallet(t.Context(), ids[0], "Player0", 5000); err != nil {
		t.Fatal(err)
	}
	two := f.open(t, 500, 2)
	f.join(t, ids[0], two.ID)
	f.join(t, ids[1], two.ID)
	if e := f.active(t, ids[0]); e == nil || e.Code == "" {
		t.Fatalf("active = %+v", e)
	}
	if b := f.balance(t, ids[0]); b != 9500 {
		t.Fatalf("balance %d", b)
	}
	// And the other way round.
	if _, err := tbl.SitWithWallet(t.Context(), ids[1], "Player1", 5000); err != nil {
		t.Fatalf("a player of a tournament cannot sit elsewhere: %v", err)
	}
}

// play acts at random for a player until the table closes or ctx ends.
func (f *fixture) play(ctx context.Context, code string, id wallet.AccountID, rng *rand.Rand) error {
	tbl, err := f.reg.Get(ctx, code)
	if err != nil {
		return err
	}
	me := table.AccountPlayer(id)
	ch, gone, err := tbl.Connect(ctx, me)
	if err != nil {
		return err
	}
	defer gone()
	for {
		var m table.Outbound
		select {
		case <-ctx.Done(): // Shutdown leaves the channel open
			return ctx.Err()
		case next, open := <-ch:
			if !open {
				return nil
			}
			m = next
		}
		v, ok := m.(table.TableView)
		if !ok || v.You.Legal == nil {
			continue
		}
		types := v.You.Legal.Types
		a := poker.Action{Type: types[rng.IntN(len(types))]}
		if a.Type == poker.Bet || a.Type == poker.Raise {
			a.Type = poker.AllIn
			if !slices.Contains(types, poker.AllIn) {
				a.Type = poker.Fold
			}
		}
		// Refused when the state moved on: another view is coming.
		_ = tbl.Do(ctx, me, table.PlayerAction{ActionSeq: v.StateSeq, Action: a})
	}
}

// Many tournaments at once, with the server restarting in the middle: chips
// are never created or lost, and everything paid in is paid out.
func TestConservation(t *testing.T) {
	f := setup(t, quick())
	const players = 24
	ids := f.accounts(t, players)
	check := func(when string) {
		t.Helper()
		if n := f.scan(t, `SELECT count(*) FROM (
			SELECT g.id FROM tournaments g JOIN tournament_players p ON p.tournament_id = g.id
			JOIN table_players tp ON tp.table_id = g.table_id AND tp.seat = p.seat
			WHERE g.table_id IS NOT NULL GROUP BY g.id, g.seat_count
			HAVING sum(tp.stack) <> 1500 * g.seat_count OR count(*) <> g.seat_count) bad`); n != 0 {
			t.Errorf("%s: %d tournaments with the wrong chips", when, n)
		}
		// Buy-ins minus refunds and prizes = what is still to be paid.
		if n := f.scan(t, `SELECT count(*) FROM (
			SELECT g.id FROM tournaments g
			LEFT JOIN LATERAL (SELECT coalesce(sum(-amount), 0) AS kept FROM wallet_entries e WHERE e.tournament_id = g.id) w ON true
			LEFT JOIN LATERAL (SELECT count(*) AS n, coalesce(sum(prize), 0) AS paid FROM tournament_players p WHERE p.tournament_id = g.id) p ON true
			WHERE w.kept <> CASE WHEN g.status = 'finished' THEN 0 ELSE p.n * g.buy_in - p.paid END) bad`); n != 0 {
			t.Errorf("%s: %d tournaments with the wrong pool", when, n)
		}
		if n := f.scan(t, `SELECT count(*) FROM (SELECT account_id FROM wallet_entries GROUP BY account_id HAVING sum(amount) < 0) bad`); n != 0 {
			t.Errorf("%s: %d negative balances", when, n)
		}
	}
	// round has everyone in some tournament until the time is up.
	round := func(d time.Duration) {
		ctx, cancel := context.WithTimeout(t.Context(), d)
		defer cancel()
		var wg sync.WaitGroup
		for i, id := range ids {
			wg.Go(func() {
				rng := rand.New(rand.NewPCG(uint64(i), uint64(d)))
				_, stop := f.presence.Watch(id)
				defer stop()
				for ctx.Err() == nil {
					e, err := f.Active(ctx, id)
					if err == nil && e != nil && e.Code != "" {
						_ = f.play(ctx, e.Code, id, rng)
						continue
					}
					if err == nil && e == nil {
						if list, err := f.List(ctx); err == nil {
							_ = f.Join(ctx, id, list[rng.IntN(len(list))].ID)
						}
					} else if err == nil && rng.IntN(20) == 0 {
						_ = f.Leave(ctx, id, e.ID)
					}
					time.Sleep(time.Millisecond)
				}
			})
		}
		wg.Wait()
	}
	for i := range 3 {
		round(2 * time.Second)
		check(fmt.Sprintf("round %d", i))
		f.crash()
		f.boot(t)
		check(fmt.Sprintf("restart %d", i))
	}
	if n := f.scan(t, "SELECT count(*) FROM tournaments WHERE status = 'finished'"); n < 5 {
		t.Errorf("only %d tournaments ended", n)
	} else {
		t.Logf("%d tournaments ended", n)
	}
	f.crash()
	if err := CancelAll(t.Context(), f.pool, false, slog.New(slog.DiscardHandler)); err != nil {
		t.Fatal(err)
	}
	if n := f.scan(t, "SELECT coalesce(sum(amount), 0) FROM wallet_entries WHERE tournament_id IS NOT NULL"); n != 0 {
		t.Errorf("%d chips lost or made after cancelling the rest", -n)
	}
	if n := f.scan(t, "SELECT sum(amount) FROM wallet_entries"); n != players*15000 {
		t.Errorf("%d chips in the wallets, want %d", n, players*15000)
	}
}
