// Package transport speaks HTTP and WebSocket for the tables. It only
// translates: every rule lives in internal/table and internal/poker.
package transport

import (
	"time"

	"github.com/mathsant/pokerbagres-web/internal/poker"
	"github.com/mathsant/pokerbagres-web/internal/poker/card"
	"github.com/mathsant/pokerbagres-web/internal/poker/eval"
	"github.com/mathsant/pokerbagres-web/internal/table"
)

// The DTOs below are the wire format (contracts/ws-protocol.md and
// contracts/http-api.md). tygo generates web/src/generated/messages.ts from
// them. Cards travel in the engine's short form ("As", "Td").

// TableStateMessage is the whole view of one player.
type TableStateMessage struct {
	Type       string     `json:"type" tstype:"\"table_state\""`
	StateSeq   int64      `json:"stateSeq"`
	Table      TableInfo  `json:"table"`
	You        You        `json:"you"`
	Seats      []*Seat    `json:"seats" tstype:"(Seat | null)[]"`
	Hand       *Hand      `json:"hand" tstype:"Hand | null"`
	Clock      *Clock     `json:"clock" tstype:"Clock | null"`
	Scoreboard []ScoreRow `json:"scoreboard"`
	// WaitingCount is how many people wait for a bot's seat.
	WaitingCount int `json:"waitingCount"`
	// Tournament is null except at the table of a Sit & Go or of a league.
	Tournament *Tournament `json:"tournament" tstype:"Tournament | null"`
	// Match is null except at a table without rebuy.
	Match *Match `json:"match" tstype:"Match | null"`
}

// Match is what the table shows of the match of a table without rebuy.
type Match struct {
	Status string `json:"status" tstype:"\"waiting\" | \"starting\" | \"running\" | \"paused\" | \"finished\""`
	// CanStart: the reader may send start_match now.
	CanStart bool `json:"canStart"`
	// StartsInMs above zero: a full public table starts by itself.
	StartsInMs int64 `json:"startsInMs"`
	// Level is the one of the running hand, from 1.
	Level          int   `json:"level"`
	NextSmallBlind int64 `json:"nextSmallBlind"`
	NextBigBlind   int64 `json:"nextBigBlind"`
	// NextLevelInMs is 0 when the next hand already has the next blinds.
	NextLevelInMs int64 `json:"nextLevelInMs"`
	ClockRunning  bool  `json:"clockRunning"`
	PlayersLeft   int   `json:"playersLeft"`
	Players       int   `json:"players"`
	// YourPosition is 0 while the reader plays.
	YourPosition int `json:"yourPosition"`
}

// Tournament is what the table shows of its Sit & Go, or match of a league.
type Tournament struct {
	// IsLeague: a match of a league, with no prizes.
	IsLeague bool `json:"isLeague"`
	// Level is the one of the running hand, from 1.
	Level          int   `json:"level"`
	NextSmallBlind int64 `json:"nextSmallBlind"`
	NextBigBlind   int64 `json:"nextBigBlind"`
	// NextLevelInMs is 0 when the next hand already has the next blinds.
	NextLevelInMs int64 `json:"nextLevelInMs"`
	ClockRunning  bool  `json:"clockRunning"`
	// StartsInMs above zero: the next hand waits for it.
	StartsInMs int64 `json:"startsInMs"`
	// Paused: everyone left is away.
	Paused    bool       `json:"paused"`
	Prizes    []int64    `json:"prizes"`
	Standings []Standing `json:"standings"`
}

// Standing is one player. Position is 0 while they play.
type Standing struct {
	Nickname string `json:"nickname"`
	// IsDeleted: the account was deleted, and nickname is empty.
	IsDeleted bool  `json:"isDeleted"`
	Stack     int64 `json:"stack"`
	Away      bool  `json:"away"`
	Position  int   `json:"position"`
	Prize     int64 `json:"prize"`
	IsYou     bool  `json:"isYou"`
	// HandsWon is how many hands gave them a share of a pot; missing when the
	// table did not count them from its first hand.
	HandsWon *int `json:"handsWon,omitempty"`
}

type TableInfo struct {
	Code       string `json:"code"`
	Name       string `json:"name"`
	SmallBlind int64  `json:"smallBlind"`
	BigBlind   int64  `json:"bigBlind"`
	SeatCount  int    `json:"seatCount"`
	Phase      string `json:"phase" tstype:"\"waiting\" | \"playing\" | \"showdown_pause\" | \"closed\""`
	HandSeq    int64  `json:"handSeq"`
	DealerSeat int    `json:"dealerSeat"`
	Visibility string `json:"visibility" tstype:"Visibility"`
	ChipKind   string `json:"chipKind" tstype:"ChipKind"`
	// Closing: the table closes when the running hand ends.
	Closing bool `json:"closing"`
	// Saving: no hand starts until the database answers.
	Saving bool `json:"saving"`
	// RevealHands: the cards of everyone open when a hand ends.
	RevealHands bool `json:"revealHands"`
	// NoRebuy: who runs out of chips is out, and the last one wins.
	NoRebuy bool `json:"noRebuy"`
	// PlayTimeMs counts from the start of the first hand, and is 0 before it.
	// It is null at a table that had played before the time was kept.
	PlayTimeMs      *int64 `json:"playTimeMs" tstype:"number | null"`
	PlayTimeRunning bool   `json:"playTimeRunning"`
}

