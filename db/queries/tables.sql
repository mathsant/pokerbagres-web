-- name: CreateTable :one
INSERT INTO tables (code, name, small_blind, big_blind, seat_count, host_guest_id, status,
                    visibility, creator_guest_id, creator_address, chip_kind, reveal_hands, night_stats, no_rebuy)
VALUES ($1, $2, $3, $4, $5, $6, 'open', $7, $8, $9, $10, $11, $12, $13)
RETURNING id;

-- name: GetTableByCode :one
SELECT * FROM tables WHERE code = $1;

-- name: ListOpenTables :many
SELECT * FROM tables WHERE status = 'open' ORDER BY id;

-- UpdateTable also erases the address of the creator when the table closes.
-- name: UpdateTable :exec
UPDATE tables
SET dealer_seat = $2, hand_seq = $3, status = $4, closed_at = $5, host_guest_id = $6, closing = $7, night_stats = $8, match_state = $9, first_hand_at = $10,
    creator_address = CASE WHEN $4 = 'closed' THEN NULL ELSE creator_address END
WHERE id = $1;

-- ClearTableSeats frees every seat of a table before the players are written
-- again, so a seat or nickname that changed hands never trips the unique indexes.
-- name: ClearTableSeats :exec
UPDATE table_players SET seat = NULL WHERE table_id = $1 AND seat IS NOT NULL;

-- UpsertTablePlayer never gives a nickname back to a deleted account.
-- name: UpsertTablePlayer :exec
INSERT INTO table_players (table_id, guest_id, nickname, nickname_key, seat, stack, status, timeouts_in_a_row,
                           bot_level, sat_seq, exit_after_hand, played, account_id, left_at, left_stack, hands_won, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, now())
ON CONFLICT (table_id, guest_id) DO UPDATE
SET nickname = CASE WHEN table_players.anonymized THEN table_players.nickname ELSE excluded.nickname END,
    nickname_key = CASE WHEN table_players.anonymized THEN table_players.nickname_key ELSE excluded.nickname_key END,
    seat = excluded.seat,
    stack = excluded.stack,
    status = excluded.status,
    timeouts_in_a_row = excluded.timeouts_in_a_row,
    bot_level = excluded.bot_level,
    sat_seq = excluded.sat_seq,
    exit_after_hand = excluded.exit_after_hand,
    played = excluded.played,
    left_at = excluded.left_at,
    left_stack = excluded.left_stack,
    hands_won = excluded.hands_won,
    updated_at = now();

-- name: ListTablePlayers :many
SELECT * FROM table_players WHERE table_id = $1 ORDER BY guest_id;

-- name: InsertLedgerEntry :exec
INSERT INTO table_ledger_entries (table_id, seq, guest_id, kind, amount, created_at)
VALUES ($1, $2, $3, $4, $5, $6)
ON CONFLICT (table_id, seq) DO NOTHING;

-- name: ListLedgerEntries :many
SELECT * FROM table_ledger_entries WHERE table_id = $1 ORDER BY seq;
