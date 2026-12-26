package table

import (
	"crypto/sha256"
	"encoding/hex"
	"time"

	"github.com/mathsant/pokerbagres-web/internal/account"
	"github.com/mathsant/pokerbagres-web/internal/bot"
	"github.com/mathsant/pokerbagres-web/internal/poker"
	"github.com/mathsant/pokerbagres-web/internal/poker/card"
	"github.com/mathsant/pokerbagres-web/internal/poker/eval"
)

// TableView is everything one player may see (contracts/ws-protocol.md). It
// is built for that player only: the private cards it carries come from
// poker.Hand.View of their own seat, never from anyone else's.
type TableView struct {
	StateSeq   int64
	Table      TableInfo
	You        YouView
	Seats      []*SeatView // len seatCount; nil = empty seat
	Hand       *HandView   // nil between hands
	Clock      *ClockView  // nil when no one acts
	Scoreboard []ScoreRow
	// WaitingCount is how many people wait for a bot's seat (research B8).
	WaitingCount int
	Tournament   *TournamentView // nil except at a tournament
	Match        *MatchView      // nil except at a table without rebuy
}

// TableInfo is the public description of the table.
type TableInfo struct {
	Code       string
	Name       string
	SmallBlind int64
	BigBlind   int64
	SeatCount  int
	Phase      Phase
	HandSeq    int64
	DealerSeat int
	Public     bool // the host cannot remove people nor close the table
	Wallet     bool // played with wallet chips
	Closing    bool // closes when the running hand ends
	// RevealHands: the cards of everyone open when a hand ends.
	RevealHands bool
	NoRebuy     bool // who runs out of chips is out
	Saving      bool // waiting for the database; no hand starts
	PlayTime    PlayTime
}

// YouView is the viewer's own state. HoleCards, BestHand and Legal are set
// only when the viewer is in the hand; Legal only on their turn.
type YouView struct {
	Seat      int
	Status    PlayerStatus
	IsHost    bool
	HoleCards []card.Card
	BestHand  *eval.HandRank
	Legal     *poker.LegalActions
	// HandNet is what the viewer won or lost in the hand, once it ended.
	HandNet *int64
}

// SeatView is the public state of one occupied seat.
type SeatView struct {
	Seat int
	// PlayerID names the person at this table, whatever their seat or
	// nickname. It does not reveal the guest id (spec 004, research E7).
	PlayerID         string
	Nickname         string
	Stack            int64
	Status           PlayerStatus
	Connected        bool
	InHand           bool
	AllIn            bool
	StreetBet        int64
	LastAction       poker.ActionType
	HoleCards        []card.Card // only the viewer's own, or cards the engine exposed
	LeavingAfterHand bool
	// JoiningNextHand: seated during the running hand, plays from the next.
	JoiningNextHand bool
	Bot             *BotSeatView // nil for a person
}

// BotSeatView marks a bot. Level is the one of the running hand: a change
// asked during it shows from the next hand.
type BotSeatView struct {
	Level bot.Level
}

// HandView is the public state of the hand, with the result once it ended.
type HandView struct {
	Street   poker.Street
	Board    []card.Card
	Pots     []poker.Pot
	PotTotal int64
	ToAct    int
	History  []poker.ActionRecord
	Result   *poker.HandResult
	// Revealed is the hand of everyone who was dealt in, once it ended, at a
	// table with RevealHands; nil otherwise.
	Revealed []RevealedHand
}

// RevealedHand is a dealt hand and whose it was: the seat may already be
// empty, or someone else's.
type RevealedHand struct {
	poker.DealtHand
	Nickname string
}

// ClockView carries remaining durations, not instants, so the client's clock
// does not matter.
type ClockView struct {
	Seat             int
	GraceRemaining   time.Duration // the turn time starts after it
	TurnRemaining    time.Duration
	ReserveRemaining time.Duration
	UsingReserve     bool
}

