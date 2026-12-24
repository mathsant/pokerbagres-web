package league

import (
	"context"
	"errors"
	"log/slog"
	"slices"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mathsant/pokerbagres-web/internal/account"
	"github.com/mathsant/pokerbagres-web/internal/db"
	"github.com/mathsant/pokerbagres-web/internal/dbtest"
	"github.com/mathsant/pokerbagres-web/internal/table"
	"github.com/mathsant/pokerbagres-web/internal/wallet"
)

type fixture struct {
	pool     *pgxpool.Pool
	cfg      Config
	reg      *table.Registry
	presence *account.Presence
	stopped  bool
	*Service
}

// setup has matches that play themselves: nobody acts in time, and the blinds
// end them in a moment.
func setup(t *testing.T, change func(*Config)) *fixture {
	t.Helper()
	cfg := DefaultConfig()
	cfg.Enabled = true
	cfg.Structure.StartDelay, cfg.Structure.ResumeDelay, cfg.Structure.AwayTime = time.Millisecond, time.Millisecond, time.Millisecond
	cfg.Structure.LevelTime = 50 * time.Millisecond
	if change != nil {
		change(&cfg)
	}
	f := &fixture{pool: dbtest.Schema(t, true), cfg: cfg}
	f.boot(t)
	return f
}

// boot starts the server again over the same database.
func (f *fixture) boot(t *testing.T) {
	t.Helper()
	log := slog.New(slog.DiscardHandler)
	rules := table.DefaultRules()
	rules.Accounts = true
	rules.TurnTime, rules.ReserveTime = time.Millisecond, time.Millisecond
	rules.DealGrace, rules.FoldPause, rules.ShowdownPause, rules.RunoutStreetPause = 0, time.Millisecond, time.Millisecond, 0
	f.presence = account.NewPresence()
	f.reg = table.NewRegistry(table.NewPgStore(f.pool), rules, table.CryptoShuffle, log)
	f.reg.OnTournamentEnd(f.presence.Notify)
	f.Service = New(f.pool, f.cfg, f.reg, f.presence, log)
	if err := f.reg.Load(t.Context()); err != nil {
		t.Fatal(err)
	}
	f.Open()
	f.stopped = false
	t.Cleanup(f.crash)
}

// crash stops everything in memory, as a server that dies.
func (f *fixture) crash() {
	if f.stopped {
		return
	}
	f.stopped = true
	f.Close()
	f.reg.Shutdown(context.Background())
}

func (f *fixture) account(t *testing.T, nick string) wallet.AccountID {
	t.Helper()
	var id int64
	if err := f.pool.QueryRow(t.Context(), `INSERT INTO accounts (google_subject, email, email_key, nickname, nickname_key)
		VALUES ($1, $1, lower($1), $1, lower($1)) RETURNING id`, nick).Scan(&id); err != nil {
		t.Fatal(err)
	}
	if err := wallet.PostWelcome(t.Context(), db.New(f.pool), wallet.AccountID(id), 15000, time.Now()); err != nil {
		t.Fatal(err)
	}
	return wallet.AccountID(id)
}

func (f *fixture) scan(t *testing.T, sql string, args ...any) (n int64) {
	t.Helper()
	if err := f.pool.QueryRow(t.Context(), sql, args...).Scan(&n); err != nil {
		t.Fatalf("%s: %v", sql, err)
	}
	return n
}

// league creates one with these members; the first is the organizer.
func (f *fixture) league(t *testing.T, matches int, nicks ...string) (id int64, members []wallet.AccountID) {
	t.Helper()
	for _, n := range nicks {
		members = append(members, f.account(t, n))
	}
	id, err := f.Create(t.Context(), members[0], "Liga dos Bagres", matches)
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range members[1:] {
		f.joins(t, m, f.view(t, members[0], id).InviteCode)
	}
	return id, members
}

