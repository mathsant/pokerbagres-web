-- +goose Up
ALTER TABLE accounts
    ADD COLUMN email_key     text,
    ADD COLUMN password_hash text;
UPDATE accounts SET email_key = lower(btrim(email));
ALTER TABLE accounts
    ADD CONSTRAINT accounts_email_key_key UNIQUE (email_key),
    DROP CONSTRAINT accounts_personal_data_check,
    -- An open account has at least one way in. A deleted one keeps no personal data.
    ADD CONSTRAINT accounts_personal_data_check CHECK (
        CASE WHEN deleted_at IS NULL
            THEN num_nulls(email, email_key, nickname, nickname_key) = 0
                AND num_nonnulls(google_subject, password_hash) > 0
            ELSE num_nonnulls(google_subject, password_hash, email, email_key, nickname, nickname_key) = 0
        END);

-- One request for a code, in one browser.
CREATE TABLE email_flows (
    token_hash      bytea       PRIMARY KEY,
    purpose         text        NOT NULL CHECK (purpose IN ('signup', 'reset_password', 'create_password')),
    email           text        NOT NULL,
    email_key       text        NOT NULL,
    password_hash   text,
    account_id      bigint      REFERENCES accounts (id) ON DELETE CASCADE,
    code_hash       bytea       NOT NULL,
    code_sent_at    timestamptz NOT NULL,
    code_expires_at timestamptz NOT NULL,
    failed_attempts integer     NOT NULL DEFAULT 0,
    confirmed_at    timestamptz,
    expires_at      timestamptz NOT NULL,
    CONSTRAINT email_flows_password_check CHECK ((password_hash IS NOT NULL) = (purpose = 'signup')),
    CONSTRAINT email_flows_account_check CHECK ((account_id IS NOT NULL) = (purpose = 'create_password')),
    CONSTRAINT email_flows_confirmed_check CHECK (confirmed_at IS NULL OR purpose = 'signup')
);
CREATE INDEX email_flows_email_idx ON email_flows (email_key);
CREATE INDEX email_flows_expires_idx ON email_flows (expires_at);

-- +goose Down
-- An account with only a password keeps its wallet, but nobody can sign in to
-- it: only for development.
DROP TABLE email_flows;
ALTER TABLE accounts DROP CONSTRAINT accounts_personal_data_check;
UPDATE accounts SET google_subject = 'password:' || id WHERE deleted_at IS NULL AND google_subject IS NULL;
ALTER TABLE accounts
    DROP COLUMN password_hash,
    DROP COLUMN email_key,
    ADD CONSTRAINT accounts_personal_data_check CHECK (
        CASE WHEN deleted_at IS NULL
            THEN num_nulls(google_subject, email, nickname, nickname_key) = 0
            ELSE num_nonnulls(google_subject, email, nickname, nickname_key) = 0
        END);
