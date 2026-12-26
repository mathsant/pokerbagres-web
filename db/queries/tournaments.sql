-- name: CreateTournament :exec
INSERT INTO tournaments (buy_in, seat_count, status, structure, created_at)
VALUES ($1, $2, 'waiting', $3, $4)
ON CONFLICT DO NOTHING;

-- ListWaitingTournaments has every open one with how many are in it.
-- name: ListWaitingTournaments :many
SELECT t.id, t.buy_in, t.seat_count, t.structure, count(p.id) AS occupied
FROM tournaments t LEFT JOIN tournament_players p ON p.tournament_id = t.id
WHERE t.status = 'waiting'
GROUP BY t.id
ORDER BY t.buy_in, t.seat_count;

-- ListActiveTournaments has the ones of the Sit & Go, or those of the leagues.
-- name: ListActiveTournaments :many
SELECT id FROM tournaments
WHERE status NOT IN ('finished', 'cancelled') AND (buy_in = 0) = sqlc.arg(league)::boolean
ORDER BY id;

-- name: LockTournament :one
SELECT * FROM tournaments WHERE id = $1 FOR NO KEY UPDATE;

-- name: GetTournamentByTable :one
SELECT * FROM tournaments WHERE table_id = $1;

-- name: SetTournamentStructure :exec
UPDATE tournaments SET structure = $2 WHERE id = $1;

-- name: StartTournament :exec
UPDATE tournaments SET status = 'starting', table_id = $2, started_at = $3 WHERE id = $1;

-- name: SaveTournament :exec
UPDATE tournaments
SET status = $2, level_elapsed_ms = $3, winning_hand = $4, finished_at = $5
WHERE id = $1;

-- name: CancelTournament :exec
UPDATE tournaments SET status = 'cancelled', finished_at = $2 WHERE id = $1;

-- CreateMatchTournament is a match of a league: no buy-in and no queue. It
-- starts with its table in the same transaction.
-- name: CreateMatchTournament :one
INSERT INTO tournaments (buy_in, seat_count, status, structure, table_id, created_at, started_at)
VALUES (0, $1, 'starting', $2, $3, $4, $4)
RETURNING id;

-- name: EnterMatchTournament :exec
INSERT INTO tournament_players (tournament_id, account_id, seat, joined_at, league)
VALUES ($1, $2, $3, $4, true);

-- name: EnterTournament :one
INSERT INTO tournament_players (tournament_id, account_id, joined_at)
VALUES ($1, $2, $3)
RETURNING id;

-- name: DeleteTournamentPlayer :exec
DELETE FROM tournament_players WHERE id = $1;

-- name: SeatTournamentPlayer :exec
UPDATE tournament_players SET seat = $2 WHERE id = $1;

-- name: EndTournamentPlayer :exec
UPDATE tournament_players SET position = $2, prize = $3, refund = $4, ended_at = $5 WHERE id = $1;

-- ListTournamentPlayers is in the order of entry.
-- name: ListTournamentPlayers :many
SELECT * FROM tournament_players WHERE tournament_id = $1 ORDER BY id;

-- GetActiveTournament is the Sit & Go the account waits for or plays, if any.
-- name: GetActiveTournament :one
SELECT t.id, t.buy_in, t.seat_count, tb.code,
    (SELECT count(*) FROM tournament_players o WHERE o.tournament_id = t.id) AS occupied
FROM tournament_players p
JOIN tournaments t ON t.id = p.tournament_id
LEFT JOIN tables tb ON tb.id = t.table_id
WHERE p.account_id = $1 AND p.ended_at IS NULL AND NOT p.league;

-- IsInTournament counts the matches of leagues too.
-- name: IsInTournament :one
SELECT EXISTS (SELECT 1 FROM tournament_players WHERE account_id = $1 AND ended_at IS NULL);

-- ListQueuedAccounts are the ones in a queue, not playing.
-- name: ListQueuedAccounts :many
SELECT p.account_id
FROM tournament_players p JOIN tournaments t ON t.id = p.tournament_id
WHERE t.status = 'waiting';

-- GetTournamentResult finds a started tournament by the code of its table,
-- only for someone who played it.
-- name: GetTournamentResult :one
SELECT t.*
FROM tournaments t JOIN tables tb ON tb.id = t.table_id
WHERE tb.code = $1 AND t.buy_in > 0
  AND EXISTS (SELECT 1 FROM tournament_players p WHERE p.tournament_id = t.id AND p.account_id = $2);

-- hands_counted is false when the table had played before hands were counted.
-- name: ListTournamentResults :many
SELECT p.account_id, p.position, p.prize, p.refund, tp.nickname, tp.anonymized, tp.hands_won,
    (tb.first_hand_at IS NOT NULL)::boolean AS hands_counted
FROM tournament_players p
JOIN tournaments t ON t.id = p.tournament_id
JOIN tables tb ON tb.id = t.table_id
JOIN table_players tp ON tp.table_id = t.table_id AND tp.seat = p.seat
WHERE t.id = $1
ORDER BY p.position NULLS FIRST, p.seat;

-- CloseTournamentTable closes the table of a cancelled tournament.
-- name: CloseTournamentTable :one
UPDATE tables SET status = 'closed', closed_at = $2 WHERE id = $1 RETURNING dealer_seat;
