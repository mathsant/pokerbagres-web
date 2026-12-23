package transport

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/coder/websocket"
	"github.com/go-chi/chi/v5"

	"github.com/mathsant/pokerbagres-web/internal/account"
	"github.com/mathsant/pokerbagres-web/internal/bot"
	"github.com/mathsant/pokerbagres-web/internal/poker"
	"github.com/mathsant/pokerbagres-web/internal/table"
)

// Close codes of contracts/ws-protocol.md.
const (
	closeNotSeated websocket.StatusCode = 4403
	closeNotFound  websocket.StatusCode = 4404
	closeClosed    websocket.StatusCode = 4410
)

const (
	pingInterval = 20 * time.Second
	pingTimeout  = 10 * time.Second
	writeTimeout = 10 * time.Second
	readLimit    = 4 << 10
)

// tableSocket serves /ws/tables/{code}. The upgrade happens first so that
// refusals can use the close codes of the contract.
func (s *server) tableSocket(w http.ResponseWriter, r *http.Request) {
	// Default options: coder/websocket refuses an Origin from another site (R5).
	c, err := websocket.Accept(w, r, nil)
	if err != nil {
		return
	}
	defer func() { _ = c.CloseNow() }()
	c.SetReadLimit(readLimit)

	code, err := table.ParseCode(chi.URLParam(r, "code"))
	if err != nil {
		_ = c.Close(closeNotFound, "table_not_found")
		return
	}
	g, ok := account.FromRequest(r, s.CookieSecret)
	if !ok {
		_ = c.Close(closeNotSeated, "not_seated")
		return
	}
	tbl, err := s.Registry.Get(r.Context(), code)
	if err != nil {
		_ = c.Close(refusalCode(err), "")
		return
	}
	out, disconnect, err := tbl.Connect(r.Context(), g)
	if err != nil {
		_ = c.Close(refusalCode(err), "")
		return
	}
	defer disconnect()

	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()
	replies := make(chan ActionRejectedMessage, 4)
	go func() {
		defer cancel()
		writeLoop(ctx, c, out, replies)
	}()
	go func() {
		defer cancel()
		pingLoop(ctx, c)
	}()
	s.readLoop(ctx, c, tbl, g, replies)
}

func refusalCode(err error) websocket.StatusCode {
	switch {
	case errors.Is(err, table.ErrClosed):
		return closeClosed
	case errors.Is(err, table.ErrNotFound):
		return closeNotFound
	}
	return closeNotSeated
}

// readLoop turns each client message into a table command. A refused
// command is answered only to this connection.
func (s *server) readLoop(ctx context.Context, c *websocket.Conn, tbl *table.Table, g account.GuestID, replies chan<- ActionRejectedMessage) {
	for {
		_, b, err := c.Read(ctx)
		if err != nil {
			return
		}
		var m ClientMessage
		if err := json.Unmarshal(b, &m); err != nil {
			continue
		}
		cmd, ok := command(m)
		err = table.ErrNotAllowedNow
		switch {
		case m.Type == "react":
			err = tbl.React(ctx, g, table.ReactionKind(m.Reaction))
		case ok:
			err = tbl.Do(ctx, g, cmd)
		}
		if err != nil && ctx.Err() == nil {
			select {
			case replies <- rejectedMessage(m.ActionSeq, err):
			default: // a client flooding refused commands loses some answers
			}
		}
	}
}

func command(m ClientMessage) (table.Command, bool) {
	switch m.Type {
	case "player_action":
		return table.PlayerAction{ActionSeq: m.ActionSeq, Action: poker.Action{Type: poker.ActionType(m.Action), Amount: m.Amount}}, true
	case "sit_back":
		return table.SitBack{ActionSeq: m.ActionSeq}, true
	case "rebuy":
		return table.Rebuy{ActionSeq: m.ActionSeq}, true
	case "leave":
		return table.Leave{ActionSeq: m.ActionSeq}, true
	case "remove_player":
		return table.RemovePlayer{ActionSeq: m.ActionSeq, Seat: m.Seat}, true
	case "close_table":
		return table.CloseTable{ActionSeq: m.ActionSeq}, true
	case "add_bot":
		return table.AddBot{ActionSeq: m.ActionSeq, Seat: m.Seat, Level: bot.Level(m.Level)}, true
	case "set_bot_level":
		return table.SetBotLevel{ActionSeq: m.ActionSeq, Seat: m.Seat, Level: bot.Level(m.Level)}, true
	case "remove_bot":
		return table.RemoveBot{ActionSeq: m.ActionSeq, Seat: m.Seat}, true
	case "keep_bot":
		return table.KeepBot{ActionSeq: m.ActionSeq, Seat: m.Seat}, true
	}
	return nil, false
}

// writeLoop sends what the table queues for this connection, and the
// refusals of readLoop. When the table drops the connection (full queue, R8)
// the channel closes with no final message and the socket closes with 1008.
func writeLoop(ctx context.Context, c *websocket.Conn, out <-chan table.Outbound, replies <-chan ActionRejectedMessage) {
	for {
		var msg any
		final := websocket.StatusCode(-1)
		select {
		case <-ctx.Done():
			return
		case r := <-replies:
			msg = r
		case o, ok := <-out:
			if !ok {
				_ = c.Close(websocket.StatusPolicyViolation, "queue full")
				return
			}
			msg = outboundMessage(o)
			switch o.(type) {
			case table.Closed:
				final = closeClosed
			case table.Removed, table.SeatLost:
				final = closeNotSeated
			}
		}
		b, err := json.Marshal(msg)
		if err != nil {
			return
		}
		wctx, cancel := context.WithTimeout(ctx, writeTimeout)
		err = c.Write(wctx, websocket.MessageText, b)
		cancel()
		if err != nil {
			return
		}
		if final >= 0 {
			_ = c.Close(final, "")
			return
		}
	}
}

// pingLoop pings every 20 s and gives up after 10 s without a pong.
func pingLoop(ctx context.Context, c *websocket.Conn) {
	t := time.NewTicker(pingInterval)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			pctx, cancel := context.WithTimeout(ctx, pingTimeout)
			err := c.Ping(pctx)
			cancel()
			if err != nil {
				_ = c.Close(websocket.StatusGoingAway, "no pong")
				return
			}
		}
	}
}
