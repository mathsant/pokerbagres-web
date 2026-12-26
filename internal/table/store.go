package table

import (
	"context"
	"errors"
	"time"

	"github.com/mathsant/pokerbagres-web/internal/account"
	"github.com/mathsant/pokerbagres-web/internal/bot"
)

// Store keeps the between-hands state of tables (R3). The hand in progress is
// never stored, so a crash annuls it for free.
type Store interface {
	// CreateTable stores a new open table. It returns ErrCodeTaken when the
	// code is already used, so the caller can draw another one.
	CreateTable(ctx context.Context, t NewTable) (id int64, err error)
	// SaveBetweenHands writes the whole snapshot in one transaction: table
	// row, every player row and the pending ledger entries (idempotent by seq).
	// At a wallet table the same transaction moves the chips of the entries
	// between the seats and the wallets; a new buy-in may then be refused with
	// one of the errors of isRefusal, and nothing is written.
	// At a tournament it also pays the prizes of who just ended.
	SaveBetweenHands(ctx context.Context, s Snapshot) error
	LoadOpenTables(ctx context.Context) ([]Snapshot, error)
	// LoadTable loads one table, closed ones too (final scoreboard). It
	// returns ErrNotFound when the code does not exist.
	LoadTable(ctx context.Context, code string) (Snapshot, error)
}

// ErrCodeTaken is returned by Store.CreateTable on a code collision.
var ErrCodeTaken = errors.New("table: invite code already taken")

// NewTable is what CreateTable stores.
type NewTable struct {
	Code       string
	Name       string
	SmallBlind int64
	BigBlind   int64
	SeatCount  int
	Host       account.GuestID
	Creator    account.GuestID
	Public     bool
	Wallet     bool // played with wallet chips, by accounts only
	// RevealHands opens the cards of everyone when a hand ends. Never at a
	// public, wallet or tournament table.
	RevealHands bool
	NoRebuy     bool // who runs out of chips is out (spec 017)
	// CreatorAddress is kept only while a public table is open, for the limit
	// of tables per address. It is never logged nor sent to anyone.
	CreatorAddress string
}

// night is what a new table starts with: only private ones keep the night.
func (t NewTable) night() *NightStats {
	if t.Public {
		return nil
	}
	return &NightStats{}
}

// Snapshot is a table as stored between hands. When saving, Ledger holds only
// the entries not yet written; when loading, it holds all of them.
type Snapshot struct {
	Table   TableRecord
	Players []PlayerRecord
	Ledger  []LedgerEntry
	// Night is nil at a table that does not keep the night: a public one, one
	// of a tournament, or one from before the recap existed.
	Night *NightStats
	// Match is nil until the match of a table without rebuy starts.
	Match *MatchRecord
	// Tournament is nil except at the table of a tournament, which has no
	// ledger: its chips never leave it.
	Tournament *TournamentRecord
}

// TableRecord is the stored row of a table.
type TableRecord struct {
	ID         int64
	Code       string
	Name       string
	SmallBlind int64
	BigBlind   int64
	SeatCount  int
	Host       account.GuestID // who manages the bots now; changes only at public tables
	Creator    account.GuestID
	Public     bool
	Wallet     bool
	Closing    bool // closes when the running hand ends
	// RevealHands never changes after the table is created.
	RevealHands bool
	NoRebuy     bool // same
	Status      TableStatus
	DealerSeat  int
	HandSeq     int64
	CreatedAt   time.Time // never changes
	FirstHandAt time.Time // zero before the first hand
	ClosedAt    *time.Time

	CreatorAddress string
}

// PlayerRecord is the stored row of one player of a table. Seat is -1 when
// the player left, was removed or is waiting.
type PlayerRecord struct {
	Guest          account.GuestID
	Nickname       string
	NicknameKey    string
	Seat           int
	Stack          int64
	Status         PlayerStatus
	TimeoutsInARow int
	BotLevel       bot.Level // "" for a person
	SatSeq         int64
	ExitAfterHand  bool
	Played         bool
	LeftAt         time.Time // last time a seat was freed; zero = never
	LeftStack      int64     // stack taken then
	Anonymized     bool      // the account was deleted
	HandsWon       int
}