type You struct {
	Seat      int       `json:"seat"`
	Status    string    `json:"status" tstype:"PlayerStatus"`
	IsHost    bool      `json:"isHost"`
	HoleCards []string  `json:"holeCards,omitempty"`
	BestHand  *HandRank `json:"bestHand,omitempty"`
	Legal     *Legal    `json:"legal,omitempty"`
	// HandNet is what the player won or lost, once the hand they played ended.
	HandNet *int64 `json:"handNet,omitempty"`
}

type HandRank struct {
	Category string   `json:"category"`
	Ranks    []string `json:"ranks"`
	Cards    []string `json:"cards"`
}

type Legal struct {
	Types      []string `json:"types" tstype:"ActionType[]"`
	CallAmount int64    `json:"callAmount"`
	MinTo      int64    `json:"minTo"`
	MaxTo      int64    `json:"maxTo"`
}

type Seat struct {
	Seat int `json:"seat"`
	// PlayerID names the person at this table, whatever their seat or nickname.
	PlayerID         string   `json:"playerId"`
	Nickname         string   `json:"nickname"`
	Stack            int64    `json:"stack"`
	Status           string   `json:"status" tstype:"PlayerStatus"`
	Connected        bool     `json:"connected"`
	InHand           bool     `json:"inHand"`
	AllIn            bool     `json:"allIn"`
	StreetBet        int64    `json:"streetBet"`
	LastAction       string   `json:"lastAction"`
	HoleCards        []string `json:"holeCards" tstype:"string[] | null"`
	LeavingAfterHand bool     `json:"leavingAfterHand"`
	JoiningNextHand  bool     `json:"joiningNextHand"`
	Bot              *BotSeat `json:"bot" tstype:"BotSeat | null"`
}

// BotSeat marks a bot; Level is the one of the running hand.
type BotSeat struct {
	Level string `json:"level" tstype:"BotLevel"`
}

type Hand struct {
	Street   string         `json:"street" tstype:"\"preflop\" | \"flop\" | \"turn\" | \"river\" | \"finished\""`
	Board    []string       `json:"board"`
	Pots     []Pot          `json:"pots"`
	PotTotal int64          `json:"potTotal"`
	ToAct    int            `json:"toAct"`
	History  []HistoryEntry `json:"history"`
	Result   *HandResult    `json:"result" tstype:"HandResult | null"`
}

type Pot struct {
	Amount   int64 `json:"amount"`
	Eligible []int `json:"eligible"`
}

type HistoryEntry struct {
	Seat   int    `json:"seat"`
	Street string `json:"street"`
	Type   string `json:"type"`
	Amount int64  `json:"amount"`
}

type HandResult struct {
	Pots        []PotResult `json:"pots"`
	Refund      *Refund     `json:"refund" tstype:"Refund | null"`
	Shown       []Shown     `json:"shown"`
	FinalStacks []int64     `json:"finalStacks"`
	// Revealed has everyone who was dealt in, folded or not. It comes only at
	// a table with revealHands.
	Revealed []Revealed `json:"revealed,omitempty"`
}

type PotResult struct {
	Amount  int64    `json:"amount"`
	Winners []Winner `json:"winners"`
}

type Winner struct {
	Seat   int       `json:"seat"`
	Amount int64     `json:"amount"`
	Rank   *HandRank `json:"rank" tstype:"HandRank | null"`
}

type Refund struct {
	Seat   int   `json:"seat"`
	Amount int64 `json:"amount"`
}

type Shown struct {
	Seat      int      `json:"seat"`
	HoleCards []string `json:"holeCards"`
	Rank      HandRank `json:"rank"`
}

// Revealed is one dealt hand. The nickname comes along because the seat may
// already be empty, or someone else's.
type Revealed struct {
	Seat      int      `json:"seat"`
	Nickname  string   `json:"nickname"`
	HoleCards []string `json:"holeCards"`
	Folded    bool     `json:"folded"`
	// Rank is null when the hand ended before the flop.
	Rank *HandRank `json:"rank" tstype:"HandRank | null"`
}

type Clock struct {
	Seat int `json:"seat"`
	// GraceRemainingMs comes before the turn time, which is full until then.
	GraceRemainingMs   int64 `json:"graceRemainingMs"`
	TurnRemainingMs    int64 `json:"turnRemainingMs"`
	ReserveRemainingMs int64 `json:"reserveRemainingMs"`
	UsingReserve       bool  `json:"usingReserve"`
}

type ScoreRow struct {
	Nickname string `json:"nickname"`
	BuyIns   int    `json:"buyIns"`
	Stack    int64  `json:"stack"`
	Net      int64  `json:"net"`
	Seated   bool   `json:"seated"`
	IsBot    bool   `json:"isBot"`
	// IsDeleted: the account was deleted, and nickname is empty.
	IsDeleted bool `json:"isDeleted"`
	// Position in the match of a table without rebuy; 0 while playing, and at
	// the other tables. Only a match that ended has a first place.
	Position int `json:"position"`
	// HandsWon is how many hands gave them a share of a pot; missing when the
	// table did not count them from its first hand.
	HandsWon *int `json:"handsWon,omitempty"`
}

