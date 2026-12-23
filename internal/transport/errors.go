package transport

import (
	"errors"
	"net/http"

	"github.com/mathsant/pokerbagres-web/internal/bot"
	"github.com/mathsant/pokerbagres-web/internal/poker"
	"github.com/mathsant/pokerbagres-web/internal/table"
)

// httpErrors maps table errors to the HTTP status and stable code of
// contracts/http-api.md. The front turns the code into pt-BR text.
var httpErrors = []struct {
	err    error
	status int
	code   string
}{
	{table.ErrInvalidName, http.StatusBadRequest, "invalid_name"},
	{table.ErrInvalidBlinds, http.StatusBadRequest, "invalid_blinds"},
	{table.ErrInvalidSeats, http.StatusBadRequest, "invalid_seats"},
	{table.ErrInvalidBots, http.StatusBadRequest, "invalid_bots"},
	{bot.ErrInvalidLevel, http.StatusBadRequest, "invalid_level"},
	{table.ErrInvalidNickname, http.StatusBadRequest, "invalid_nickname"},
	{table.ErrNotFound, http.StatusNotFound, "table_not_found"},
	{table.ErrInvalidCode, http.StatusNotFound, "table_not_found"},
	{table.ErrClosed, http.StatusGone, "table_closed"},
	{table.ErrTableFull, http.StatusConflict, "table_full"},
	{table.ErrNicknameTaken, http.StatusConflict, "nickname_taken"},
	{table.ErrRemoved, http.StatusForbidden, "removed"},
	{table.ErrPublicDisabled, http.StatusForbidden, "public_tables_disabled"},
	{table.ErrBlockedName, http.StatusBadRequest, "blocked_name"},
	{table.ErrBlockedNickname, http.StatusBadRequest, "blocked_nickname"},
	{table.ErrGuestTableLimit, http.StatusConflict, "guest_table_limit"},
	{table.ErrAddressTableLimit, http.StatusTooManyRequests, "address_table_limit"},
}

// errorResponse returns the status and body for err. Unknown errors are a
// 500 with a fixed code: their text never reaches the client.
func errorResponse(err error) (int, ErrorResponse) {
	var elsewhere table.SeatedElsewhereError
	if errors.As(err, &elsewhere) {
		return http.StatusConflict, ErrorResponse{
			Error: "seated_elsewhere", Table: &TableRef{Code: elsewhere.Code, Name: elsewhere.Name},
		}
	}
	for _, e := range httpErrors {
		if errors.Is(err, e.err) {
			return e.status, ErrorResponse{Error: e.code}
		}
	}
	return http.StatusInternalServerError, ErrorResponse{Error: "internal_error"}
}

// wsReasons maps command errors to the reason of action_rejected.
var wsReasons = []struct {
	err    error
	reason string
}{
	{table.ErrStale, "stale"},
	{poker.ErrNotYourTurn, "not_your_turn"},
	{poker.ErrActionNotAllowed, "action_not_allowed"},
	{poker.ErrAmountTooLow, "amount_too_low"},
	{poker.ErrAmountTooHigh, "amount_too_high"},
	{table.ErrNotHost, "not_host"},
	{table.ErrInvalidSeat, "invalid_seat"},
	{bot.ErrInvalidLevel, "invalid_level"},
	{table.ErrInvalidReaction, "invalid_reaction"},
	{table.ErrReactionLimit, "reaction_limit"},
	{table.ErrNotAllowedInPublic, "not_allowed_in_public"},
}

func rejectReason(err error) string {
	for _, r := range wsReasons {
		if errors.Is(err, r.err) {
			return r.reason
		}
	}
	return "not_allowed_now"
}

func rejectedMessage(actionSeq int64, err error) ActionRejectedMessage {
	return ActionRejectedMessage{Type: "action_rejected", ActionSeq: actionSeq, Reason: rejectReason(err)}
}
