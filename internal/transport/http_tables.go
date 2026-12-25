package transport

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/mathsant/pokerbagres-web/internal/account"
	"github.com/mathsant/pokerbagres-web/internal/bot"
	"github.com/mathsant/pokerbagres-web/internal/table"
)

const maxBody = 4 << 10

func (s *server) getConfig(w http.ResponseWriter, _ *http.Request) {
	resp := ConfigResponse{
		MinSeats: s.Rules.MinSeats, MaxSeats: s.Rules.MaxSeats, StartingStackBB: s.Rules.StartingStackBB,
		BotStackBB: s.Rules.BotStackBB, ReactionIntervalMs: ms(s.Rules.ReactionInterval),
		PublicTables: s.Rules.PublicTables, Accounts: s.Rules.Accounts, GoogleLogin: s.Google != nil, PasswordLogin: s.Passwords != nil,
		EmailConfirmation: s.Passwords != nil && s.Passwords.Confirms(),
		SitAndGo:          s.Lobby != nil, Leagues: s.Leagues != nil, NoRebuyLevelMs: ms(s.Rules.MatchLevelTime),
	}
	for _, l := range bot.Levels() {
		resp.BotLevels = append(resp.BotLevels, string(l))
	}
	for _, b := range s.Rules.BlindOptions {
		resp.BlindOptions = append(resp.BlindOptions, BlindOption{Small: b.Small, Big: b.Big})
	}
	writeJSON(w, http.StatusOK, resp)
}

// listTables answers from memory: any visitor may call it, every few seconds.
func (s *server) listTables(w http.ResponseWriter, _ *http.Request) {
	list, err := s.Registry.PublicTables()
	if err != nil {
		s.writeError(w, err)
		return
	}
	resp := OpenTablesResponse{Tables: make([]OpenTable, 0, len(list))}
	for _, l := range list {
		resp.Tables = append(resp.Tables, OpenTable{
			Code: l.Code, Name: l.Name, SmallBlind: l.SmallBlind, BigBlind: l.BigBlind,
			SeatCount: l.SeatCount, People: l.People, Bots: l.Bots, CanSit: l.CanSit, ChipKind: chipKind(l.Wallet, false),
			NoRebuy: l.NoRebuy, MatchStarted: l.MatchStarted,
		})
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, resp)
}

// errPrivateTableLimit refuses a table to an address that created too many.
var errPrivateTableLimit = errors.New("transport: address created too many private tables")

func (s *server) createTable(w http.ResponseWriter, r *http.Request) {
	var req CreateTableRequest
	if !decode(w, r, &req) {
		return
	}
	switch req.Visibility {
	case "", visibilityPrivate, visibilityPublic:
	default:
		writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "invalid_visibility"})
		return
	}
	var host account.GuestID
	switch req.ChipKind {
	case "", chipsTable:
		g, ok := s.guest(w, r, true)
		if !ok {
			return
		}
		host = g
	case chipsWallet:
		a, ok, err := s.signedIn(w, r)
		if err != nil {
			s.writeError(w, err)
			return
		}
		if ok { // without an account the registry refuses
			host = table.AccountPlayer(a.ID)
		}
	default:
		writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "invalid_chip_kind"})
		return
	}
	address, public := clientAddress(r, s.ClientIPHeader), req.Visibility == visibilityPublic
	// Public tables have their own limits, in the registry.
	if !public && !s.privateTables.Take(address) {
		s.writeError(w, errPrivateTableLimit)
		return
	}
	code, err := s.Registry.Create(r.Context(), host, table.CreateConfig{
		Name: req.Name, SmallBlind: req.SmallBlind, BigBlind: req.BigBlind, Seats: req.Seats,
		Bots: req.Bots, BotLevel: bot.Level(req.BotLevel),
		Public: public, Wallet: req.ChipKind == chipsWallet, Address: address, RevealHands: req.RevealHands,
		NoRebuy: req.NoRebuy,
	})
	if err != nil {
		if !public && code == "" { // nothing was created
			s.privateTables.GiveBack(address)
		}
		s.writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, CreateTableResponse{Code: code, InviteURL: origin(r) + "/m/" + code})
}