// ActionRejectedMessage goes only to the sender; the state did not change.
type ActionRejectedMessage struct {
	Type      string `json:"type" tstype:"\"action_rejected\""`
	ActionSeq int64  `json:"actionSeq"`
	Reason    string `json:"reason" tstype:"RejectReason"`
}

// TableClosedMessage goes to everyone when the table closes.
type TableClosedMessage struct {
	Type       string     `json:"type" tstype:"\"table_closed\""`
	Scoreboard []ScoreRow `json:"scoreboard"`
	// Recap is missing after a short night, and at tables with no recap.
	Recap *NightRecap `json:"recap,omitempty"`
}

// NightRecap is the playful summary of a private table that closed. It only
// has cards that a showdown opened to the whole table.
type NightRecap struct {
	TableName string `json:"tableName"`
	// StartedAt is when the table was created, ISO 8601 in UTC.
	StartedAt string `json:"startedAt"`
	Hands     int    `json:"hands"`
	// Awards comes in the order to show, without the ones nobody earned.
	Awards []Award `json:"awards"`
}

// Award is one title. Value is net chips for shark and catfish, times for atm,
// hands for all_in_king, the pot for biggest_pot and 0 for bad_beat.
type Award struct {
	Kind  string `json:"kind" tstype:"AwardKind"`
	Value int64  `json:"value"`
	// Players has more than one when tied, or when the pot was shared.
	Players []AwardPlayer `json:"players"`
	// Board comes only with a hand that went to the showdown.
	Board []string `json:"board,omitempty"`
	// BeatenBy is who won against a bad beat.
	BeatenBy []AwardPlayer `json:"beatenBy,omitempty"`
}

// AwardPlayer has the hand only when the showdown opened it.
type AwardPlayer struct {
	Nickname  string    `json:"nickname"`
	IsBot     bool      `json:"isBot"`
	IsDeleted bool      `json:"isDeleted"`
	HoleCards []string  `json:"holeCards,omitempty"`
	Rank      *HandRank `json:"rank,omitempty"`
}

// RemovedMessage goes to a player the host removed.
type RemovedMessage struct {
	Type string `json:"type" tstype:"\"removed\""`
}

// SeatLostMessage goes to someone who lost the seat at a public or wallet
// table for being absent.
type SeatLostMessage struct {
	Type   string `json:"type" tstype:"\"seat_lost\""`
	Reason string `json:"reason" tstype:"\"absent\""`
}

// ReactionMessage goes to everyone at the table and is never repeated.
type ReactionMessage struct {
	Type     string `json:"type" tstype:"\"reaction\""`
	Seat     int    `json:"seat"`
	Reaction string `json:"reaction" tstype:"ReactionKind"`
}

// ClientMessage is any command from the client. Action and Amount are for
// player_action, and Amount also for rebuy at a wallet table; Seat is for remove_player and the bot commands; Level for
// add_bot and set_bot_level; Reaction for react, which ignores ActionSeq.
type ClientMessage struct {
	Type      string `json:"type" tstype:"\"player_action\" | \"sit_back\" | \"rebuy\" | \"leave\" | \"remove_player\" | \"close_table\" | \"start_match\" | \"add_bot\" | \"set_bot_level\" | \"remove_bot\" | \"keep_bot\" | \"react\""`
	ActionSeq int64  `json:"actionSeq"`
	Action    string `json:"action,omitempty" tstype:"ActionType"`
	Amount    int64  `json:"amount,omitempty"`
	Seat      int    `json:"seat,omitempty"`
	Level     string `json:"level,omitempty" tstype:"BotLevel"`
	Reaction  string `json:"reaction,omitempty" tstype:"ReactionKind"`
}

// TableSummary is the answer of GET /api/tables/{code}.
type TableSummary struct {
	Code          string `json:"code"`
	Name          string `json:"name"`
	SmallBlind    int64  `json:"smallBlind"`
	BigBlind      int64  `json:"bigBlind"`
	SeatCount     int    `json:"seatCount"`
	Occupied      int    `json:"occupied"`
	StartingStack int64  `json:"startingStack"`
	Visibility    string `json:"visibility" tstype:"Visibility"`
	ChipKind      string `json:"chipKind" tstype:"ChipKind"`
	// BuyIn comes only at wallet tables.
	BuyIn *BuyIn `json:"buyIn,omitempty"`
	// HostNickname is always null at public tables: no one invited anyone.
	HostNickname *string `json:"hostNickname" tstype:"string | null"`
	CanSit       bool    `json:"canSit"`
	ReplacesBot  bool    `json:"replacesBot"`
	// RevealHands: the cards of everyone open when a hand ends.
	RevealHands bool `json:"revealHands"`
	// NoRebuy: who runs out of chips is out. MatchStarted: no one enters any
	// more. CanStart: the reader may start the match now.
	NoRebuy      bool          `json:"noRebuy"`
	MatchStarted bool          `json:"matchStarted"`
	CanStart     bool          `json:"canStart"`
	Players      []SummarySeat `json:"players"`
	You          SummaryYou    `json:"you"`
}

