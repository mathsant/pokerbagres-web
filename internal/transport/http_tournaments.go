package transport

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/coder/websocket"
	"github.com/go-chi/chi/v5"

	"github.com/mathsant/pokerbagres-web/internal/account"
	"github.com/mathsant/pokerbagres-web/internal/table"
	"github.com/mathsant/pokerbagres-web/internal/tournament"
	"github.com/mathsant/pokerbagres-web/internal/tournament/lobby"
	"github.com/mathsant/pokerbagres-web/internal/wallet"
)

var errSitAndGoDisabled = errors.New("transport: the sit and go is off")

// needSitAndGo refuses the routes of the Sit & Go while it is off.
func (s *server) needSitAndGo(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if s.Lobby == nil {
			s.writeError(w, errSitAndGoDisabled)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		next.ServeHTTP(w, r)
	})
}

func (s *server) listTournaments(w http.ResponseWriter, r *http.Request) {
	list, err := s.Lobby.List(r.Context())
	if err != nil {
		s.writeError(w, err)
		return
	}
	cfg := s.Lobby.Config()
	resp := SitAndGoList{Tournaments: []OpenTournament{}, StartingStack: cfg.StartingStack, LevelTimeMs: ms(cfg.LevelTime)}
	for _, t := range list {
		resp.Tournaments = append(resp.Tournaments, OpenTournament{
			ID: t.ID, BuyIn: t.BuyIn, Seats: t.Seats, Occupied: t.Occupied, FirstPrize: t.FirstPrize,
		})
	}
	for _, b := range cfg.Levels {
		resp.Levels = append(resp.Levels, BlindOption(b))
	}
	writeJSON(w, http.StatusOK, resp)
}

func (s *server) joinTournament(w http.ResponseWriter, r *http.Request) {
	s.changeEntry(w, r, s.Lobby.Join)
}

func (s *server) leaveTournament(w http.ResponseWriter, r *http.Request) {
	s.changeEntry(w, r, s.Lobby.Leave)
}

func (s *server) changeEntry(w http.ResponseWriter, r *http.Request, change func(context.Context, wallet.AccountID, int64) error) {
	a, ok := s.mustSignIn(w, r)
	if !ok {
		return
	}
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "invalid_request"})
		return
	}
	if err := change(r.Context(), a.ID, id); err != nil {
		s.writeError(w, err)
		return
	}
	s.writeMe(w, r, http.StatusOK, a)
}

func (s *server) tournamentResult(w http.ResponseWriter, r *http.Request) {
	a, ok := s.mustSignIn(w, r)
	if !ok {
		return
	}
	code, err := table.ParseCode(chi.URLParam(r, "code"))
	if err != nil {
		s.writeError(w, lobby.ErrNotFound)
		return
	}
	res, err := s.Lobby.Result(r.Context(), code, a.ID)
	if err != nil {
		s.writeError(w, err)
		return
	}
	resp := SitAndGoResult{
		Code: res.Code, BuyIn: res.BuyIn, Seats: res.Seats, Status: "playing", Prizes: res.Prizes, Players: []ResultPlayer{},
	}
	if res.Status == tournament.Finished || res.Status == tournament.Cancelled {
		resp.Status = string(res.Status)
	}
	if h := res.WinningHand; h != nil {
		resp.WinningHand = &WinningHand{Category: h.Category, Ranks: h.Ranks}
	}
	for _, p := range res.Players {
		resp.Players = append(resp.Players, ResultPlayer{
			Nickname: p.Nickname, IsDeleted: p.Deleted, Position: p.Position, Prize: p.Prize, Refund: p.Refund, IsYou: p.You,
		})
	}
	writeJSON(w, http.StatusOK, resp)
}

func (s *server) mySitAndGo(ctx context.Context, id wallet.AccountID) (*MySitAndGo, error) {
	e, err := s.Lobby.Active(ctx, id)
	if err != nil || e == nil {
		return nil, err
	}
	return &MySitAndGo{ID: e.ID, BuyIn: e.BuyIn, Seats: e.Seats, Occupied: e.Occupied, Code: e.Code}, nil
}

// meSocket serves /ws/me. While it is open the account counts as connected in
// the queue, and it hears when the tournament starts.
func (s *server) meSocket(w http.ResponseWriter, r *http.Request) {
	sock := &socket{} // before checking the session, as in tableSocket
	defer s.sockets.add(r, sock)()
	a, signedIn, err := s.signedIn(w, r)
	c, acceptErr := websocket.Accept(w, r, nil)
	if acceptErr != nil {
		return
	}
	defer func() { _ = c.CloseNow() }()
	switch {
	case s.Lobby == nil:
		_ = c.Close(closeNotFound, "sit_and_go_disabled")
		return
	case err != nil:
		s.Log.Error("account socket", "error", err)
		_ = c.Close(websocket.StatusInternalError, "")
		return
	case !signedIn || !sock.open(c):
		_ = c.Close(closeSignedOut, "signed_out")
		return
	}
	changed, stop := s.Lobby.Watch(a.ID)
	defer stop()
	ctx := c.CloseRead(r.Context()) // ends when the page goes away
	go pingLoop(ctx, c)
	for {
		if err := s.sendMySitAndGo(ctx, c, a); err != nil {
			if ctx.Err() == nil {
				s.Log.Error("account socket", "error", err)
			}
			_ = c.Close(websocket.StatusInternalError, "") // the page connects again
			return
		}
		select {
		case <-ctx.Done():
			return
		case <-changed:
		}
	}
}

func (s *server) sendMySitAndGo(ctx context.Context, c *websocket.Conn, a account.Account) error {
	ctx, cancel := context.WithTimeout(ctx, writeTimeout)
	defer cancel()
	mine, err := s.mySitAndGo(ctx, a.ID)
	if err != nil {
		return err
	}
	b, err := json.Marshal(MySitAndGoMessage{Type: "my_sit_and_go", SitAndGo: mine})
	if err != nil {
		return err
	}
	return c.Write(ctx, websocket.MessageText, b)
}
