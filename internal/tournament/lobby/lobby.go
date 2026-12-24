// Package lobby runs the queues of the Sit & Go: who enters, who leaves, and
// the start of a tournament when it fills up. The queue lives in the database,
// where a seat and its chips always change in one transaction; this package
// keeps in memory only who is connected.
package lobby

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"math/rand/v2"
	"slices"
	"strconv"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mathsant/pokerbagres-web/internal/account"
	"github.com/mathsant/pokerbagres-web/internal/db"
	"github.com/mathsant/pokerbagres-web/internal/table"
	"github.com/mathsant/pokerbagres-web/internal/tournament"
	"github.com/mathsant/pokerbagres-web/internal/wallet"
)

var (
	// ErrFull: the last seat was taken, or the tournament is not there.
	ErrFull = errors.New("lobby: tournament full")
	// ErrStarted refuses leaving a queue that already filled up.
	ErrStarted = errors.New("lobby: tournament already started")
	// ErrNotFound: no such result, or not for this account.
	ErrNotFound = errors.New("lobby: result not found")
)

// Entry is the tournament an account waits for or plays.
type Entry struct {
	ID       int64
	BuyIn    int64
	Seats    int
	Occupied int
	Code     string // of the table; "" while waiting
}

// Open is one tournament with free seats.
type Open struct {
	ID         int64
	BuyIn      int64
	Seats      int
	Occupied   int
	FirstPrize int64
}

const (
	opTimeout  = 10 * time.Second // of work that no request waits for
	retryPause = time.Second
)

// Lobby is safe for concurrent use.
type Lobby struct {
	pool *pgxpool.Pool
	q    *db.Queries
	cfg  tournament.Config
	reg  *table.Registry
	log  *slog.Logger

	ctx  context.Context // ends with Close
	stop context.CancelFunc

	mu       sync.Mutex
	watchers map[wallet.AccountID]map[*watcher]struct{}
	absent   map[wallet.AccountID]*time.Timer // running while nobody watches
}

type watcher struct{ changed chan struct{} }

// New returns a Lobby. It asks reg to report who ends a tournament, so it
// must run before reg.Load; Open comes after it.
func New(pool *pgxpool.Pool, cfg tournament.Config, reg *table.Registry, log *slog.Logger) *Lobby {
	ctx, stop := context.WithCancel(context.Background())
	l := &Lobby{
		pool: pool, q: db.New(pool), cfg: cfg, reg: reg, log: log, ctx: ctx, stop: stop,
		watchers: map[wallet.AccountID]map[*watcher]struct{}{}, absent: map[wallet.AccountID]*time.Timer{},
	}
	reg.OnTournamentEnd(l.notify)
	return l
}

// Config returns the values in use.
func (l *Lobby) Config() tournament.Config { return l.cfg }