// BuyIn is how much the reader may bring to a wallet table now.
type BuyIn struct {
	Min int64 `json:"min"`
	Max int64 `json:"max"`
	// ReturnForMs above zero: Min is the stack they left with, for this long.
	ReturnForMs int64 `json:"returnForMs"`
}

type SummarySeat struct {
	Seat     int    `json:"seat"`
	Nickname string `json:"nickname"`
	IsBot    bool   `json:"isBot"`
}

type SummaryYou struct {
	IsHost  bool `json:"isHost"`
	Seated  bool `json:"seated"`
	Waiting bool `json:"waiting"`
	Removed bool `json:"removed"`
	// LostSeat: lost the seat for being absent, and has not sat again.
	LostSeat bool `json:"lostSeat"`
	// Position above zero: out of the match, and may watch it.
	Position int `json:"position"`
}

// OpenTablesResponse is the answer of GET /api/tables.
type OpenTablesResponse struct {
	Tables []OpenTable `json:"tables"`
}

// OpenTable is one public table with someone connected.
type OpenTable struct {
	Code       string `json:"code"`
	Name       string `json:"name"`
	SmallBlind int64  `json:"smallBlind"`
	BigBlind   int64  `json:"bigBlind"`
	SeatCount  int    `json:"seatCount"`
	People     int    `json:"people"`
	Bots       int    `json:"bots"`
	CanSit     bool   `json:"canSit"`
	ChipKind   string `json:"chipKind" tstype:"ChipKind"`
	NoRebuy    bool   `json:"noRebuy"`
	// MatchStarted: at a table without rebuy, no one enters any more.
	MatchStarted bool `json:"matchStarted"`
}

type BlindOption struct {
	Small int64 `json:"small"`
	Big   int64 `json:"big"`
}

// ConfigResponse is the answer of GET /api/config.
type ConfigResponse struct {
	BlindOptions    []BlindOption `json:"blindOptions"`
	MinSeats        int           `json:"minSeats"`
	MaxSeats        int           `json:"maxSeats"`
	StartingStackBB int64         `json:"startingStackBB"`
	BotLevels       []string      `json:"botLevels" tstype:"BotLevel[]"`
	BotStackBB      int64         `json:"botStackBB"`
	// ReactionIntervalMs is the least time between two reactions of a person.
	ReactionIntervalMs int64 `json:"reactionIntervalMs"`
	PublicTables       bool  `json:"publicTables"`
	Accounts           bool  `json:"accounts"`
	// With accounts on, at least one of these two ways to sign in is too.
	GoogleLogin   bool `json:"googleLogin"`
	PasswordLogin bool `json:"passwordLogin"`
	// EmailConfirmation: a code proves the email, and can replace a password.
	EmailConfirmation bool `json:"emailConfirmation"`
	SitAndGo          bool `json:"sitAndGo"`
	Leagues           bool `json:"leagues"`
	// NoRebuyLevelMs is how long the blinds last at a table without rebuy.
	NoRebuyLevelMs int64 `json:"noRebuyLevelMs"`
}

type CreateTableRequest struct {
	Name       string `json:"name"`
	SmallBlind int64  `json:"smallBlind"`
	BigBlind   int64  `json:"bigBlind"`
	Seats      int    `json:"seats"`
	Bots       int    `json:"bots,omitempty"`
	BotLevel   string `json:"botLevel,omitempty" tstype:"BotLevel"`
	// Visibility is private when missing.
	Visibility string `json:"visibility,omitempty" tstype:"Visibility"`
	// ChipKind is table when missing.
	ChipKind string `json:"chipKind,omitempty" tstype:"ChipKind"`
	// RevealHands is only for a private table with table chips.
	RevealHands bool `json:"revealHands,omitempty"`
	NoRebuy     bool `json:"noRebuy,omitempty"`
}

type CreateTableResponse struct {
	Code      string `json:"code"`
	InviteURL string `json:"inviteUrl"`
}

// SeatRequest has a nickname at a table with table chips, and an amount at a
// wallet table, where the nickname is the one of the account.
type SeatRequest struct {
	Nickname string `json:"nickname,omitempty"`
	Amount   int64  `json:"amount,omitempty"`
}

type SeatResponse struct {
	Seat    int  `json:"seat"`
	Waiting bool `json:"waiting"`
}

// ErrorResponse is every HTTP error. Scoreboard and Recap come only with table_closed,
// Table, where the person is, with seated_elsewhere and seated, Min with
// return_stack, and ForMs with return_stack, login_locked and code_too_soon.
type ErrorResponse struct {
	Error      string      `json:"error"`
	Scoreboard []ScoreRow  `json:"scoreboard,omitempty"`
	Recap      *NightRecap `json:"recap,omitempty"`
	Table      *TableRef   `json:"table,omitempty"`
	Min        int64       `json:"min,omitempty"`
	ForMs      int64       `json:"forMs,omitempty"`
}

