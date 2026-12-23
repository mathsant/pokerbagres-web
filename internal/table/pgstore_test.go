package table

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mathsant/pokerbagres-web/internal/bot"
	"github.com/mathsant/pokerbagres-web/internal/db"
	"github.com/mathsant/pokerbagres-web/internal/dbtest"
	"github.com/mathsant/pokerbagres-web/internal/wallet"
)

func TestPgStoreRoundTrip(t *testing.T) {
	store := NewPgStore(dbtest.Schema(t, true))
	ctx := context.Background()
	nt := NewTable{Code: "ABCDEFGH", Name: "Mesa de terça", SmallBlind: 25, BigBlind: 50, SeatCount: 6, Host: "host"}
	id, err := store.CreateTable(ctx, nt)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.CreateTable(ctx, nt); !errors.Is(err, ErrCodeTaken) {
		t.Fatalf("same code again: %v", err)
	}
	now := time.Now().UTC().Truncate(time.Microsecond)
	s := Snapshot{
		Table: TableRecord{
			ID: id, Code: nt.Code, Name: nt.Name, SmallBlind: 25, BigBlind: 50, SeatCount: 6,
			Host: "host", Status: TableOpen, DealerSeat: 2, HandSeq: 7,
		},
		Players: []PlayerRecord{
			{Guest: "a", Nickname: "Ana", NicknameKey: "ana", Seat: 0, Stack: 6000, Status: StatusActive},
			{Guest: "b", Nickname: "Bia", NicknameKey: "bia", Seat: 2, Stack: 4000, Status: StatusSittingOut, TimeoutsInARow: 2},
			{Guest: "c", Nickname: "Caio", NicknameKey: "caio", Seat: -1, Stack: 0, Status: StatusLeft},
		},
		Ledger: []LedgerEntry{
			{Seq: 1, Guest: "a", Kind: BuyIn, Amount: 5000, CreatedAt: now},
			{Seq: 2, Guest: "b", Kind: BuyIn, Amount: 5000, CreatedAt: now},
			{Seq: 3, Guest: "c", Kind: BuyIn, Amount: 5000, CreatedAt: now},
			{Seq: 4, Guest: "c", Kind: CashOut, Amount: 5000, CreatedAt: now},
		},
	}
	for range 2 { // saving twice must not duplicate entries
		if err := store.SaveBetweenHands(ctx, s); err != nil {
			t.Fatal(err)
		}
	}
	got, err := store.LoadTable(ctx, nt.Code)
	if err != nil {
		t.Fatal(err)
	}
	if got.Table != s.Table {
		t.Fatalf("table = %+v\nwant %+v", got.Table, s.Table)
	}
	if len(got.Players) != 3 || len(got.Ledger) != 4 {
		t.Fatalf("players %d, ledger %d", len(got.Players), len(got.Ledger))
	}
	for i := range s.Players {
		if got.Players[i] != s.Players[i] {
			t.Fatalf("player %d = %+v, want %+v", i, got.Players[i], s.Players[i])
		}
	}
	for i := range s.Ledger {
		if !got.Ledger[i].CreatedAt.Equal(s.Ledger[i].CreatedAt) {
			t.Fatalf("entry %d time %v", i, got.Ledger[i].CreatedAt)
		}
		got.Ledger[i].CreatedAt = s.Ledger[i].CreatedAt
		if got.Ledger[i] != s.Ledger[i] {
			t.Fatalf("entry %d = %+v", i, got.Ledger[i])
		}
	}

	// A seat that changes hands between two saves: Caio takes seat 0 after Ana left.
	s.Players[0].Seat, s.Players[0].Status = -1, StatusLeft
	s.Players[2].Seat, s.Players[2].Status, s.Players[2].Stack = 0, StatusActive, 5000
	s.Ledger = nil
	if err := store.SaveBetweenHands(ctx, s); err != nil {
		t.Fatalf("seat changing hands: %v", err)
	}

	open, err := store.LoadOpenTables(ctx)
	if err != nil || len(open) != 1 {
		t.Fatalf("open tables = %d, %v", len(open), err)
	}
	closedAt := now
	s.Table.Status, s.Table.ClosedAt = TableClosed, &closedAt
	if err := store.SaveBetweenHands(ctx, s); err != nil {
		t.Fatal(err)
	}
	if open, _ := store.LoadOpenTables(ctx); len(open) != 0 {
		t.Fatalf("closed table loaded as open")
	}
	if got, err := store.LoadTable(ctx, nt.Code); err != nil || got.Table.Status != TableClosed || got.Table.ClosedAt == nil {
		t.Fatalf("closed table: %+v, %v", got.Table, err)
	}
	if _, err := store.LoadTable(ctx, "ZZZZZZZZ"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing table: %v", err)
	}
}