// Open puts the menu up at the start of the server: one open tournament of
// each kind. The empty ones follow the configuration of now; the ones with
// people keep theirs until they fill up or empty.
func (l *Lobby) Open(ctx context.Context) error {
	rows, err := l.q.ListWaitingTournaments(ctx)
	if err != nil {
		return fmt.Errorf("list tournaments: %w", err)
	}
	for _, r := range rows {
		if r.Occupied == 0 {
			if err := l.reset(ctx, l.q, r.ID, offerOf(r.BuyIn, r.SeatCount)); err != nil {
				return err
			}
		}
	}
	for _, o := range l.cfg.Menu {
		if err := l.create(ctx, l.q, o); err != nil {
			return err
		}
	}
	queued, err := l.q.ListQueuedAccounts(ctx)
	if err != nil {
		return fmt.Errorf("list queue: %w", err)
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	for _, id := range queued {
		l.watchAbsence(wallet.AccountID(id))
	}
	return nil
}

// Close stops the timers of the queue. People stay in it.
func (l *Lobby) Close() {
	l.stop()
	l.mu.Lock()
	defer l.mu.Unlock()
	for _, t := range l.absent {
		t.Stop()
	}
}

func offerOf(buyIn int64, seats int16) tournament.Offer {
	return tournament.Offer{BuyIn: buyIn, Seats: int(seats)}
}

// create opens a tournament of the kind, unless there is one.
func (l *Lobby) create(ctx context.Context, q *db.Queries, o tournament.Offer) error {
	structure, err := json.Marshal(l.cfg.Structure)
	if err != nil {
		return err
	}
	if err := q.CreateTournament(ctx, db.CreateTournamentParams{
		BuyIn: o.BuyIn, SeatCount: int16(o.Seats), Structure: structure, CreatedAt: timestamptz(time.Now()),
	}); err != nil {
		return fmt.Errorf("create tournament: %w", err)
	}
	return nil
}

// reset gives an empty tournament the configuration of now, or takes it down
// if its kind left the menu.
func (l *Lobby) reset(ctx context.Context, q *db.Queries, id int64, o tournament.Offer) error {
	if !slices.Contains(l.cfg.Menu, o) {
		return q.CancelTournament(ctx, db.CancelTournamentParams{ID: id, FinishedAt: timestamptz(time.Now())})
	}
	structure, err := json.Marshal(l.cfg.Structure)
	if err != nil {
		return err
	}
	return q.SetTournamentStructure(ctx, db.SetTournamentStructureParams{ID: id, Structure: structure})
}

// List returns the open tournaments, cheapest first.
func (l *Lobby) List(ctx context.Context) ([]Open, error) {
	rows, err := l.q.ListWaitingTournaments(ctx)
	if err != nil {
		return nil, fmt.Errorf("list tournaments: %w", err)
	}
	list := make([]Open, 0, len(rows))
	for _, r := range rows {
		var s tournament.Structure
		if err := json.Unmarshal(r.Structure, &s); err != nil {
			return nil, fmt.Errorf("structure of the tournament: %w", err)
		}
		list = append(list, Open{
			ID: r.ID, BuyIn: r.BuyIn, Seats: int(r.SeatCount), Occupied: int(r.Occupied),
			FirstPrize: s.PrizesFor(r.BuyIn, int(r.SeatCount))[0],
		})
	}
	return list, nil
}

// Active returns the tournament the account waits for or plays, or nil.
func (l *Lobby) Active(ctx context.Context, id wallet.AccountID) (*Entry, error) {
	return active(ctx, l.q, id)
}

func active(ctx context.Context, q *db.Queries, id wallet.AccountID) (*Entry, error) {
	r, err := q.GetActiveTournament(ctx, int64(id))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("active tournament: %w", err)
	}
	return &Entry{
		ID: r.ID, BuyIn: r.BuyIn, Seats: int(r.SeatCount), Occupied: int(r.Occupied),
		Code: r.Code.String,
	}, nil
}

// Join takes a seat and the buy-in. Who takes the last seat also starts the
// tournament. Joining again the same one changes nothing.
func (l *Lobby) Join(ctx context.Context, id wallet.AccountID, tournamentID int64) error {
	var tell []wallet.AccountID
	code := "" // of the table, when it filled up
	err := pgx.BeginFunc(ctx, l.pool, func(tx pgx.Tx) error {
		q := l.q.WithTx(tx)
		// Accounts are always locked before anything else, as in the wallet.
		if _, err := wallet.Lock(ctx, q, id); err != nil {
			return err
		}
		in, err := active(ctx, q, id)
		if err != nil {
			return err
		}
		if in != nil && in.ID == tournamentID {
			return nil
		}
		if in != nil {
			return account.ErrInTournament
		}
		t, err := q.LockTournament(ctx, tournamentID)
		if errors.Is(err, pgx.ErrNoRows) || err == nil && t.Status != string(tournament.Waiting) {
			return ErrFull
		}
		if err != nil {
			return err
		}
		now := timestamptz(time.Now())
		entry, err := q.EnterTournament(ctx, db.EnterTournamentParams{TournamentID: t.ID, AccountID: int64(id), JoinedAt: now})
		if err != nil {
			return err
		}
		if err := wallet.Post(ctx, q, []wallet.Posting{{
			Account: id, Kind: wallet.TournamentBuyIn, Amount: -t.BuyIn, TournamentID: t.ID,
			Key: fmt.Sprintf("tournament:buy_in:%d", entry), At: now.Time,
		}}); err != nil {
			return err
		}
		players, err := q.ListTournamentPlayers(ctx, t.ID)
		if err != nil {
			return err
		}
		tell = accountsOf(players)
		if len(players) == int(t.SeatCount) {
			code, err = l.fill(ctx, q, t, players)
		}
		return err
	})
	if code != "" {
		// Even on error: the answer to the commit may be what was lost.
		l.launch(code, tell)
	}
	if err != nil {
		return err
	}
	l.mu.Lock()
	l.watchAbsence(id)
	l.mu.Unlock()
	l.notify(tell)
	return nil
}

