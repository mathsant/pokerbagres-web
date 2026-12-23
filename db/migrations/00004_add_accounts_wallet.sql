-- +goose Up
CREATE TABLE accounts (
    id             bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    google_subject text UNIQUE,
    email          text,
    nickname       text CHECK (char_length(nickname) BETWEEN 1 AND 12),
    nickname_key   text UNIQUE,
    created_at     timestamptz NOT NULL DEFAULT now(),
    deleted_at     timestamptz,
    -- A deleted account keeps no personal data.
    CONSTRAINT accounts_personal_data_check CHECK (
        CASE WHEN deleted_at IS NULL
            THEN num_nulls(google_subject, email, nickname, nickname_key) = 0
            ELSE num_nonnulls(google_subject, email, nickname, nickname_key) = 0
        END)
);

CREATE TABLE sessions (
    token_hash   bytea       PRIMARY KEY,
    account_id   bigint      NOT NULL REFERENCES accounts (id) ON DELETE CASCADE,
    created_at   timestamptz NOT NULL,
    last_used_at timestamptz NOT NULL,
    expires_at   timestamptz NOT NULL
);
CREATE INDEX sessions_account_idx ON sessions (account_id);

CREATE TABLE wallet_entries (
    account_id      bigint      NOT NULL REFERENCES accounts (id),
    seq             bigint      NOT NULL CHECK (seq > 0),
    kind            text        NOT NULL,
    amount          bigint      NOT NULL,
    balance_after   bigint      NOT NULL CHECK (balance_after >= 0),
    table_id        bigint      REFERENCES tables (id),
    idempotency_key text        NOT NULL UNIQUE,
    created_at      timestamptz NOT NULL,
    PRIMARY KEY (account_id, seq),
    CONSTRAINT wallet_entries_amount_check CHECK (
        CASE kind
            WHEN 'welcome' THEN amount > 0
            WHEN 'refill' THEN amount > 0
            WHEN 'table_cash_out' THEN amount > 0
            WHEN 'table_buy_in' THEN amount < 0
            WHEN 'account_closed' THEN amount <= 0
            ELSE false
        END),
    CONSTRAINT wallet_entries_table_check
        CHECK ((table_id IS NOT NULL) = (kind IN ('table_buy_in', 'table_cash_out')))
);

-- +goose StatementBegin
CREATE FUNCTION wallet_entries_immutable() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    RAISE EXCEPTION 'wallet_entries only accepts INSERT';
END
$$;
-- +goose StatementEnd
CREATE TRIGGER wallet_entries_immutable BEFORE UPDATE OR DELETE ON wallet_entries
    FOR EACH ROW EXECUTE FUNCTION wallet_entries_immutable();

ALTER TABLE tables
    ADD COLUMN chip_kind text    NOT NULL DEFAULT 'table' CHECK (chip_kind IN ('table', 'wallet')),
    ADD COLUMN closing   boolean NOT NULL DEFAULT false;

ALTER TABLE table_players
    ADD COLUMN account_id bigint REFERENCES accounts (id),
    ADD COLUMN left_at    timestamptz,
    ADD COLUMN left_stack bigint  NOT NULL DEFAULT 0 CHECK (left_stack >= 0),
    ADD COLUMN anonymized boolean NOT NULL DEFAULT false;
CREATE UNIQUE INDEX table_players_account_seat_idx ON table_players (account_id)
    WHERE account_id IS NOT NULL AND seat IS NOT NULL;

-- +goose Down
-- Erases every account and wallet: only for development.
UPDATE table_players SET seat = NULL, stack = 0, status = 'left'
WHERE table_id IN (SELECT id FROM tables WHERE chip_kind = 'wallet') AND seat IS NOT NULL;
UPDATE tables SET status = 'closed', closed_at = now(), creator_address = NULL
WHERE chip_kind = 'wallet' AND status = 'open';
ALTER TABLE table_players
    DROP COLUMN anonymized,
    DROP COLUMN left_stack,
    DROP COLUMN left_at,
    DROP COLUMN account_id;
ALTER TABLE tables
    DROP COLUMN closing,
    DROP COLUMN chip_kind;
DROP TABLE wallet_entries;
DROP FUNCTION wallet_entries_immutable;
DROP TABLE sessions;
DROP TABLE accounts;
