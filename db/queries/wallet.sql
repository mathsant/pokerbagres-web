-- name: HasWalletEntry :one
SELECT EXISTS (SELECT 1 FROM wallet_entries WHERE idempotency_key = $1);

-- name: LastWalletEntry :one
SELECT * FROM wallet_entries WHERE account_id = $1 ORDER BY seq DESC LIMIT 1;

-- LastGrant is the welcome chips or the last refill: the wait counts from it.
-- name: LastGrant :one
SELECT * FROM wallet_entries
WHERE account_id = $1 AND kind IN ('welcome', 'refill')
ORDER BY seq DESC LIMIT 1;

-- name: InsertWalletEntry :exec
INSERT INTO wallet_entries (account_id, seq, kind, amount, balance_after, table_id, tournament_id, idempotency_key, created_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9);

-- ListWalletEntries has the code of the result of a tournament when the
-- account played it: someone may leave a queue that others fill.
-- name: ListWalletEntries :many
SELECT e.seq, e.kind, e.amount, e.balance_after, e.created_at, t.name AS table_name, r.code AS result_code
FROM wallet_entries e
LEFT JOIN tables t ON t.id = e.table_id
LEFT JOIN tournament_players p ON p.tournament_id = e.tournament_id AND p.account_id = e.account_id
LEFT JOIN tournaments g ON g.id = p.tournament_id
LEFT JOIN tables r ON r.id = g.table_id
WHERE e.account_id = @account_id AND e.seq < @before
ORDER BY e.seq DESC
LIMIT @page_size;