// fill turns a full queue into a table, and opens the next one of its kind.
func (l *Lobby) fill(ctx context.Context, q *db.Queries, t db.Tournament, players []db.TournamentPlayer) (string, error) {
	var s tournament.Structure
	if err := json.Unmarshal(t.Structure, &s); err != nil {
		return "", fmt.Errorf("structure of the tournament: %w", err)
	}
	code, err := freeCode(ctx, q)
	if err != nil {
		return "", err
	}
	blinds := s.Blinds(0)
	tableID, err := q.CreateTable(ctx, db.CreateTableParams{
		Code: code, Name: "Sit & Go " + thousands(t.BuyIn), SmallBlind: blinds.Small, BigBlind: blinds.Big,
		SeatCount: t.SeatCount, Visibility: "private", ChipKind: "tournament",
	})
	if err != nil {
		return "", fmt.Errorf("create table: %w", err)
	}
	// The first hand moves the button from a random seat: still random.
	if err := q.UpdateTable(ctx, db.UpdateTableParams{
		ID: tableID, DealerSeat: int16(rand.IntN(int(t.SeatCount))), Status: string(table.TableOpen),
	}); err != nil {
		return "", err
	}
	for seat, p := range players {
		a, err := q.GetAccount(ctx, p.AccountID)
		if err != nil {
			return "", fmt.Errorf("get account: %w", err)
		}
		pgSeat := pgtype.Int2{Int16: int16(seat), Valid: true}
		if err := q.UpsertTablePlayer(ctx, db.UpsertTablePlayerParams{
			TableID: tableID, GuestID: string(table.AccountPlayer(wallet.AccountID(p.AccountID))),
			Nickname: a.Nickname.String, NicknameKey: a.NicknameKey.String, Seat: pgSeat,
			Stack: s.StartingStack, Status: string(table.StatusActive), SatSeq: int64(seat + 1),
		}); err != nil {
			return "", err
		}
		if err := q.SeatTournamentPlayer(ctx, db.SeatTournamentPlayerParams{ID: p.ID, Seat: pgSeat}); err != nil {
			return "", err
		}
	}
	if err := q.StartTournament(ctx, db.StartTournamentParams{
		ID: t.ID, TableID: pgtype.Int8{Int64: tableID, Valid: true}, StartedAt: timestamptz(time.Now()),
	}); err != nil {
		return "", err
	}
	if o := offerOf(t.BuyIn, t.SeatCount); slices.Contains(l.cfg.Menu, o) {
		if err := l.create(ctx, q, o); err != nil {
			return "", err
		}
	}
	return code, nil
}

// freeCode draws an invite code no table uses. A repeated one inside the
// transaction would end it.
func freeCode(ctx context.Context, q *db.Queries) (string, error) {
	for {
		code := table.NewCode()
		_, err := q.GetTableByCode(ctx, code)
		if errors.Is(err, pgx.ErrNoRows) {
			return code, nil
		}
		if err != nil {
			return "", err
		}
	}
}

// launch starts the table of a tournament that filled up. If the database
// fails now, it goes on trying and tells the players when it works.
func (l *Lobby) launch(code string, players []wallet.AccountID) {
	try := func() bool {
		ctx, cancel := context.WithTimeout(l.ctx, opTimeout)
		defer cancel()
		err := l.reg.StartTournament(ctx, code)
		if err != nil && !errors.Is(err, table.ErrNotFound) {
			l.log.Error("start tournament", "table", code, "error", err)
			return false
		}
		return true
	}
	if try() {
		return
	}
	go func() {
		for {
			select {
			case <-l.ctx.Done():
				return // the next start of the server loads the table
			case <-time.After(retryPause):
			}
			if try() {
				l.notify(players)
				return
			}
		}
	}()
}