// buildView builds what g may see now.
func (t *Table) buildView(g account.GuestID) TableView {
	v := TableView{
		StateSeq: t.stateSeq,
		Table: TableInfo{
			Code: t.code, Name: t.name, SmallBlind: t.smallBlind, BigBlind: t.bigBlind,
			SeatCount: t.seatCount, Phase: t.phase, HandSeq: t.handSeq, DealerSeat: t.dealerSeat,
			Public: t.public, Wallet: t.wallet, Closing: t.closing, Saving: t.unsaved,
			RevealHands: t.revealHands, NoRebuy: t.noRebuy, PlayTime: t.playTime(),
		},
		You:        YouView{Seat: -1, IsHost: g == t.host},
		Seats:      make([]*SeatView, t.seatCount),
		Scoreboard: t.scoreboard(),
	}
	if t.tour != nil {
		v.Tournament = t.tournamentView(g)
	}
	if t.noRebuy {
		v.Match = t.matchView(g)
	}
	me := t.player(g)
	if me != nil {
		v.You.Seat, v.You.Status = me.Seat, me.Status
	}

	var pv *poker.PlayerView
	if t.hand != nil {
		viewSeat := poker.Spectator
		if me != nil && me.Seat >= 0 && t.dealtTo[me.Seat] == me.Guest {
			viewSeat = me.Seat
		}
		hv := t.hand.View(viewSeat)
		pv = &hv
		v.Hand = &HandView{
			Street: hv.Street, Board: hv.Board, Pots: hv.Pots, PotTotal: hv.PotTotal,
			ToAct: hv.ToAct, History: hv.History, Result: hv.Result,
			Revealed: t.revealed(),
		}
		if viewSeat != poker.Spectator {
			v.You.BestHand, v.You.Legal = hv.BestHand, hv.Legal
			if hv.Result != nil {
				net := hv.Result.FinalStacks[viewSeat] - t.startStacks[viewSeat]
				v.You.HandNet = &net
			}
		}
	}

	yielding := map[*Player]bool{}
	if t.phase == PhasePlaying {
		yielding = t.yieldingBots()
	}
	for s, p := range t.seats {
		if p == nil {
			continue
		}
		sv := &SeatView{
			Seat: s, PlayerID: t.publicID(p), Nickname: p.Nickname, Stack: p.Stack, Status: p.Status,
			Connected: p.connections > 0, LeavingAfterHand: p.leaveAfterHand || p.removeAfterHand || p.exitAfterHand,
			JoiningNextHand: t.phase == PhasePlaying && !t.dealt[s],
		}
		if yielding[p] {
			sv.LeavingAfterHand = true
		}
		if p.Bot != nil {
			sv.Bot = &BotSeatView{Level: p.Bot.Level}
		}
		if pv != nil && t.dealtTo[s] == p.Guest {
			for _, ps := range pv.Players {
				if ps.Seat != s {
					continue
				}
				sv.Stack, sv.StreetBet, sv.LastAction = ps.Stack, ps.StreetBet, ps.LastAction
				sv.InHand, sv.AllIn, sv.HoleCards = ps.InHand, ps.AllIn, ps.HoleCards
				if me != nil && s == me.Seat {
					v.You.HoleCards = ps.HoleCards
				}
			}
		}
		v.Seats[s] = sv
	}

	for _, p := range t.players {
		if p.Status == StatusWaiting {
			v.WaitingCount++
		}
	}

	if t.phase == PhasePlaying && t.clock != nil && t.clock.seat >= 0 {
		grace, turn, reserve := t.clock.remaining()
		v.Clock = &ClockView{
			Seat: t.clock.seat, GraceRemaining: grace, TurnRemaining: turn, ReserveRemaining: reserve,
			UsingReserve: t.clock.usingReserve,
		}
	}
	return v
}

// revealed is what everyone held in the hand that just ended, at a table that
// opens the hands; nil while a hand runs.
func (t *Table) revealed() []RevealedHand {
	if !t.revealHands {
		return nil
	}
	var out []RevealedHand
	for _, d := range t.hand.DealtHands() {
		r := RevealedHand{DealtHand: d}
		if p := t.player(t.dealtTo[d.Seat]); p != nil {
			r.Nickname = p.Nickname
		}
		out = append(out, r)
	}
	return out
}

// publicID names p at this table without revealing the guest id, which is a
// long random value: the digest cannot be traced back to it. Account ids are
// small numbers, so wallet tables add a secret that lasts until a restart.
func (t *Table) publicID(p *Player) string {
	sum := sha256.Sum256([]byte(t.code + "/" + t.idSecret + string(p.Guest)))
	return hex.EncodeToString(sum[:8])
}
