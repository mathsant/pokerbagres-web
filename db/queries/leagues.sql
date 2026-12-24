-- name: CreateLeague :one
INSERT INTO leagues (name, invite_code, organizer_id, created_at) VALUES ($1, $2, $3, $4) RETURNING id;

-- name: LockLeague :one
SELECT * FROM leagues WHERE id = $1 FOR NO KEY UPDATE;

-- name: GetLeague :one
SELECT * FROM leagues WHERE id = $1;

-- name: GetLeagueByInvite :one
SELECT * FROM leagues WHERE invite_code = $1;

-- name: SetLeagueInvite :exec
UPDATE leagues SET invite_code = $2 WHERE id = $1;

-- JoinLeague says how many rows changed: 0 when already a member.
-- name: JoinLeague :execrows
INSERT INTO league_members (league_id, account_id, joined_at) VALUES ($1, $2, $3)
ON CONFLICT (league_id, account_id) DO UPDATE SET joined_at = excluded.joined_at, left_at = NULL
WHERE league_members.left_at IS NOT NULL;

-- name: IsLeagueMember :one
SELECT EXISTS (SELECT 1 FROM league_members WHERE league_id = $1 AND account_id = $2 AND left_at IS NULL);

-- name: CountLeagueMembers :one
SELECT count(*) FROM league_members WHERE league_id = $1 AND left_at IS NULL;

-- name: CountAccountLeagues :one
SELECT count(*) FROM league_members WHERE account_id = $1 AND left_at IS NULL;

-- name: ListLeagueMembers :many
SELECT m.id, m.account_id, a.nickname
FROM league_members m JOIN accounts a ON a.id = m.account_id
WHERE m.league_id = $1 AND m.left_at IS NULL
ORDER BY m.joined_at, m.id;

-- ListAccountLeagues has the next match of each one, if any.
-- name: ListAccountLeagues :many
SELECT l.id, l.name,
    (SELECT count(*) FROM league_members o WHERE o.league_id = l.id AND o.left_at IS NULL) AS members,
    (SELECT min(g.starts_at) FROM league_matches g JOIN league_seasons s ON s.id = g.season_id
        WHERE s.league_id = l.id AND g.status = 'scheduled')::timestamptz AS next_match_at
FROM leagues l JOIN league_members m ON m.league_id = l.id
WHERE m.account_id = $1 AND m.left_at IS NULL
ORDER BY m.joined_at, m.id;

-- LockAccountLeagues comes before LeaveLeagues, so that two members who leave
-- at once do not name each other the organizer.
-- name: LockAccountLeagues :many
SELECT l.id FROM leagues l JOIN league_members m ON m.league_id = l.id
WHERE m.account_id = $1 AND m.left_at IS NULL
ORDER BY l.id FOR NO KEY UPDATE OF l;

-- LeaveLeagues takes the account out of one league, or of all of them, and of
-- the matches to come. The oldest member left becomes the organizer.
-- name: LeaveLeagues :exec
WITH gone AS (
    UPDATE league_members SET left_at = sqlc.arg(now)
    WHERE account_id = sqlc.arg(account_id) AND left_at IS NULL
      AND (sqlc.narg(league_id)::bigint IS NULL OR league_id = sqlc.narg(league_id))
    RETURNING league_id
), unconfirmed AS (
    DELETE FROM league_confirmations c
    USING league_matches g JOIN league_seasons s ON s.id = g.season_id
    WHERE c.match_id = g.id AND c.account_id = sqlc.arg(account_id) AND g.status = 'scheduled'
      AND s.league_id IN (SELECT league_id FROM gone)
)
UPDATE leagues l SET organizer_id = (
    SELECT m.account_id FROM league_members m
    WHERE m.league_id = l.id AND m.left_at IS NULL AND m.account_id <> sqlc.arg(account_id)
    ORDER BY m.joined_at, m.id LIMIT 1
)
WHERE l.organizer_id = sqlc.arg(account_id) AND l.id IN (SELECT league_id FROM gone);

-- name: CreateSeason :exec
INSERT INTO league_seasons (league_id, number, matches, win_bonus, started_at) VALUES ($1, $2, $3, $4, $5);

-- ListSeasons is newest first. taken counts the matches that use a place in
-- the season: played, running and to come.
-- name: ListSeasons :many
SELECT s.id, s.number, s.matches, s.win_bonus, s.ended_at,
    count(*) FILTER (WHERE t.status = 'finished') AS played,
    count(*) FILTER (WHERE t.status NOT IN ('finished', 'cancelled')) AS running,
    count(*) FILTER (WHERE g.status = 'scheduled') AS scheduled
FROM league_seasons s
LEFT JOIN league_matches g ON g.season_id = s.id
LEFT JOIN tournaments t ON t.id = g.tournament_id
WHERE s.league_id = $1
GROUP BY s.id
ORDER BY s.number DESC;

-- name: EndSeason :exec
UPDATE league_seasons SET ended_at = $2 WHERE id = $1;

-- name: CancelScheduledMatches :exec
UPDATE league_matches SET status = 'cancelled' WHERE season_id = $1 AND status = 'scheduled';

