package league

import (
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/mathsant/pokerbagres-web/internal/tournament"
	"github.com/mathsant/pokerbagres-web/internal/tournament/lobby"
	"github.com/mathsant/pokerbagres-web/internal/wallet"
)

// due marks a match whose time came ago before now, confirmed by these.
func (f *fixture) due(t *testing.T, id int64, organizer wallet.AccountID, ago time.Duration, going ...wallet.AccountID) int64 {
	t.Helper()
	if err := f.Schedule(t.Context(), organizer, id, time.Now().Add(24*time.Hour)); err != nil {
		t.Fatal(err)
	}
	open := f.view(t, organizer, id).Open
	match := open[len(open)-1].ID
	for _, g := range going {
		if err := f.Confirm(t.Context(), g, id, match, true); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := f.pool.Exec(t.Context(), `UPDATE league_matches SET starts_at = $2 WHERE id = $1`, match, time.Now().Add(-ago)); err != nil {
		t.Fatal(err)
	}
	f.poke()
	return match
}

func (f *fixture) connect(t *testing.T, ids ...wallet.AccountID) {
	for _, id := range ids {
		_, stop := f.presence.Watch(id)
		t.Cleanup(stop)
	}
}

func (f *fixture) status(t *testing.T, match int64) (status string) {
	t.Helper()
	if err := f.pool.QueryRow(t.Context(), `SELECT status FROM league_matches WHERE id = $1`, match).Scan(&status); err != nil {
		t.Fatal(err)
	}
	return status
}

// played waits for the end of a match and returns the code of its table.
func (f *fixture) played(t *testing.T, match int64) (code string) {
	t.Helper()
	eventually(t, "the end of the match", func() bool {
		return f.scan(t, `SELECT count(*) FROM league_matches g JOIN tournaments t ON t.id = g.tournament_id
			WHERE g.id = $1 AND t.status = 'finished'`, match) == 1
	})
	if err := f.pool.QueryRow(t.Context(), `SELECT tb.code FROM league_matches g JOIN tournaments t ON t.id = g.tournament_id
		JOIN tables tb ON tb.id = t.table_id WHERE g.id = $1`, match).Scan(&code); err != nil {
		t.Fatal(err)
	}
	return code
}

// From the first confirmation to the champion, with no wallet touched.
func TestSeasonPlayed(t *testing.T) {
	f := setup(t, nil)
	ctx := t.Context()
	id, m := f.league(t, 2, "Ana", "Bia", "Caio", "Duda")
	f.connect(t, m...)

	first := f.due(t, id, m[0], 0, m[0], m[1], m[2])
	code := f.played(t, first)
	r, err := f.Result(ctx, m[3], code) // a member who did not play
	if err != nil || r.Status != tournament.Finished || r.LeagueID != id || r.League != "Liga dos Bagres" || len(r.Players) != 3 || len(r.Absent) != 0 {
		t.Fatalf("result = %+v, %v", r, err)
	}
	if w := r.Players[0]; w.Position != 1 || w.Points != 5 || w.HandsWon == nil || *w.HandsWon < 1 {
		t.Errorf("winner = %+v", w)
	}
	_, err = f.Result(ctx, f.account(t, "Estranho"), code)
	wantErr(t, "the result to a stranger", err, ErrNotFound)

	v := f.view(t, m[0], id)
	if v.Played != 1 || v.Over || len(v.Ranking) != 4 || v.Ranking[0].Points != 5 || v.Ranking[0].Nickname != r.Players[0].Nickname {
		t.Fatalf("view = %+v", v)
	}
	if last := v.Ranking[3]; last.Nickname != "Duda" || last.Played != 0 {
		t.Errorf("last = %+v", last)
	}
	if len(v.Winners) != 1 || v.Winners[0].Code != code || v.Winners[0].Nickname != r.Players[0].Nickname {
		t.Errorf("winners = %+v", v.Winners)
	}

	f.played(t, f.due(t, id, m[0], 0, m[0], m[1]))
	v = f.view(t, m[0], id)
	if !v.Over || v.Played != 2 || len(v.Champions) == 0 || len(v.Winners) != 2 || v.CanAdd {
		t.Fatalf("after the last match: %+v", v)
	}
	if err := f.StartSeason(ctx, m[0], id, 1); err != nil {
		t.Fatal(err)
	}
	v2 := f.view(t, m[0], id)
	if v2.Over || v2.Ranking[0].Points != 0 || !slices.Equal(v2.Past[0].Champions, v.Champions) {
		t.Errorf("season 2 = %+v", v2)
	}

	if n := f.scan(t, `SELECT count(*) FROM wallet_entries WHERE kind <> 'welcome'`); n != 0 {
		t.Errorf("%d entries in wallets", n)
	}
}

func TestStart(t *testing.T) {
	grace := func(d time.Duration) func(*Config) {
		return func(c *Config) { c.StartGrace = d }
	}
	t.Run("not before the time", func(t *testing.T) {
		f := setup(t, nil)
		id, m := f.league(t, 1, "Ana", "Bia")
		f.connect(t, m...)
		match := f.due(t, id, m[0], -time.Hour, m...)
		time.Sleep(300 * time.Millisecond)
		if st := f.status(t, match); st != statusScheduled {
			t.Errorf("status = %s", st)
		}
	})
	t.Run("on its own when the time comes", func(t *testing.T) {
		f := setup(t, nil)
		id, m := f.league(t, 1, "Ana", "Bia")
		f.connect(t, m...)
		f.played(t, f.due(t, id, m[0], -700*time.Millisecond, m...))
	})
	t.Run("when the late one arrives", func(t *testing.T) {
		f := setup(t, nil)
		id, m := f.league(t, 1, "Ana", "Bia", "Caio")
		f.connect(t, m[0], m[1])
		match := f.due(t, id, m[0], 0, m...)
		time.Sleep(300 * time.Millisecond)
		if st := f.status(t, match); st != statusScheduled {
			t.Fatalf("status = %s with one missing", st)
		}
		if o := f.view(t, m[0], id).Open[0]; o.WaitsUntil.IsZero() {
			t.Error("the league does not say it is waiting")
		}
		f.connect(t, m[2])
		if r, _ := f.Result(t.Context(), m[0], f.played(t, match)); len(r.Players) != 3 {
			t.Errorf("players = %+v", r.Players)
		}
	})
	t.Run("without who did not come", func(t *testing.T) {
		f := setup(t, grace(time.Millisecond))
		id, m := f.league(t, 1, "Ana", "Bia", "Caio")
		f.connect(t, m[0], m[1])
		r, err := f.Result(t.Context(), m[2], f.played(t, f.due(t, id, m[0], 0, m...)))
		if err != nil || len(r.Players) != 2 || !slices.Equal(r.Absent, []string{"Caio"}) {
			t.Fatalf("result = %+v, %v", r, err)
		}
		if row := f.view(t, m[2], id).Ranking[2]; row.Nickname != "Caio" || row.Points != 0 || row.Played != 0 {
			t.Errorf("row of Caio = %+v", row)
		}
	})
	t.Run("not with one", func(t *testing.T) {
		f := setup(t, grace(time.Millisecond))
		id, m := f.league(t, 1, "Ana", "Bia")
		f.connect(t, m[0])
		match := f.due(t, id, m[0], 0, m...)
		eventually(t, "the match to be missed", func() bool { return f.status(t, match) == statusMissed })
		v := f.view(t, m[0], id)
		if v.Missed.IsZero() || v.Over || !v.CanAdd || len(v.Open) != 0 {
			t.Errorf("view = %+v", v)
		}
		if err := f.Confirm(t.Context(), m[1], id, match, true); !errors.Is(err, ErrMatchNotOpen) {
			t.Errorf("confirm a missed one: %v", err)
		}
	})
	t.Run("the server comes back within the hour", func(t *testing.T) {
		f := setup(t, nil)
		id, m := f.league(t, 1, "Ana", "Bia")
		match := f.due(t, id, m[0], 50*time.Minute, m...)
		f.crash()
		f.boot(t)
		time.Sleep(200 * time.Millisecond)
		if st := f.status(t, match); st != statusScheduled {
			t.Fatalf("status = %s: people had no time to come back", st)
		}
		f.connect(t, m...)
		f.played(t, match)
	})
	t.Run("the server comes back too late", func(t *testing.T) {
		f := setup(t, nil)
		id, m := f.league(t, 1, "Ana", "Bia")
		f.crash()
		match := f.due(t, id, m[0], 61*time.Minute, m...)
		f.boot(t)
		f.connect(t, m...)
		eventually(t, "the match to be missed", func() bool { return f.status(t, match) == statusMissed })
	})
}

func TestSeventhConfirmation(t *testing.T) {
	f := setup(t, nil)
	nicks := make([]string, 9)
	for i := range nicks {
		nicks[i] = fmt.Sprintf("P%d", i)
	}
	id, m := f.league(t, 1, nicks...)
	if err := f.Schedule(t.Context(), m[0], id, time.Now().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	match := f.view(t, m[0], id).Open[0].ID
	var wg sync.WaitGroup
	refused := make(chan error, len(m))
	for _, who := range m {
		wg.Go(func() {
			if err := f.Confirm(t.Context(), who, id, match, true); err != nil {
				refused <- err
			}
		})
	}
	wg.Wait()
	close(refused)
	n := 0
	for err := range refused {
		n++
		wantErr(t, "one too many", err, ErrMatchFull)
	}
	if got := len(f.view(t, m[0], id).Open[0].Confirmed); n != 3 || got != 6 {
		t.Errorf("%d refused, %d confirmed", n, got)
	}
}

// The limit of one Sit & Go at a time does not hold back a match, nor the
// other way around.
func TestMatchDuringSitAndGo(t *testing.T) {
	f := setup(t, func(c *Config) { c.Structure.StartDelay = time.Hour })
	ctx := t.Context()
	id, m := f.league(t, 1, "Ana", "Bia")
	f.connect(t, m...)
	cfg := tournament.DefaultConfig()
	l := lobby.New(f.pool, cfg, f.reg, f.presence, slog.New(slog.DiscardHandler))
	if err := l.Open(ctx); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(l.Close)
	list, err := l.List(ctx)
	if err != nil {
		t.Fatal(err)
	}
	six := list[3].ID
	if err := l.Join(ctx, m[0], six); err != nil {
		t.Fatal(err)
	}
	f.due(t, id, m[0], 0, m...)
	eventually(t, "the match", func() bool { a, err := f.Active(ctx, m[0]); return err == nil && a != nil })
	if e, err := l.Active(ctx, m[0]); err != nil || e == nil || e.ID != six || e.Code != "" {
		t.Errorf("queue = %+v, %v", e, err)
	}
	if err := l.Join(ctx, m[1], six); err != nil {
		t.Errorf("queue during a match: %v", err)
	}
	a, _ := f.Active(ctx, m[1])
	if a == nil || a.League != "Liga dos Bagres" {
		t.Fatalf("active = %+v", a)
	}
	if _, err := l.Result(ctx, a.Code, m[1]); !errors.Is(err, lobby.ErrNotFound) {
		t.Errorf("a match among the results of the Sit & Go: %v", err)
	}
	wantErr(t, "end the season", f.EndSeason(ctx, m[0], id), ErrMatchRunning)
	if o := f.view(t, m[0], id).Open; len(o) != 1 || o[0].Code != a.Code {
		t.Errorf("open = %+v", o)
	}
}

// Starting with the leagues off ends what runs, with no points and no chips,
// and leaves the Sit & Go alone; starting with only that off, the opposite.
func TestTurnedOff(t *testing.T) {
	f := setup(t, func(c *Config) { c.Structure.StartDelay, c.Structure.ResumeDelay = time.Hour, time.Hour })
	ctx := t.Context()
	log := slog.New(slog.DiscardHandler)
	id, m := f.league(t, 1, "Ana", "Bia")
	f.connect(t, m...)
	f.due(t, id, m[0], 0, m...)
	eventually(t, "the match", func() bool { a, err := f.Active(ctx, m[0]); return err == nil && a != nil })
	f.crash()

	if err := lobby.CancelAll(ctx, f.pool, false, log); err != nil {
		t.Fatal(err)
	}
	a, err := f.Active(ctx, m[0])
	if err != nil || a == nil {
		t.Fatalf("turning the Sit & Go off ended the match: %v", err)
	}
	if err := lobby.CancelAll(ctx, f.pool, true, log); err != nil {
		t.Fatal(err)
	}
	f.boot(t)
	r, err := f.Result(ctx, m[0], a.Code)
	if err != nil || r.Status != tournament.Cancelled || r.Players[0].Points+r.Players[1].Points != 0 {
		t.Fatalf("result = %+v, %v", r, err)
	}
	if a, _ := f.Active(ctx, m[0]); a != nil {
		t.Error("still playing")
	}
	if v := f.view(t, m[0], id); v.Played != 0 || v.Over || !v.CanAdd || len(v.Winners) != 0 {
		t.Errorf("view = %+v", v)
	}
	if n := f.scan(t, `SELECT count(*) FROM wallet_entries WHERE kind <> 'welcome'`); n != 0 {
		t.Errorf("%d entries in wallets", n)
	}
}
