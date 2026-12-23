-- name: CreateAccount :one
INSERT INTO accounts (google_subject, email, nickname, nickname_key, created_at)
VALUES ($1, $2, $3, $4, $5)
RETURNING id;

-- name: GetAccount :one
SELECT * FROM accounts WHERE id = $1;

-- name: GetAccountByGoogleSubject :one
SELECT * FROM accounts WHERE google_subject = $1;

-- LockAccount is taken before anything that depends on the state of an
-- account. NO KEY UPDATE does not conflict with foreign key checks.
-- name: LockAccount :one
SELECT * FROM accounts WHERE id = $1 FOR NO KEY UPDATE;

-- name: RenameAccount :exec
UPDATE accounts SET nickname = $2, nickname_key = $3 WHERE id = $1;

-- name: EraseAccount :exec
UPDATE accounts
SET google_subject = NULL, email = NULL, nickname = NULL, nickname_key = NULL, deleted_at = $2
WHERE id = $1;

-- name: AnonymizeAccountPlayers :exec
UPDATE table_players SET nickname = '-', nickname_key = '-', anonymized = true WHERE account_id = $1;

-- GetAccountSeat is the wallet table where the account sits, if any.
-- name: GetAccountSeat :one
SELECT t.code, t.name, p.stack
FROM table_players p JOIN tables t ON t.id = p.table_id
WHERE p.account_id = $1 AND p.seat IS NOT NULL;

-- name: CreateSession :exec
INSERT INTO sessions (token_hash, account_id, created_at, last_used_at, expires_at)
VALUES ($1, $2, $3, $3, $4);

-- name: GetSession :one
SELECT s.last_used_at, s.expires_at, s.account_id, a.email, a.nickname
FROM sessions s JOIN accounts a ON a.id = s.account_id
WHERE s.token_hash = $1;

-- name: TouchSession :exec
UPDATE sessions SET last_used_at = $2, expires_at = $3 WHERE token_hash = $1;

-- name: DeleteSession :exec
DELETE FROM sessions WHERE token_hash = $1;

-- name: DeleteExpiredSessions :exec
DELETE FROM sessions WHERE account_id = $1 AND expires_at <= $2;

-- name: DeleteAccountSessions :many
DELETE FROM sessions WHERE account_id = $1 RETURNING token_hash;