// Leave gives the seat and the whole buy-in back. Leaving again changes
// nothing.
func (l *Lobby) Leave(ctx context.Context, id wallet.AccountID, tournamentID int64) error {
	var tell []wallet.AccountID
	err := pgx.BeginFunc(ctx, l.pool, func(tx pgx.Tx) error {
		q := l.q.WithTx(tx)
		if _, err := wallet.Lock(ctx, q, id); err != nil {
			return err
		}
		in, err := active(ctx, q, id)
		if err != nil || in == nil || in.ID != tournamentID {
			return err
		}
		t, err := q.LockTournament(ctx, tournamentID)
		if err != nil {
			return err
		}
		if t.Status != string(tournament.Waiting) {
			return ErrStarted
		}
		players, err := q.ListTournamentPlayers(ctx, t.ID)
		if err != nil {
			return err
		}
		tell = accountsOf(players)
		i := slices.Index(tell, id)
		if err := refund(ctx, q, t, players[i], t.BuyIn); err != nil {
			return err
		}
		if err := q.DeleteTournamentPlayer(ctx, players[i].ID); err != nil {
			return err
		}
		if len(players) == 1 {
			return l.reset(ctx, q, t.ID, offerOf(t.BuyIn, t.SeatCount))
		}
		return nil
	})
	if err == nil {
		l.notify(tell)
	}
	return err
}

func refund(ctx context.Context, q *db.Queries, t db.Tournament, p db.TournamentPlayer, amount int64) error {
	return wallet.Post(ctx, q, []wallet.Posting{{
		Account: wallet.AccountID(p.AccountID), Kind: wallet.TournamentRefund, Amount: amount, TournamentID: t.ID,
		Key: fmt.Sprintf("tournament:refund:%d", p.ID), At: time.Now().UTC(),
	}})
}

func accountsOf(players []db.TournamentPlayer) []wallet.AccountID {
	ids := make([]wallet.AccountID, len(players))
	for i, p := range players {
		ids[i] = wallet.AccountID(p.AccountID)
	}
	return ids
}

// Watch reports that a page of the account is connected, until stop is
// called. changed receives something whenever Active may have changed.
func (l *Lobby) Watch(id wallet.AccountID) (changed <-chan struct{}, stop func()) {
	w := &watcher{changed: make(chan struct{}, 1)}
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.watchers[id] == nil {
		l.watchers[id] = map[*watcher]struct{}{}
	}
	l.watchers[id][w] = struct{}{}
	if t := l.absent[id]; t != nil {
		t.Stop()
		delete(l.absent, id)
	}
	return w.changed, func() {
		l.mu.Lock()
		defer l.mu.Unlock()
		delete(l.watchers[id], w)
		if len(l.watchers[id]) == 0 {
			delete(l.watchers, id)
			l.watchAbsence(id)
		}
	}
}

// notify wakes the pages of these accounts. A page that did not read the last
// signal yet needs no other one.
func (l *Lobby) notify(ids []wallet.AccountID) {
	l.mu.Lock()
	defer l.mu.Unlock()
	for _, id := range ids {
		for w := range l.watchers[id] {
			select {
			case w.changed <- struct{}{}:
			default:
			}
		}
	}
}

// watchAbsence takes the account out of the queue if no page of it connects
// in time. The caller holds mu.
func (l *Lobby) watchAbsence(id wallet.AccountID) {
	if len(l.watchers[id]) > 0 || l.absent[id] != nil || l.ctx.Err() != nil {
		return
	}
	var t *time.Timer
	t = time.AfterFunc(l.cfg.QueueGrace, func() {
		l.mu.Lock()
		current := l.absent[id] == t
		if current {
			delete(l.absent, id)
		}
		l.mu.Unlock()
		if current {
			l.dropAbsent(id)
		}
	})
	l.absent[id] = t
}

func (l *Lobby) dropAbsent(id wallet.AccountID) {
	ctx, cancel := context.WithTimeout(l.ctx, opTimeout)
	defer cancel()
	in, err := l.Active(ctx, id)
	if err == nil && in != nil && in.Code == "" {
		err = l.Leave(ctx, id, in.ID)
	}
	if err != nil && !errors.Is(err, ErrStarted) {
		l.log.Error("take an absent account out of the queue", "error", err)
		l.mu.Lock()
		l.watchAbsence(id) // tries again after another wait
		l.mu.Unlock()
	}
}

// thousands writes 1000 as 1.000, as the pages do.
func thousands(n int64) string {
	s := strconv.FormatInt(n, 10)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "." + s[i:]
	}
	return s
}

func timestamptz(t time.Time) pgtype.Timestamptz {
	return pgtype.Timestamptz{Time: t.UTC(), Valid: true}
}