// A bot and a person waiting for its seat come back from the database as they were.
func TestPgStoreBotsRoundTrip(t *testing.T) {
	store := NewPgStore(dbtest.Schema(t, true))
	ctx := context.Background()
	nt := NewTable{Code: "BCDEFGHJ", Name: "Mesa", SmallBlind: 25, BigBlind: 50, SeatCount: 2, Host: "host"}
	id, err := store.CreateTable(ctx, nt)
	if err != nil {
		t.Fatal(err)
	}
	s := Snapshot{
		Table: TableRecord{ID: id, Code: nt.Code, Name: nt.Name, SmallBlind: 25, BigBlind: 50, SeatCount: 2, Host: "host", Status: TableOpen, DealerSeat: -1},
		Players: []PlayerRecord{
			{Guest: "a", Nickname: "Ana", NicknameKey: "ana", Seat: 0, Stack: 5000, Status: StatusActive, SatSeq: 1, Played: true},
			{
				Guest: "bot:x", Nickname: "Dourado", NicknameKey: "dourado", Seat: 1, Stack: 5000, Status: StatusActive,
				BotLevel: bot.Hard, SatSeq: 2, ExitAfterHand: true, Played: true,
			},
			{Guest: "w", Nickname: "Wil", NicknameKey: "wil", Seat: -1, Status: StatusWaiting},
		},
		Ledger: []LedgerEntry{
			{Seq: 1, Guest: "a", Kind: BuyIn, Amount: 5000, CreatedAt: time.Now().UTC()},
			{Seq: 2, Guest: "bot:x", Kind: BuyIn, Amount: 5000, CreatedAt: time.Now().UTC()},
		},
	}
	if err := store.SaveBetweenHands(ctx, s); err != nil {
		t.Fatal(err)
	}
	got, err := store.LoadTable(ctx, nt.Code)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Players) != len(s.Players) {
		t.Fatalf("players = %d", len(got.Players))
	}
	for i := range s.Players {
		if got.Players[i] != s.Players[i] {
			t.Fatalf("player %d = %+v, want %+v", i, got.Players[i], s.Players[i])
		}
	}
}

// Visibility, creator, a host that changed and the address survive; closing
// erases the address (spec 005, RF-008, RF-029).
func TestPgStorePublicTable(t *testing.T) {
	store := NewPgStore(dbtest.Schema(t, true))
	ctx := context.Background()
	nt := NewTable{
		Code: "CDEFGHJK", Name: "Mesa", SmallBlind: 25, BigBlind: 50, SeatCount: 6, Host: "ana",
		Creator: "ana", Public: true, CreatorAddress: "203.0.113.7",
	}
	id, err := store.CreateTable(ctx, nt)
	if err != nil {
		t.Fatal(err)
	}
	got, err := store.LoadTable(ctx, nt.Code)
	if err != nil {
		t.Fatal(err)
	}
	if r := got.Table; r.ID != id || !r.Public || r.Creator != "ana" || r.CreatorAddress != "203.0.113.7" {
		t.Fatalf("created = %+v", r)
	}

	got.Table.Host = "bia"
	if err := store.SaveBetweenHands(ctx, got); err != nil {
		t.Fatal(err)
	}
	got, _ = store.LoadTable(ctx, nt.Code)
	if got.Table.Host != "bia" || got.Table.Creator != "ana" || got.Table.CreatorAddress != "203.0.113.7" {
		t.Fatalf("after the host changed = %+v", got.Table)
	}

	now := time.Now().UTC()
	got.Table.Status, got.Table.ClosedAt = TableClosed, &now
	if err := store.SaveBetweenHands(ctx, got); err != nil {
		t.Fatal(err)
	}
	if got, _ = store.LoadTable(ctx, nt.Code); got.Table.CreatorAddress != "" {
		t.Fatal("the address outlived the table")
	}
}

