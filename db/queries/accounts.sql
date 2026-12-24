-- name: CreateAccount :one
INSERT INTO accounts (google_subject, password_hash, email, email_key, nickname, nickname_key, created_at, email_verified)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
RETURNING id;

-- name: GetAccount :one
SELECT * FROM accounts WHERE id = $1;

-- name: GetAccountByGoogleSubject :one
SELECT * FROM accounts WHERE google_subject = $1;

-- name: GetAccountByEmailKey :one
SELECT * FROM accounts WHERE email_key = $1;

-- LinkGoogle never replaces the Google of an account.
-- name: LinkGoogle :execrows
UPDATE accounts SET google_subject = $2 WHERE id = $1 AND google_subject IS NULL;

-- name: SetPassword :exec
UPDATE accounts SET password_hash = $2 WHERE id = $1;

-- name: VerifyEmail :exec
UPDATE accounts SET email_verified = true WHERE id = $1;

-- LockAccount is taken before anything that depends on the state of an
-- account. NO KEY UPDATE does not conflict with foreign key checks.
-- name: LockAccount :one
SELECT * FROM accounts WHERE id = $1 FOR NO KEY UPDATE;

-- name: RenameAccount :exec
UPDATE accounts SET nickname = $2, nickname_key = $3 WHERE id = $1;

-- name: EraseAccount :exec
UPDATE accounts
SET google_subject = NULL, password_hash = NULL, email = NULL, email_key = NULL, nickname = NULL, nickname_key = NULL, deleted_at = $2
WHERE id = $1;

-- name: AnonymizeAccountPlayers :exec
UPDATE table_players SET nickname = '-', nickname_key = '-', anonymized = true WHERE account_id = $1;

-- Tables of tournaments have no account_id, whose index allows one wallet
-- table per account: the link is in tournament_players. The key keeps the
-- index of nicknames unique, since the seats stay taken.
-- name: AnonymizeTournamentPlayers :exec
UPDATE table_players tp SET nickname = '-', nickname_key = '-' || tp.seat, anonymized = true
FROM tournaments t JOIN tournament_players p ON p.tournament_id = t.id
WHERE p.account_id = $1 AND tp.table_id = t.table_id AND tp.seat = p.seat;

-- GetAccountSeat is the wallet table where the account sits, if any.
-- name: GetAccountSeat :one
SELECT t.code, t.name, p.stack
FROM table_players p JOIN tables t ON t.id = p.table_id
WHERE p.account_id = $1 AND p.seat IS NOT NULL;

-- name: CreateSession :exec
INSERT INTO sessions (token_hash, account_id, created_at, last_used_at, expires_at)
VALUES ($1, $2, $3, $3, $4);

-- name: GetSession :one
SELECT s.last_used_at, s.expires_at, s.account_id, a.email, a.nickname,
    (a.google_subject IS NOT NULL)::boolean AS has_google, (a.password_hash IS NOT NULL)::boolean AS has_password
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

-- name: DeleteOtherSessions :many
DELETE FROM sessions WHERE account_id = $1 AND token_hash <> $2 RETURNING token_hash;
