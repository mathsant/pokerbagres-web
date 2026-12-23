-- name: CreateEmailFlow :exec
INSERT INTO email_flows (token_hash, purpose, email, email_key, password_hash, account_id, code_hash, code_sent_at, code_expires_at, expires_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10);

-- name: GetEmailFlow :one
SELECT * FROM email_flows WHERE token_hash = $1;

-- name: LockEmailFlow :one
SELECT * FROM email_flows WHERE token_hash = $1 FOR UPDATE;

-- name: RenewEmailFlowCode :execrows
UPDATE email_flows
SET code_hash = $2, code_sent_at = $3, code_expires_at = $4, expires_at = $5, failed_attempts = 0
WHERE token_hash = $1 AND confirmed_at IS NULL;

-- name: FailEmailFlow :exec
UPDATE email_flows SET failed_attempts = failed_attempts + 1 WHERE token_hash = $1;

-- name: ConfirmEmailFlow :exec
UPDATE email_flows SET confirmed_at = $2, expires_at = $3 WHERE token_hash = $1;

-- name: DeleteEmailFlow :exec
DELETE FROM email_flows WHERE token_hash = $1;

-- DeletePendingEmailFlows makes the newest code of an email the only one.
-- name: DeletePendingEmailFlows :exec
DELETE FROM email_flows WHERE email_key = $1 AND purpose = $2 AND confirmed_at IS NULL;

-- name: DeleteAccountEmailFlows :exec
DELETE FROM email_flows f USING accounts a WHERE a.id = $1 AND f.email_key = a.email_key;

-- name: DeleteExpiredEmailFlows :exec
DELETE FROM email_flows WHERE expires_at <= $1;
