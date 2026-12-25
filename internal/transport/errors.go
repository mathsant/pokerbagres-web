package transport

import (
	"errors"
	"net/http"

	"github.com/mathsant/pokerbagres-web/internal/account"
	"github.com/mathsant/pokerbagres-web/internal/bot"
	"github.com/mathsant/pokerbagres-web/internal/league"
	"github.com/mathsant/pokerbagres-web/internal/poker"
	"github.com/mathsant/pokerbagres-web/internal/table"
	"github.com/mathsant/pokerbagres-web/internal/tournament/lobby"
	"github.com/mathsant/pokerbagres-web/internal/wallet"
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
	{table.ErrMatchStarted, http.StatusConflict, "match_started"},
	{table.ErrNotEnoughPlayers, http.StatusConflict, "not_enough_players"},
	{table.ErrNotHost, http.StatusForbidden, "not_host"},
	{table.ErrNotAllowedNow, http.StatusConflict, "not_allowed_now"},
	{table.ErrNicknameTaken, http.StatusConflict, "nickname_taken"},
	{table.ErrRemoved, http.StatusForbidden, "removed"},
	{table.ErrPublicDisabled, http.StatusForbidden, "public_tables_disabled"},
	{table.ErrBlockedName, http.StatusBadRequest, "blocked_name"},
	{table.ErrBlockedNickname, http.StatusBadRequest, "blocked_nickname"},
	{table.ErrGuestTableLimit, http.StatusConflict, "guest_table_limit"},
	{table.ErrBotsNotAllowed, http.StatusBadRequest, "bots_not_allowed"},
	{table.ErrRevealNotAllowed, http.StatusBadRequest, "reveal_not_allowed"},
	{table.ErrInvalidBuyIn, http.StatusBadRequest, "invalid_buy_in"},
	{table.ErrAccountRequired, http.StatusUnauthorized, "account_required"},
	{table.ErrAccountsDisabled, http.StatusForbidden, "accounts_disabled"},
	{table.ErrTryAgain, http.StatusServiceUnavailable, "try_again"},
	{wallet.ErrInsufficientFunds, http.StatusConflict, "insufficient_funds"},
	{wallet.ErrRefillNotReady, http.StatusConflict, "refill_not_ready"},
	{wallet.ErrAccountGone, http.StatusUnauthorized, "signed_out"},
	{account.ErrSignedOut, http.StatusUnauthorized, "signed_out"},
	{account.ErrInvalidSeal, http.StatusUnauthorized, "signup_expired"},
	{account.ErrNicknameInUse, http.StatusConflict, "nickname_in_use"},
	{account.ErrEmailInUse, http.StatusConflict, "email_in_use"},
	{account.ErrEmailUnverified, http.StatusForbidden, "email_unverified"},
	{errGoogleLoginDisabled, http.StatusForbidden, "google_login_disabled"},
	{errPasswordLoginDisabled, http.StatusForbidden, "password_login_disabled"},
	{account.ErrInvalidEmail, http.StatusBadRequest, "invalid_email"},
	{account.ErrInvalidPassword, http.StatusBadRequest, "invalid_password"},
	{account.ErrCommonPassword, http.StatusBadRequest, "common_password"},
	{account.ErrWrongCredentials, http.StatusUnauthorized, "wrong_credentials"},
	{account.ErrWrongPassword, http.StatusBadRequest, "wrong_password"},
	{account.ErrInvalidCode, http.StatusBadRequest, "invalid_code"},
	{account.ErrCodeExpired, http.StatusBadRequest, "code_expired"},
	{account.ErrCodeLimit, http.StatusTooManyRequests, "code_limit"},
	{account.ErrSignupLimit, http.StatusTooManyRequests, "signup_limit"},
	{account.ErrConfirmationOff, http.StatusForbidden, "email_confirmation_disabled"},
	{account.ErrFlowExpired, http.StatusUnauthorized, "email_flow_expired"},
	{account.ErrMailDown, http.StatusServiceUnavailable, "email_unavailable"},
	{account.ErrPasswordExists, http.StatusConflict, "password_exists"},
	{account.ErrNoPassword, http.StatusConflict, "no_password"},
	{account.ErrInTournament, http.StatusConflict, "in_tournament"},
	{table.ErrTournamentTable, http.StatusConflict, "tournament_table"},
	{errSitAndGoDisabled, http.StatusForbidden, "sit_and_go_disabled"},
	{lobby.ErrFull, http.StatusConflict, "tournament_full"},
	{lobby.ErrStarted, http.StatusConflict, "tournament_started"},
	{lobby.ErrNotFound, http.StatusNotFound, "result_not_found"},
	{errLeaguesDisabled, http.StatusForbidden, "leagues_disabled"},
	{league.ErrNotFound, http.StatusNotFound, "league_not_found"},
	{league.ErrNotOrganizer, http.StatusForbidden, "not_organizer"},
	{league.ErrInvalidName, http.StatusBadRequest, "invalid_league_name"},
	{league.ErrInvalidCount, http.StatusBadRequest, "invalid_match_count"},
	{league.ErrInvalidTime, http.StatusBadRequest, "invalid_match_time"},
	{league.ErrInviteNotFound, http.StatusNotFound, "league_invite_not_found"},
	{league.ErrLeagueFull, http.StatusConflict, "league_full"},
	{league.ErrTooManyLeagues, http.StatusConflict, "league_limit"},
	{league.ErrSeasonFull, http.StatusConflict, "season_full"},
	{league.ErrSeasonOver, http.StatusConflict, "season_over"},
	{league.ErrSeasonRunning, http.StatusConflict, "season_running"},
	{league.ErrMatchRunning, http.StatusConflict, "match_running"},
	{league.ErrMatchFull, http.StatusConflict, "match_full"},
	{league.ErrMatchNotOpen, http.StatusConflict, "match_not_open"},
	{table.ErrAddressTableLimit, http.StatusTooManyRequests, "address_table_limit"},
	{errPrivateTableLimit, http.StatusTooManyRequests, "private_table_limit"},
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
	var seated account.SeatedError
	if errors.As(err, &seated) {
		return http.StatusConflict, ErrorResponse{Error: "seated", Table: &TableRef{Code: seated.Code, Name: seated.Name}}
	}
	var back table.ReturnStackError
	if errors.As(err, &back) {
		return http.StatusConflict, ErrorResponse{Error: "return_stack", Min: back.Min, ForMs: msCeil(back.For)}
	}
	var locked account.LockedError
	if errors.As(err, &locked) {
		return http.StatusTooManyRequests, ErrorResponse{Error: "login_locked", ForMs: msCeil(locked.For)}
	}
	var soon account.TooSoonError
	if errors.As(err, &soon) {
		return http.StatusTooManyRequests, ErrorResponse{Error: "code_too_soon", ForMs: msCeil(soon.For)}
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
	{table.ErrBotsNotAllowed, "bots_not_allowed"},
	{table.ErrInvalidBuyIn, "invalid_buy_in"},
	{wallet.ErrInsufficientFunds, "insufficient_funds"},
	{table.ErrTryAgain, "try_again"},
	{table.ErrNotEnoughPlayers, "not_enough_players"},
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