-- name: ScheduleMatch :exec
INSERT INTO league_matches (season_id, starts_at, status, created_at) VALUES ($1, $2, 'scheduled', $3)
ON CONFLICT DO NOTHING;

-- GetMatch finds a match of a league.
-- name: GetMatch :one
SELECT g.* FROM league_matches g JOIN league_seasons s ON s.id = g.season_id
WHERE g.id = $1 AND s.league_id = $2;

-- name: SetMatchStatus :exec
UPDATE league_matches SET status = $2, tournament_id = $3 WHERE id = $1;

-- ListOpenMatches has the ones to come or being played, of one season.
-- name: ListOpenMatches :many
SELECT g.id, g.starts_at, g.status, tb.code
FROM league_matches g
LEFT JOIN tournaments t ON t.id = g.tournament_id
LEFT JOIN tables tb ON tb.id = t.table_id
WHERE g.season_id = $1 AND (g.status = 'scheduled' OR t.status NOT IN ('finished', 'cancelled'))
ORDER BY g.starts_at, g.id;

-- GetLastMatch is the last one that was due, unless it was cancelled.
-- name: GetLastMatch :one
SELECT * FROM league_matches WHERE season_id = $1 AND status IN ('started', 'missed')
ORDER BY starts_at DESC, id DESC LIMIT 1;

-- name: ListDueMatches :many
SELECT g.id, g.starts_at, s.league_id, l.name
FROM league_matches g
JOIN league_seasons s ON s.id = g.season_id
JOIN leagues l ON l.id = s.league_id
WHERE g.status = 'scheduled' AND g.starts_at <= $1
ORDER BY g.starts_at, g.id;

-- name: NextMatchAt :one
SELECT min(starts_at)::timestamptz FROM league_matches WHERE status = 'scheduled' AND starts_at > $1;

-- name: Confirm :exec
INSERT INTO league_confirmations (match_id, account_id, confirmed_at) VALUES ($1, $2, $3)
ON CONFLICT DO NOTHING;

-- name: Unconfirm :exec
DELETE FROM league_confirmations WHERE match_id = $1 AND account_id = $2;

-- name: ListConfirmations :many
SELECT c.match_id, c.account_id, a.nickname
FROM league_confirmations c JOIN accounts a ON a.id = c.account_id
WHERE c.match_id = ANY(sqlc.arg(match_ids)::bigint[])
ORDER BY c.confirmed_at, c.account_id;

-- ListLeagueFinishes has every place of every finished match of a league, the
-- oldest match first.
-- name: ListLeagueFinishes :many
SELECT s.id AS season_id, t.id AS tournament_id, g.starts_at, tb.code, p.account_id, p.position, a.nickname
FROM league_matches g
JOIN league_seasons s ON s.id = g.season_id
JOIN tournaments t ON t.id = g.tournament_id
JOIN tables tb ON tb.id = t.table_id
JOIN tournament_players p ON p.tournament_id = t.id
JOIN accounts a ON a.id = p.account_id
WHERE s.league_id = $1 AND t.status = 'finished'
ORDER BY t.finished_at, t.id, p.position, p.seat;

-- GetMatchByCode finds a started match by the code of its table, for a member
-- of the league or someone who played it.
-- name: GetMatchByCode :one
SELECT g.id, g.starts_at, g.tournament_id, t.status, t.winning_hand, s.win_bonus, l.id AS league_id, l.name,
    EXISTS (SELECT 1 FROM league_members m WHERE m.league_id = l.id AND m.account_id = $2 AND m.left_at IS NULL) AS is_member
FROM tables tb
JOIN tournaments t ON t.table_id = tb.id
JOIN league_matches g ON g.tournament_id = t.id
JOIN league_seasons s ON s.id = g.season_id
JOIN leagues l ON l.id = s.league_id
WHERE tb.code = $1 AND (
    EXISTS (SELECT 1 FROM league_members m WHERE m.league_id = l.id AND m.account_id = $2 AND m.left_at IS NULL)
    OR EXISTS (SELECT 1 FROM tournament_players p WHERE p.tournament_id = t.id AND p.account_id = $2));

-- ListAbsent are the ones who confirmed a started match and did not play.
-- name: ListAbsent :many
SELECT a.nickname FROM league_confirmations c JOIN accounts a ON a.id = c.account_id
WHERE c.match_id = $1 AND NOT EXISTS (
    SELECT 1 FROM league_matches g JOIN tournament_players p ON p.tournament_id = g.tournament_id
    WHERE g.id = c.match_id AND p.account_id = c.account_id)
ORDER BY c.confirmed_at, c.account_id;

-- GetActiveMatch is the newest match of a league that the account still plays.
-- name: GetActiveMatch :one
SELECT tb.code, l.name
FROM tournament_players p
JOIN league_matches g ON g.tournament_id = p.tournament_id
JOIN league_seasons s ON s.id = g.season_id
JOIN leagues l ON l.id = s.league_id
JOIN tournaments t ON t.id = p.tournament_id
JOIN tables tb ON tb.id = t.table_id
WHERE p.account_id = $1 AND p.ended_at IS NULL AND p.league
ORDER BY t.id DESC LIMIT 1;