// Me is the answer of GET /api/me for who is signed in, and only for them.
type Me struct {
	Account AccountInfo `json:"account"`
	Balance int64       `json:"balance"`
	Refill  RefillInfo  `json:"refill"`
	InPlay  *InPlay     `json:"inPlay" tstype:"InPlay | null"`
	// SitAndGo is the one they wait for or play.
	SitAndGo *MySitAndGo `json:"sitAndGo" tstype:"MySitAndGo | null"`
	// LeagueMatch is the match of a league they still play.
	LeagueMatch *MyLeagueMatch `json:"leagueMatch" tstype:"MyLeagueMatch | null"`
}

// MyLeagueMatch is where the reader plays: Code is of the table.
type MyLeagueMatch struct {
	Code   string `json:"code"`
	League string `json:"league"`
}

// MySitAndGo is the tournament of the reader. Code is of the table, and empty
// while waiting in the queue.
type MySitAndGo struct {
	ID       int64  `json:"id"`
	BuyIn    int64  `json:"buyIn"`
	Seats    int    `json:"seats"`
	Occupied int    `json:"occupied"`
	Code     string `json:"code"`
}

// MySitAndGoMessage is the only message of /ws/me: sent on connecting and at
// every change.
type MySitAndGoMessage struct {
	Type        string         `json:"type" tstype:"\"my_sit_and_go\""`
	SitAndGo    *MySitAndGo    `json:"sitAndGo" tstype:"MySitAndGo | null"`
	LeagueMatch *MyLeagueMatch `json:"leagueMatch" tstype:"MyLeagueMatch | null"`
}

// SitAndGoList is the answer of GET /api/sit-and-go.
type SitAndGoList struct {
	Tournaments   []OpenTournament `json:"tournaments"`
	StartingStack int64            `json:"startingStack"`
	Levels        []BlindOption    `json:"levels"`
	LevelTimeMs   int64            `json:"levelTimeMs"`
}

// OpenTournament has free seats.
type OpenTournament struct {
	ID         int64 `json:"id"`
	BuyIn      int64 `json:"buyIn"`
	Seats      int   `json:"seats"`
	Occupied   int   `json:"occupied"`
	FirstPrize int64 `json:"firstPrize"`
}

// SitAndGoResult is the answer of GET /api/sit-and-go/results/{code}, only for
// who played.
type SitAndGoResult struct {
	Code        string         `json:"code"`
	BuyIn       int64          `json:"buyIn"`
	Seats       int            `json:"seats"`
	Status      string         `json:"status" tstype:"\"playing\" | \"finished\" | \"cancelled\""`
	Prizes      []int64        `json:"prizes"`
	WinningHand *WinningHand   `json:"winningHand" tstype:"WinningHand | null"`
	Players     []ResultPlayer `json:"players"`
}

// WinningHand comes only when the last hand was shown.
type WinningHand struct {
	Category string   `json:"category"`
	Ranks    []string `json:"ranks"`
}

// CreateLeagueRequest has the name and the matches of the first season.
type CreateLeagueRequest struct {
	Name    string `json:"name"`
	Matches int    `json:"matches"`
}

type SeasonRequest struct {
	Matches int `json:"matches"`
}

// MatchRequest has an ISO 8601 instant.
type MatchRequest struct {
	StartsAt string `json:"startsAt"`
}

type LeagueRef struct {
	ID int64 `json:"id"`
}

type LeagueList struct {
	Leagues []LeagueSummary `json:"leagues"`
}

type LeagueSummary struct {
	ID          int64   `json:"id"`
	Name        string  `json:"name"`
	Members     int     `json:"members"`
	NextMatchAt *string `json:"nextMatchAt" tstype:"string | null"`
}

// LeagueInvite is for anyone with the link. LeagueID is 0 for who is not a
// member yet.
type LeagueInvite struct {
	Name     string `json:"name"`
	Members  int    `json:"members"`
	LeagueID int64  `json:"leagueId"`
}

// League is what a member sees. In it and in LeagueResult, an empty nickname
// is of a deleted account, and instants are ISO 8601 in UTC.
type League struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	InviteCode  string `json:"inviteCode"`
	IsOrganizer bool   `json:"isOrganizer"`
	Season      int32  `json:"season"`
	// WinBonus is what winning is worth besides a point for each opponent.
	WinBonus      int  `json:"winBonus"`
	SeasonMatches int  `json:"seasonMatches"`
	Played        int  `json:"played"`
	IsOver        bool `json:"isOver"`
	// CanSchedule: the season has room for another match.
	CanSchedule bool `json:"canSchedule"`
	// Champions of the season, once it is over: more than one when tied.
	Champions []string `json:"champions"`
	// MissedAt is of the last match, when not enough people came.
	MissedAt    *string        `json:"missedAt" tstype:"string | null"`
	Members     []LeagueMember `json:"members"`
	Ranking     []RankingRow   `json:"ranking"`
	Matches     []LeagueMatch  `json:"matches"`
	Winners     []MatchWinner  `json:"winners"`
	PastSeasons []PastSeason   `json:"pastSeasons"`
}

// LeagueMember has the id of the membership, not of the account.
type LeagueMember struct {
	ID          int64  `json:"id"`
	Nickname    string `json:"nickname"`
	IsOrganizer bool   `json:"isOrganizer"`
	IsYou       bool   `json:"isYou"`
}

