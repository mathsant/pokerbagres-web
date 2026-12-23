package table

import (
	"testing"

	"github.com/mathsant/pokerbagres-web/internal/account"
)

func TestBuildScoreboard(t *testing.T) {
	players := []*Player{
		{Guest: "a", Nickname: "Ana", Seat: 0, Stack: 7000, Status: StatusActive},
		{Guest: "b", Nickname: "Bia", Seat: 1, Stack: 0, Status: StatusBusted},
		{Guest: "c", Nickname: "Caio", Seat: -1, Stack: 999, Status: StatusLeft},
		{Guest: "d", Nickname: "Duda", Seat: 2, Stack: 8000, Status: StatusActive},
	}
	ledger := []LedgerEntry{
		{Seq: 1, Guest: "a", Kind: BuyIn, Amount: 5000},
		{Seq: 2, Guest: "b", Kind: BuyIn, Amount: 5000},
		{Seq: 3, Guest: "c", Kind: BuyIn, Amount: 5000},
		{Seq: 4, Guest: "b", Kind: BuyIn, Amount: 5000},
		{Seq: 5, Guest: "c", Kind: CashOut, Amount: 2000},
		{Seq: 6, Guest: "d", Kind: BuyIn, Amount: 5000},
		{Seq: 7, Guest: "c", Kind: BuyIn, Amount: 5000},
		{Seq: 8, Guest: "c", Kind: CashOut, Amount: 13000},
	}
	got := buildScoreboard(players, ledger)
	want := []ScoreRow{
		{Nickname: "Caio", BuyIns: 2, Stack: 0, Net: 5000, Seated: false},
		{Nickname: "Duda", BuyIns: 1, Stack: 8000, Net: 3000, Seated: true},
		{Nickname: "Ana", BuyIns: 1, Stack: 7000, Net: 2000, Seated: true},
		{Nickname: "Bia", BuyIns: 2, Stack: 0, Net: -10000, Seated: true},
	}
	if len(got) != len(want) {
		t.Fatalf("got %d rows", len(got))
	}
	var sum int64
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("row %d = %+v, want %+v", i, got[i], want[i])
		}
		sum += got[i].Net
	}
	if sum != 0 {
		t.Fatalf("sum of net = %d", sum)
	}
}

func TestScoreboardTieByNickname(t *testing.T) {
	players := []*Player{
		{Guest: "z", Nickname: "Zeca", Seat: 0, Stack: 100, Status: StatusActive},
		{Guest: "a", Nickname: "Ana", Seat: 1, Stack: 100, Status: StatusActive},
	}
	ledger := []LedgerEntry{{Seq: 1, Guest: "z", Kind: BuyIn, Amount: 100}, {Seq: 2, Guest: "a", Kind: BuyIn, Amount: 100}}
	got := buildScoreboard(players, ledger)
	if got[0].Nickname != "Ana" {
		t.Fatalf("tie order: %+v", got)
	}
}

func TestCheckConservation(t *testing.T) {
	ledger := []LedgerEntry{
		{Seq: 1, Guest: account.GuestID("a"), Kind: BuyIn, Amount: 5000},
		{Seq: 2, Guest: "b", Kind: BuyIn, Amount: 5000},
		{Seq: 3, Guest: "b", Kind: CashOut, Amount: 1000},
	}
	tests := []struct {
		name   string
		stacks []int64
		pot    int64
		ok     bool
	}{
		{"exact", []int64{8000, 0}, 1000, true},
		{"between hands", []int64{9000}, 0, true},
		{"one chip more", []int64{9001}, 0, false},
		{"one chip less", []int64{8000}, 999, false},
	}
	for _, tt := range tests {
		err := checkConservation(tt.stacks, tt.pot, ledger)
		if (err == nil) != tt.ok {
			t.Errorf("%s: err = %v", tt.name, err)
		}
	}
}

func TestScoreboardWithBots(t *testing.T) {
	players := []*Player{
		{Guest: "ana", Nickname: "Ana", Seat: 0, Stack: 7000, Status: StatusActive, Played: true},
		{Guest: "bot:a", Nickname: "Dourado", Seat: 1, Stack: 2000, Status: StatusActive, Played: true, Bot: &BotInfo{Level: "hard"}},
		// Played and left with 6000.
		{Guest: "bot:b", Nickname: "Piaba", Seat: -1, Status: StatusLeft, Played: true, Bot: &BotInfo{Level: "easy"}},
		// Added and removed before any hand: not on the scoreboard.
		{Guest: "bot:c", Nickname: "Lambari", Seat: -1, Status: StatusLeft, Bot: &BotInfo{Level: "easy"}},
		// Waiting for a bot's seat, no chips yet: not on the scoreboard.
		{Guest: "wil", Nickname: "Wil", Seat: -1, Status: StatusWaiting},
	}
	ledger := []LedgerEntry{
		{Seq: 1, Guest: "ana", Kind: BuyIn, Amount: 5000},
		{Seq: 2, Guest: "bot:a", Kind: BuyIn, Amount: 5000},
		{Seq: 3, Guest: "bot:b", Kind: BuyIn, Amount: 5000},
		{Seq: 4, Guest: "bot:c", Kind: BuyIn, Amount: 5000},
		{Seq: 5, Guest: "bot:c", Kind: CashOut, Amount: 5000},
		{Seq: 6, Guest: "bot:b", Kind: CashOut, Amount: 6000},
	}
	rows := buildScoreboard(players, ledger)
	if len(rows) != 3 {
		t.Fatalf("rows = %+v, want Ana, Dourado and Piaba", rows)
	}
	var sum int64
	byName := map[string]ScoreRow{}
	for _, r := range rows {
		sum += r.Net
		byName[r.Nickname] = r
	}
	if sum != 0 {
		t.Fatalf("Σ net = %d, want 0", sum)
	}
	if r := byName["Dourado"]; !r.IsBot || r.Net != -3000 || !r.Seated {
		t.Fatalf("Dourado = %+v", r)
	}
	if r := byName["Piaba"]; !r.IsBot || r.Net != 1000 || r.Seated {
		t.Fatalf("Piaba = %+v", r)
	}
	if r := byName["Ana"]; r.IsBot || r.Net != 2000 {
		t.Fatalf("Ana = %+v", r)
	}
}