func (f *fixture) joins(t *testing.T, who wallet.AccountID, code string) {
	t.Helper()
	if _, err := f.Join(t.Context(), who, code); err != nil {
		t.Fatal(err)
	}
}

func (f *fixture) view(t *testing.T, you wallet.AccountID, id int64) View {
	t.Helper()
	v, err := f.View(t.Context(), you, id)
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func wantErr(t *testing.T, what string, got, want error) {
	t.Helper()
	if !errors.Is(got, want) {
		t.Errorf("%s: %v, want %v", what, got, want)
	}
}

func eventually(t *testing.T, what string, ok func() bool) {
	t.Helper()
	for end := time.Now().Add(20 * time.Second); !ok(); time.Sleep(10 * time.Millisecond) {
		if time.Now().After(end) {
			t.Fatalf("timed out waiting for %s", what)
		}
	}
}

func TestCreateAndInvite(t *testing.T) {
	f := setup(t, func(c *Config) { c.MaxLeagues, c.MaxMembers = 2, 3 })
	ctx := t.Context()
	ana, bia, caio, duda := f.account(t, "Ana"), f.account(t, "Bia"), f.account(t, "Caio"), f.account(t, "Duda")

	for _, name := range []string{"", "  ", "abcdefghijklmnopqrstuvwxy"} {
		_, err := f.Create(ctx, ana, name, 8)
		wantErr(t, "name "+name, err, ErrInvalidName)
	}
	for _, n := range []int{0, 31} {
		_, err := f.Create(ctx, ana, "Liga", n)
		wantErr(t, "matches", err, ErrInvalidCount)
	}
	id, err := f.Create(ctx, ana, " Liga ", 8)
	if err != nil {
		t.Fatal(err)
	}
	v := f.view(t, ana, id)
	if v.Name != "Liga" || !v.Organizer || v.Season != 1 || v.Matches != 8 || v.Played != 0 || v.Over || !v.CanAdd || len(v.Ranking) != 1 {
		t.Fatalf("view = %+v", v)
	}

	_, err = f.View(ctx, bia, id)
	wantErr(t, "a stranger", err, ErrNotFound)
	_, err = f.View(ctx, bia, id+100)
	wantErr(t, "no league", err, ErrNotFound)
	for _, you := range []wallet.AccountID{0, bia} {
		if inv, err := f.Invite(ctx, v.InviteCode, you); err != nil || inv != (Invite{Name: "Liga", Members: 1}) {
			t.Fatalf("invite = %+v, %v", inv, err)
		}
	}
	for range 2 {
		f.joins(t, bia, v.InviteCode)
	}
	if inv, _ := f.Invite(ctx, v.InviteCode, bia); inv.LeagueID != id || inv.Members != 2 {
		t.Errorf("invite of a member = %+v", inv)
	}
	if v := f.view(t, bia, id); v.Organizer || len(v.Members) != 2 || !v.Members[1].You || !v.Members[0].Organizer {
		t.Errorf("view of Bia = %+v", v)
	}

	// A changed invite, and a removed member, do not come back.
	if err := f.ChangeInvite(ctx, ana, id); err != nil {
		t.Fatal(err)
	}
	_, err = f.Join(ctx, caio, v.InviteCode)
	wantErr(t, "the old invite", err, ErrInviteNotFound)
	_, err = f.Invite(ctx, v.InviteCode, caio)
	wantErr(t, "the old invite", err, ErrInviteNotFound)
	v = f.view(t, ana, id)
	if err := f.RemoveMember(ctx, ana, id, v.Members[1].ID); err != nil {
		t.Fatal(err)
	}
	_, err = f.Join(ctx, bia, v.InviteCode)
	wantErr(t, "a removed member", err, ErrInviteNotFound)
	_, err = f.View(ctx, bia, id)
	wantErr(t, "a removed member", err, ErrNotFound)

	// Limits.
	code := f.view(t, ana, id).InviteCode
	f.joins(t, bia, code)
	f.joins(t, caio, code)
	_, err = f.Join(ctx, duda, code)
	wantErr(t, "a full league", err, ErrLeagueFull)
	if _, err := f.Create(ctx, caio, "Outra", 1); err != nil {
		t.Fatal(err)
	}
	_, err = f.Create(ctx, caio, "Terceira", 1)
	wantErr(t, "one league too many", err, ErrTooManyLeagues)
	f.joins(t, caio, code) // already in: the limit does not matter
	if list, err := f.List(ctx, caio); err != nil || len(list) != 2 || list[0].Members != 3 || list[1].Name != "Outra" {
		t.Errorf("list = %+v, %v", list, err)
	}
}

// Only the organizer runs the league, and a stranger does not even see it.
func TestPermissions(t *testing.T) {
	f := setup(t, nil)
	ctx := t.Context()
	id, m := f.league(t, 3, "Ana", "Bia", "Caio")
	stranger := f.account(t, "Duda")
	at := time.Now().Add(time.Hour)
	if err := f.Schedule(ctx, m[0], id, at); err != nil {
		t.Fatal(err)
	}
	v := f.view(t, m[0], id)
	match, caio := v.Open[0].ID, v.Members[2].ID
	for name, do := range map[string]func(by wallet.AccountID) error{
		"invite":     func(by wallet.AccountID) error { return f.ChangeInvite(ctx, by, id) },
		"remove":     func(by wallet.AccountID) error { return f.RemoveMember(ctx, by, id, caio) },
		"schedule":   func(by wallet.AccountID) error { return f.Schedule(ctx, by, id, at.Add(time.Hour)) },
		"cancel":     func(by wallet.AccountID) error { return f.CancelMatch(ctx, by, id, match) },
		"end season": func(by wallet.AccountID) error { return f.EndSeason(ctx, by, id) },
		"new season": func(by wallet.AccountID) error { return f.StartSeason(ctx, by, id, 3) },
	} {
		wantErr(t, name+" by a member", do(m[1]), ErrNotOrganizer)
		wantErr(t, name+" by a stranger", do(stranger), ErrNotFound)
	}
	wantErr(t, "confirm by a stranger", f.Confirm(ctx, stranger, id, match, true), ErrNotFound)
	other, err := f.Create(ctx, stranger, "Outra", 1)
	if err != nil {
		t.Fatal(err)
	}
	wantErr(t, "a match of another league", f.CancelMatch(ctx, stranger, other, match), ErrMatchNotOpen)
	if after := f.view(t, m[0], id); len(after.Members) != 3 || len(after.Open) != 1 || after.InviteCode != v.InviteCode {
		t.Errorf("a refusal changed something: %+v", after)
	}
}

// The oldest member takes over from an organizer who goes away.
func TestOrganizerLeaves(t *testing.T) {
	f := setup(t, nil)
	ctx := t.Context()
	id, m := f.league(t, 3, "Ana", "Bia", "Caio")
	if err := f.Schedule(ctx, m[0], id, time.Now().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	v := f.view(t, m[0], id)
	if err := f.Confirm(ctx, m[0], id, v.Open[0].ID, true); err != nil {
		t.Fatal(err)
	}
	if err := f.RemoveMember(ctx, m[0], id, v.Members[0].ID); err != nil {
		t.Fatal(err)
	}
	after := f.view(t, m[1], id)
	if !after.Organizer || len(after.Members) != 2 || len(after.Open[0].Confirmed) != 0 || after.InviteCode != v.InviteCode {
		t.Fatalf("after Ana left: %+v", after)
	}

	// Deleting the account is leaving every league.
	rules := table.DefaultRules()
	sessions := account.NewSessions(f.pool, time.Hour, time.Now)
	accounts := account.NewService(f.pool, sessions, rules.AccountNickname, 1, time.Now)
	if _, err := accounts.Delete(ctx, m[1]); err != nil {
		t.Fatal(err)
	}
	if v := f.view(t, m[2], id); !v.Organizer || len(v.Members) != 1 {
		t.Fatalf("after Bia deleted the account: %+v", v)
	}
	if err := f.RemoveMember(ctx, m[2], id, after.Members[1].ID); err != nil {
		t.Fatal(err)
	}
	_, err := f.Join(ctx, m[0], after.InviteCode)
	wantErr(t, "a league with nobody", err, ErrInviteNotFound)
}

func TestSchedule(t *testing.T) {
	f := setup(t, nil)
	ctx := t.Context()
	id, m := f.league(t, 2, "Ana", "Bia")
	at := time.Now().Add(48 * time.Hour)
	for name, bad := range map[string]time.Time{"past": time.Now().Add(-time.Minute), "far": time.Now().Add(366 * 24 * time.Hour)} {
		wantErr(t, name, f.Schedule(ctx, m[0], id, bad), ErrInvalidTime)
	}
	for _, d := range []time.Duration{time.Hour, 0, 0} { // the last one repeats
		if err := f.Schedule(ctx, m[0], id, at.Add(d)); err != nil {
			t.Fatal(err)
		}
	}
	v := f.view(t, m[1], id)
	if len(v.Open) != 2 || v.CanAdd || !v.Open[0].StartsAt.Equal(at.Truncate(time.Minute)) || !v.Open[0].WaitsUntil.IsZero() {
		t.Fatalf("open = %+v", v.Open)
	}
	wantErr(t, "a third of two", f.Schedule(ctx, m[0], id, at.Add(2*time.Hour)), ErrSeasonFull)
	if list, _ := f.List(ctx, m[1]); !list[0].NextAt.Equal(at.Truncate(time.Minute)) {
		t.Errorf("next match in the list: %v", list[0].NextAt)
	}

	first := v.Open[0].ID
	for range 2 {
		if err := f.Confirm(ctx, m[1], id, first, true); err != nil {
			t.Fatal(err)
		}
	}
	if v := f.view(t, m[1], id); !v.Open[0].Going || !slices.Equal(v.Open[0].Confirmed, []string{"Bia"}) || v.Open[1].Going {
		t.Errorf("open = %+v", v.Open)
	}
	if err := f.Confirm(ctx, m[1], id, first, false); err != nil {
		t.Fatal(err)
	}
	if v := f.view(t, m[1], id); v.Open[0].Going {
		t.Error("still going")
	}
	if err := f.CancelMatch(ctx, m[0], id, first); err != nil {
		t.Fatal(err)
	}
	wantErr(t, "confirm a cancelled one", f.Confirm(ctx, m[1], id, first, true), ErrMatchNotOpen)
	if v := f.view(t, m[0], id); len(v.Open) != 1 || !v.CanAdd {
		t.Errorf("after cancelling: %+v", v)
	}

	// Ending the season calls off the rest; the next one begins from zero.
	wantErr(t, "a season too soon", f.StartSeason(ctx, m[0], id, 5), ErrSeasonRunning)
	if err := f.EndSeason(ctx, m[0], id); err != nil {
		t.Fatal(err)
	}
	if v := f.view(t, m[0], id); !v.Over || len(v.Open) != 0 || v.Champions != nil {
		t.Errorf("ended: %+v", v)
	}
	wantErr(t, "end it again", f.EndSeason(ctx, m[0], id), ErrSeasonOver)
	wantErr(t, "schedule in it", f.Schedule(ctx, m[0], id, at), ErrSeasonOver)
	wantErr(t, "an empty season", f.StartSeason(ctx, m[0], id, 0), ErrInvalidCount)
	if err := f.StartSeason(ctx, m[0], id, 5); err != nil {
		t.Fatal(err)
	}
	if v := f.view(t, m[0], id); v.Over || v.Season != 2 || v.Matches != 5 || len(v.Past) != 1 || v.Past[0].Number != 1 {
		t.Errorf("season 2: %+v", v)
	}
}