// RankingRow has up to three last positions, newest first.
type RankingRow struct {
	Position int    `json:"position"`
	Nickname string `json:"nickname"`
	Wins     int    `json:"wins"`
	Last     []int  `json:"last"`
	Points   int    `json:"points"`
	IsYou    bool   `json:"isYou"`
}

// LeagueMatch is to come, or being played when code is not empty.
type LeagueMatch struct {
	ID       int64  `json:"id"`
	StartsAt string `json:"startsAt"`
	// WaitsUntil: it is time, and the match waits for who confirmed.
	WaitsUntil *string  `json:"waitsUntil" tstype:"string | null"`
	Code       string   `json:"code"`
	Confirmed  []string `json:"confirmed"`
	Seats      int      `json:"seats"`
	IsGoing    bool     `json:"isGoing"`
}

type MatchWinner struct {
	Code     string `json:"code"`
	PlayedAt string `json:"playedAt"`
	Nickname string `json:"nickname"`
}

type PastSeason struct {
	Number    int32    `json:"number"`
	Champions []string `json:"champions"`
}

// LeagueResult is for the members of the league and who played the match.
type LeagueResult struct {
	Code string `json:"code"`
	// LeagueID is 0 for who is no longer a member.
	LeagueID    int64                `json:"leagueId"`
	League      string               `json:"league"`
	StartsAt    string               `json:"startsAt"`
	Status      string               `json:"status" tstype:"\"playing\" | \"finished\" | \"cancelled\""`
	WinningHand *WinningHand         `json:"winningHand" tstype:"WinningHand | null"`
	Players     []LeagueResultPlayer `json:"players"`
	// Absent confirmed and did not come.
	Absent []string `json:"absent"`
}

// LeagueResultPlayer has position 0 while playing, or when it was cancelled.
type LeagueResultPlayer struct {
	Nickname string `json:"nickname"`
	Position int    `json:"position"`
	Points   int    `json:"points"`
	IsYou    bool   `json:"isYou"`
	// HandsWon is how many hands gave them a share of a pot; missing when the
	// table did not count them from its first hand.
	HandsWon *int `json:"handsWon,omitempty"`
}

// ResultPlayer has position 0 while playing, or when it was cancelled; refund
// is the share of a cancelled one.
type ResultPlayer struct {
	Nickname  string `json:"nickname"`
	IsDeleted bool   `json:"isDeleted"`
	Position  int    `json:"position"`
	Prize     int64  `json:"prize"`
	Refund    int64  `json:"refund"`
	IsYou     bool   `json:"isYou"`
	// HandsWon is how many hands gave them a share of a pot; missing when the
	// table did not count them from its first hand.
	HandsWon *int `json:"handsWon,omitempty"`
}

// Guest is the answer of GET /api/me for who is not signed in.
type Guest struct {
	Account any `json:"account" tstype:"null"`
}

type AccountInfo struct {
	Nickname string `json:"nickname"`
	Email    string `json:"email"`
	// The ways in that the account has.
	HasGoogle   bool `json:"hasGoogle"`
	HasPassword bool `json:"hasPassword"`
}

type RefillInfo struct {
	Amount int64 `json:"amount"`
	// AvailableInMs is 0 when the refill can be collected.
	AvailableInMs int64 `json:"availableInMs"`
	IntervalMs    int64 `json:"intervalMs"`
}

// InPlay is the wallet table where the account sits, with the last saved stack.
type InPlay struct {
	Code  string `json:"code"`
	Name  string `json:"name"`
	Stack int64  `json:"stack"`
}

// NicknameRequest creates an account or changes its nickname.
type NicknameRequest struct {
	Nickname string `json:"nickname"`
}

// EmailPasswordRequest signs in, or asks for an account.
type EmailPasswordRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type ResetPasswordRequest struct {
	Email string `json:"email"`
}

// ConfirmCodeRequest has the new password, except when signing up.
type ConfirmCodeRequest struct {
	Code     string `json:"code"`
	Password string `json:"password,omitempty"`
}

type ChangePasswordRequest struct {
	Current  string `json:"current"`
	Password string `json:"password"`
}

// EmailStep is where this browser is in a request for a code. Purpose is empty
// when there is none.
type EmailStep struct {
	Purpose string `json:"purpose" tstype:"EmailPurpose"`
	Email   string `json:"email"`
	// Confirmed: only the nickname is missing.
	Confirmed  bool  `json:"confirmed"`
	ResendInMs int64 `json:"resendInMs"`
}

// ConfirmCodeResponse has who is signed in now, or null when there is no
// account yet and the nickname is missing.
type ConfirmCodeResponse struct {
	Me *Me `json:"me" tstype:"Me | null"`
}

type DeleteAccountRequest struct {
	Confirm bool `json:"confirm"`
}

// WalletEntriesResponse is a page of the statement, newest first.
type WalletEntriesResponse struct {
	Entries    []WalletEntry `json:"entries"`
	NextBefore *int64        `json:"nextBefore" tstype:"number | null"`
}