func (s *server) getTable(w http.ResponseWriter, r *http.Request) {
	code, err := table.ParseCode(chi.URLParam(r, "code"))
	if err != nil {
		s.writeError(w, err)
		return
	}
	g, _ := account.FromRequest(r, s.CookieSecret) // no cookie: a stranger
	a, _, err := s.signedIn(w, r)
	if err != nil {
		s.writeError(w, err)
		return
	}
	sum, err := s.Registry.SummaryFor(r.Context(), code, table.Visitor{Guest: g, Account: a.ID})
	if err != nil {
		s.writeError(w, err)
		return
	}
	if sum.Closed && sum.League {
		writeJSON(w, http.StatusGone, ErrorResponse{Error: "league_match_over"})
		return
	}
	if sum.Closed && sum.Tournament {
		writeJSON(w, http.StatusGone, ErrorResponse{Error: "tournament_over"})
		return
	}
	if sum.Closed {
		writeJSON(w, http.StatusGone, ErrorResponse{Error: "table_closed", Scoreboard: scoreRows(sum.Scoreboard), Recap: nightRecap(sum.Recap)})
		return
	}
	resp := TableSummary{
		Code: sum.Code, Name: sum.Name, SmallBlind: sum.SmallBlind, BigBlind: sum.BigBlind,
		SeatCount: sum.SeatCount, Occupied: sum.Occupied, StartingStack: sum.StartingStack,
		HostNickname: sum.HostNickname, CanSit: sum.CanSit, ReplacesBot: sum.ReplacesBot, Players: []SummarySeat{},
		You:        SummaryYou{IsHost: sum.You.IsHost, Seated: sum.You.Seated, Waiting: sum.You.Waiting, Removed: sum.You.Removed, LostSeat: sum.You.LostSeat, Position: sum.You.Position},
		Visibility: visibility(sum.Public), ChipKind: chipKind(sum.Wallet, sum.Tournament),
		RevealHands: sum.RevealHands, NoRebuy: sum.NoRebuy, MatchStarted: sum.MatchStarted, CanStart: sum.CanStart,
	}
	if sum.Wallet {
		resp.BuyIn = &BuyIn{Min: sum.BuyIn.Min, Max: sum.BuyIn.Max, ReturnForMs: msCeil(sum.BuyIn.ReturnFor)}
	}
	for _, p := range sum.Players {
		resp.Players = append(resp.Players, SummarySeat{Seat: p.Seat, Nickname: p.Nickname, IsBot: p.IsBot})
	}
	writeJSON(w, http.StatusOK, resp)
}

func (s *server) seat(w http.ResponseWriter, r *http.Request) {
	code, err := table.ParseCode(chi.URLParam(r, "code"))
	if err != nil {
		s.writeError(w, err)
		return
	}
	var req SeatRequest
	if !decode(w, r, &req) {
		return
	}
	tbl, err := s.Registry.Get(r.Context(), code)
	if err != nil {
		s.writeError(w, err)
		return
	}
	a, signedIn, err := s.signedIn(w, r)
	if err != nil {
		s.writeError(w, err)
		return
	}
	v := table.Visitor{Account: a.ID}
	if tbl.Wallet() {
		if !signedIn {
			s.writeError(w, table.ErrAccountRequired)
			return
		}
		v.Guest, _ = account.FromRequest(r, s.CookieSecret)
	} else {
		var ok bool
		if v.Guest, ok = s.guest(w, r, true); !ok {
			return
		}
	}
	if err := s.Registry.CheckOtherSeat(tbl, v); err != nil {
		s.writeError(w, err)
		return
	}
	var seat int
	if tbl.Wallet() {
		seat, err = tbl.SitWithWallet(r.Context(), a.ID, a.Nickname, req.Amount)
	} else {
		seat, err = tbl.Sit(r.Context(), v.Guest, req.Nickname)
	}
	if err != nil {
		s.writeError(w, err)
		return
	}
	// Seat -1: waiting for a bot's seat (contracts/http-api.md).
	writeJSON(w, http.StatusOK, SeatResponse{Seat: seat, Waiting: seat < 0})
}

// startMatch starts the match of a table without rebuy for its host, who may
// not be seated and so have no socket.
func (s *server) startMatch(w http.ResponseWriter, r *http.Request) {
	code, err := table.ParseCode(chi.URLParam(r, "code"))
	if err != nil {
		s.writeError(w, err)
		return
	}
	tbl, err := s.Registry.Get(r.Context(), code)
	if err != nil {
		s.writeError(w, err)
		return
	}
	g, _ := account.FromRequest(r, s.CookieSecret)
	a, _, err := s.signedIn(w, r)
	if err != nil {
		s.writeError(w, err)
		return
	}
	if err := tbl.StartMatch(r.Context(), tbl.WhoIs(table.Visitor{Guest: g, Account: a.ID})); err != nil {
		s.writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// guest returns the guest of the request. With create, a browser without a
// valid cookie gets a new identity (RF-007).
func (s *server) guest(w http.ResponseWriter, r *http.Request, create bool) (account.GuestID, bool) {
	if g, ok := account.FromRequest(r, s.CookieSecret); ok {
		return g, true
	}
	if !create {
		return "", false
	}
	g, err := account.NewGuestID()
	if err != nil {
		s.writeError(w, err)
		return "", false
	}
	http.SetCookie(w, account.Cookie(g, s.CookieSecret, s.SecureCookie))
	return g, true
}

func (s *server) writeError(w http.ResponseWriter, err error) {
	status, body := errorResponse(err)
	if status == http.StatusInternalServerError {
		s.Log.Error("request failed", "error", err)
	}
	writeJSON(w, status, body)
}

func decode(w http.ResponseWriter, r *http.Request, dst any) bool {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBody))
	if err := dec.Decode(dst); err != nil {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "invalid_request"})
		return false
	}
	return true
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// origin is scheme://host of the request, so the invite follows the domain
// the site is served from (R6). Render terminates TLS and sets X-Forwarded-Proto.
func origin(r *http.Request) string {
	scheme := "http"
	if r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https" {
		scheme = "https"
	}
	return scheme + "://" + r.Host
}