// newTestAccount stores an account with a balance.
func newTestAccount(t *testing.T, pool *pgxpool.Pool, nick string, chips int64) wallet.AccountID {
	t.Helper()
	var id int64
	if err := pool.QueryRow(t.Context(), `INSERT INTO accounts (google_subject, email, email_key, nickname, nickname_key)
		VALUES ($1, $1 || '@example.com', lower($1) || '@example.com', $1, lower($1)) RETURNING id`, nick).Scan(&id); err != nil {
		t.Fatal(err)
	}
	if err := wallet.PostWelcome(t.Context(), db.New(pool), wallet.AccountID(id), chips, time.Now()); err != nil {
		t.Fatal(err)
	}
	return wallet.AccountID(id)
}

func balanceOf(t *testing.T, pool *pgxpool.Pool, id wallet.AccountID) (balance int64, entries int) {
	t.Helper()
	if err := pool.QueryRow(t.Context(), `SELECT coalesce(sum(amount), 0), count(*) FROM wallet_entries WHERE account_id = $1`,
		int64(id)).Scan(&balance, &entries); err != nil {
		t.Fatal(err)
	}
	return balance, entries
}

// Buying in and cashing out move the wallet in the same transaction, once.
func TestPgStoreWalletTable(t *testing.T) {
	pool := dbtest.Schema(t, true)
	store := NewPgStore(pool)
	ctx := t.Context()
	ana := newTestAccount(t, pool, "Ana", 15000)
	bia := newTestAccount(t, pool, "Bia", 1000)
	nt := NewTable{Code: "DEFGHJKM", Name: "Mesa", SmallBlind: 25, BigBlind: 50, SeatCount: 6, Host: AccountPlayer(ana), Creator: AccountPlayer(ana), Wallet: true}
	id, err := store.CreateTable(ctx, nt)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC().Truncate(time.Microsecond)
	s, _ := store.LoadTable(ctx, nt.Code)
	if !s.Table.Wallet || s.Table.ID != id {
		t.Fatalf("created = %+v", s.Table)
	}
	s.Table.Closing = true
	s.Players = []PlayerRecord{{Guest: AccountPlayer(ana), Nickname: "Ana", NicknameKey: "ana", Stack: 5000, Status: StatusActive, SatSeq: 1, LeftAt: now, LeftStack: 7}}
	s.Ledger = []LedgerEntry{{Seq: 1, Guest: AccountPlayer(ana), Kind: BuyIn, Amount: 5000, CreatedAt: now}}
	for range 2 {
		if err := store.SaveBetweenHands(ctx, s); err != nil {
			t.Fatal(err)
		}
		if b, n := balanceOf(t, pool, ana); b != 10000 || n != 2 {
			t.Fatalf("balance %d in %d entries", b, n)
		}
	}
	got, err := store.LoadTable(ctx, nt.Code)
	if err != nil || got.Table != s.Table || got.Players[0] != s.Players[0] {
		t.Fatalf("loaded = %+v, %v", got, err)
	}

	// Refusals write nothing, not even the rest of the snapshot.
	seat := func(id wallet.AccountID, nick, key string, amount int64) Snapshot {
		with := s
		with.Table.HandSeq = 99
		with.Players = append(slices.Clone(s.Players), PlayerRecord{Guest: AccountPlayer(id), Nickname: nick, NicknameKey: key, Seat: 1, Stack: amount, Status: StatusActive})
		with.Ledger = []LedgerEntry{{Seq: 2, Guest: AccountPlayer(id), Kind: BuyIn, Amount: amount, CreatedAt: now}}
		return with
	}
	want(t, "no funds", store.SaveBetweenHands(ctx, seat(bia, "Bia", "bia", 1001)), wallet.ErrInsufficientFunds)
	want(t, "old nickname", store.SaveBetweenHands(ctx, seat(bia, "Bibi", "bibi", 1000)), errAccountChanged)
	want(t, "no such account", store.SaveBetweenHands(ctx, seat(999, "X", "x", 1000)), wallet.ErrAccountGone)
	if got, _ := store.LoadTable(ctx, nt.Code); got.Table.HandSeq == 99 || len(got.Players) != 1 || len(got.Ledger) != 1 {
		t.Fatalf("a refused save left something: %+v", got)
	}

	// The database itself keeps an account at one table.
	nt.Code = "EFGHJKMN"
	otherID, err := store.CreateTable(ctx, nt)
	if err != nil {
		t.Fatal(err)
	}
	other := s
	other.Table.ID, other.Table.Code = otherID, nt.Code
	want(t, "second table", store.SaveBetweenHands(ctx, other), errAccountSeated)
	if b, _ := balanceOf(t, pool, ana); b != 10000 {
		t.Fatalf("balance %d after a refused second table", b)
	}

	// Cashing out nothing books nothing; then a real cash-out.
	s.Players[0].Seat, s.Players[0].Stack, s.Players[0].Status = -1, 0, StatusLeft
	s.Ledger = []LedgerEntry{
		{Seq: 2, Guest: AccountPlayer(ana), Kind: CashOut, Amount: 0, CreatedAt: now},
		{Seq: 3, Guest: AccountPlayer(ana), Kind: CashOut, Amount: 6200, CreatedAt: now},
	}
	if err := store.SaveBetweenHands(ctx, s); err != nil {
		t.Fatal(err)
	}
	if b, n := balanceOf(t, pool, ana); b != 16200 || n != 3 {
		t.Fatalf("balance %d in %d entries", b, n)
	}

	// A deleted account keeps no nickname, whatever the table still remembers.
	if err := db.New(pool).AnonymizeAccountPlayers(ctx, pgtype.Int8{Int64: int64(ana), Valid: true}); err != nil {
		t.Fatal(err)
	}
	if err := store.SaveBetweenHands(ctx, s); err != nil {
		t.Fatal(err)
	}
	if got, _ := store.LoadTable(ctx, nt.Code); len(got.Players) != 0 {
		t.Fatal("the refused table has players")
	}
	if got, _ := store.LoadTable(ctx, s.Table.Code); got.Players[0].Nickname != "-" || !got.Players[0].Anonymized {
		t.Fatalf("after deleting: %+v", got.Players[0])
	}
}

// Ordinary tables never touch a wallet.
func TestPgStoreOrdinaryTableBooksNothing(t *testing.T) {
	pool := dbtest.Schema(t, true)
	store := NewPgStore(pool)
	r := NewRegistry(store, walletRules(), CryptoShuffle, discardLog)
	tbl := mustCreate(t, r, guest(0), CreateConfig{Name: "x", SmallBlind: 25, BigBlind: 50, Seats: 3})
	sit(t, tbl, guest(1), "Ana")
	sit(t, tbl, guest(2), "Bia")
	closeNow(t, tbl)
	var n int
	if err := pool.QueryRow(t.Context(), "SELECT count(*) FROM wallet_entries").Scan(&n); err != nil || n != 0 {
		t.Fatalf("%d wallet entries, %v", n, err)
	}
}