type WalletEntry struct {
	Seq          int64  `json:"seq"`
	Kind         string `json:"kind" tstype:"WalletEntryKind"`
	Amount       int64  `json:"amount"`
	BalanceAfter int64  `json:"balanceAfter"`
	TableName    string `json:"tableName,omitempty"`
	// ResultCode opens the result of a Sit & Go they played.
	ResultCode string    `json:"resultCode,omitempty"`
	CreatedAt  time.Time `json:"createdAt"`
}

// TableRef points to a table.
type TableRef struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

const (
	visibilityPrivate = "private"
	visibilityPublic  = "public"

	chipsTable      = "table"
	chipsWallet     = "wallet"
	chipsTournament = "tournament"
)

func visibility(public bool) string {
	if public {
		return visibilityPublic
	}
	return visibilityPrivate
}

func chipKind(wallet, tournament bool) string {
	switch {
	case wallet:
		return chipsWallet
	case tournament:
		return chipsTournament
	}
	return chipsTable
}

// toTableState converts a view. It copies only what the view holds: the view
// is already built for its recipient.
func toTableState(v table.TableView) TableStateMessage {
	m := TableStateMessage{
		Type:     "table_state",
		StateSeq: v.StateSeq,
		Table: TableInfo{
			Code: v.Table.Code, Name: v.Table.Name, SmallBlind: v.Table.SmallBlind, BigBlind: v.Table.BigBlind,
			SeatCount: v.Table.SeatCount, Phase: string(v.Table.Phase), HandSeq: v.Table.HandSeq,
			DealerSeat: v.Table.DealerSeat, Visibility: visibility(v.Table.Public),
			ChipKind: chipKind(v.Table.Wallet, v.Tournament != nil), Closing: v.Table.Closing, Saving: v.Table.Saving,
			RevealHands: v.Table.RevealHands, NoRebuy: v.Table.NoRebuy,
		},
		You: You{
			Seat: v.You.Seat, Status: string(v.You.Status), IsHost: v.You.IsHost,
			HoleCards: cards(v.You.HoleCards), BestHand: handRank(v.You.BestHand), HandNet: v.You.HandNet,
		},
		Seats:        make([]*Seat, len(v.Seats)),
		Scoreboard:   scoreRows(v.Scoreboard),
		WaitingCount: v.WaitingCount,
	}
	if p := v.Table.PlayTime; p.Counted {
		elapsed := ms(p.Elapsed)
		m.Table.PlayTimeMs, m.Table.PlayTimeRunning = &elapsed, p.Running
	}
	if l := v.You.Legal; l != nil {
		m.You.Legal = &Legal{Types: actionTypes(l.Types), CallAmount: l.CallAmount, MinTo: l.MinTo, MaxTo: l.MaxTo}
	}
	for i, s := range v.Seats {
		if s == nil {
			continue
		}
		m.Seats[i] = &Seat{
			Seat: s.Seat, PlayerID: s.PlayerID, Nickname: s.Nickname, Stack: s.Stack, Status: string(s.Status), Connected: s.Connected,
			InHand: s.InHand, AllIn: s.AllIn, StreetBet: s.StreetBet, LastAction: string(s.LastAction),
			HoleCards: cards(s.HoleCards), LeavingAfterHand: s.LeavingAfterHand,
			JoiningNextHand: s.JoiningNextHand,
		}
		if s.Bot != nil {
			m.Seats[i].Bot = &BotSeat{Level: string(s.Bot.Level)}
		}
	}
	if h := v.Hand; h != nil {
		m.Hand = &Hand{
			Street: h.Street.String(), Board: cardsOrEmpty(h.Board), PotTotal: h.PotTotal, ToAct: h.ToAct,
			Pots: []Pot{}, History: []HistoryEntry{},
		}
		for _, p := range h.Pots {
			m.Hand.Pots = append(m.Hand.Pots, Pot{Amount: p.Amount, Eligible: p.Eligible})
		}
		for _, r := range h.History {
			m.Hand.History = append(m.Hand.History, HistoryEntry{
				Seat: r.Seat, Street: r.Street.String(), Type: string(r.Type), Amount: r.Amount,
			})
		}
		m.Hand.Result = handResult(h.Result, h.Revealed)
	}
	if c := v.Clock; c != nil {
		m.Clock = &Clock{
			Seat: c.Seat, GraceRemainingMs: ms(c.GraceRemaining), TurnRemainingMs: ms(c.TurnRemaining),
			ReserveRemainingMs: ms(c.ReserveRemaining), UsingReserve: c.UsingReserve,
		}
	}
	if u := v.Tournament; u != nil {
		m.Tournament = &Tournament{
			IsLeague: u.League,
			Level:    u.Level + 1, NextSmallBlind: u.Next.Small, NextBigBlind: u.Next.Big, NextLevelInMs: msCeil(u.NextIn),
			ClockRunning: u.ClockRunning, StartsInMs: msCeil(u.StartsIn), Paused: u.Paused, Prizes: u.Prizes, Standings: []Standing{},
		}
		for _, s := range u.Standings {
			m.Tournament.Standings = append(m.Tournament.Standings, Standing{
				Nickname: s.Nickname, IsDeleted: s.Deleted, Stack: s.Stack, Away: s.Away,
				Position: s.Position, Prize: s.Prize, IsYou: s.You, HandsWon: handsWon(s.HandsWon),
			})
		}
	}
	if u := v.Match; u != nil {
		m.Match = &Match{
			Status: string(u.Status), CanStart: u.CanStart, StartsInMs: msCeil(u.StartsIn), Level: u.Level + 1,
			NextSmallBlind: u.Next.Small, NextBigBlind: u.Next.Big, NextLevelInMs: msCeil(u.NextIn),
			ClockRunning: u.ClockRunning, PlayersLeft: u.PlayersLeft, Players: u.Players, YourPosition: u.YourPosition,
		}
	}
	return m
}

func handResult(r *poker.HandResult, revealed []table.RevealedHand) *HandResult {
	if r == nil {
		return nil
	}
	out := &HandResult{Pots: []PotResult{}, Shown: []Shown{}, FinalStacks: r.FinalStacks}
	for _, p := range r.Pots {
		pr := PotResult{Amount: p.Amount, Winners: []Winner{}}
		for _, w := range p.Winners {
			pr.Winners = append(pr.Winners, Winner{Seat: w.Seat, Amount: w.Amount, Rank: handRank(w.Rank)})
		}
		out.Pots = append(out.Pots, pr)
	}
	if r.Refund != nil {
		out.Refund = &Refund{Seat: r.Refund.Seat, Amount: r.Refund.Amount}
	}
	for _, s := range r.Shown {
		out.Shown = append(out.Shown, Shown{Seat: s.Seat, HoleCards: cards(s.HoleCards), Rank: *handRank(&s.Rank)})
	}
	for _, d := range revealed {
		out.Revealed = append(out.Revealed, Revealed{
			Seat: d.Seat, Nickname: d.Nickname, HoleCards: cards(d.HoleCards), Folded: d.Folded, Rank: handRank(d.Rank),
		})
	}
	return out
}

func handRank(r *eval.HandRank) *HandRank {
	if r == nil {
		return nil
	}
	out := &HandRank{Category: r.Category.String(), Ranks: []string{}, Cards: cardsOrEmpty(r.Cards)}
	for _, rk := range r.Ranks {
		out.Ranks = append(out.Ranks, card.Card{Rank: rk}.String()[:1])
	}
	return out
}

func scoreRows(rows []table.ScoreRow) []ScoreRow {
	out := make([]ScoreRow, 0, len(rows))
	for _, r := range rows {
		out = append(out, ScoreRow{Nickname: r.Nickname, BuyIns: r.BuyIns, Stack: r.Stack, Net: r.Net, Seated: r.Seated, IsBot: r.IsBot, IsDeleted: r.Deleted, Position: r.Position, HandsWon: handsWon(r.HandsWon)})
	}
	return out
}

// handsWon is nil, and so left out, when the table did not count them.
func handsWon(n int) *int {
	if n == table.NotCounted {
		return nil
	}
	return &n
}

func nightRecap(r *table.Recap) *NightRecap {
	if r == nil {
		return nil
	}
	out := &NightRecap{
		TableName: r.TableName, StartedAt: r.StartedAt.UTC().Format(time.RFC3339), Hands: r.Hands, Awards: []Award{},
	}
	for _, a := range r.Awards {
		out.Awards = append(out.Awards, Award{
			Kind: string(a.Kind), Value: a.Value, Players: awardPlayers(a.Players),
			Board: cards(a.Board), BeatenBy: awardPlayers(a.BeatenBy),
		})
	}
	return out
}

func awardPlayers(ps []table.AwardPlayer) []AwardPlayer {
	var out []AwardPlayer
	for _, p := range ps {
		out = append(out, AwardPlayer{
			Nickname: p.Nickname, IsBot: p.IsBot, IsDeleted: p.Deleted, HoleCards: cards(p.HoleCards), Rank: handRank(p.Rank),
		})
	}
	return out
}

// cards returns nil for no cards, so "holeCards" is null or omitted.
func cards(cs []card.Card) []string {
	if len(cs) == 0 {
		return nil
	}
	return cardsOrEmpty(cs)
}

func cardsOrEmpty(cs []card.Card) []string {
	out := make([]string, 0, len(cs))
	for _, c := range cs {
		out = append(out, c.String())
	}
	return out
}

func actionTypes(ts []poker.ActionType) []string {
	out := make([]string, 0, len(ts))
	for _, t := range ts {
		out = append(out, string(t))
	}
	return out
}

func ms(d time.Duration) int64 { return d.Milliseconds() }

// msCeil never says 0 while there is still time to wait.
func msCeil(d time.Duration) int64 { return ms(d + time.Millisecond - 1) }

// outboundMessage converts what the table sends to a connection.
func outboundMessage(o table.Outbound) any {
	switch m := o.(type) {
	case table.TableView:
		return toTableState(m)
	case table.Reaction:
		return ReactionMessage{Type: "reaction", Seat: m.Seat, Reaction: string(m.Kind)}
	case table.Closed:
		return TableClosedMessage{Type: "table_closed", Scoreboard: scoreRows(m.Scoreboard), Recap: nightRecap(m.Recap)}
	case table.Removed:
		return RemovedMessage{Type: "removed"}
	case table.SeatLost:
		return SeatLostMessage{Type: "seat_lost", Reason: "absent"}
	}
	return nil
}
