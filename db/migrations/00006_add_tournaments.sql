-- +goose Up
ALTER TABLE tables DROP CONSTRAINT tables_chip_kind_check;
ALTER TABLE tables ADD CONSTRAINT tables_chip_kind_check CHECK (chip_kind IN ('table', 'wallet', 'tournament'));

CREATE TABLE tournaments (
    id               bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    buy_in           bigint      NOT NULL CHECK (buy_in > 0),
    seat_count       smallint    NOT NULL CHECK (seat_count BETWEEN 2 AND 9),
    status           text        NOT NULL CHECK (status IN ('waiting', 'starting', 'running', 'paused', 'finished', 'cancelled')),
    structure        jsonb       NOT NULL,
    table_id         bigint      UNIQUE REFERENCES tables (id),
    level_elapsed_ms bigint      NOT NULL DEFAULT 0 CHECK (level_elapsed_ms >= 0),
    winning_hand     jsonb,
    created_at       timestamptz NOT NULL,
    started_at       timestamptz,
    finished_at      timestamptz,
    CHECK (status IN ('waiting', 'cancelled') OR table_id IS NOT NULL)
);
-- One open tournament of each kind.
CREATE UNIQUE INDEX tournaments_waiting_idx ON tournaments (buy_in, seat_count) WHERE status = 'waiting';

-- The id names one entry: leaving the queue erases it, and entering again
-- makes another, with other keys in the wallet.
CREATE TABLE tournament_players (
    id            bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    tournament_id bigint      NOT NULL REFERENCES tournaments (id),
    account_id    bigint      NOT NULL REFERENCES accounts (id),
    seat          smallint,
    position      smallint    CHECK (position > 0),
    prize         bigint      NOT NULL DEFAULT 0 CHECK (prize >= 0),
    refund        bigint      NOT NULL DEFAULT 0 CHECK (refund >= 0),
    joined_at     timestamptz NOT NULL,
    ended_at      timestamptz,
    UNIQUE (tournament_id, account_id)
);
-- One tournament at a time, counting the queue.
CREATE UNIQUE INDEX tournament_players_active_idx ON tournament_players (account_id) WHERE ended_at IS NULL;

ALTER TABLE wallet_entries
    ADD COLUMN tournament_id bigint REFERENCES tournaments (id),
    DROP CONSTRAINT wallet_entries_amount_check,
    ADD CONSTRAINT wallet_entries_amount_check CHECK (
        CASE kind
            WHEN 'welcome' THEN amount > 0
            WHEN 'refill' THEN amount > 0
            WHEN 'table_cash_out' THEN amount > 0
            WHEN 'table_buy_in' THEN amount < 0
            WHEN 'account_closed' THEN amount <= 0
            WHEN 'tournament_buy_in' THEN amount < 0
            WHEN 'tournament_refund' THEN amount > 0
            WHEN 'tournament_prize' THEN amount > 0
            ELSE false
        END),
    ADD CONSTRAINT wallet_entries_tournament_check
        CHECK ((tournament_id IS NOT NULL) = (kind IN ('tournament_buy_in', 'tournament_refund', 'tournament_prize')));

-- +goose Down
-- Erases every tournament and its wallet entries, so balances stop matching
-- the ledger: only for development.
ALTER TABLE wallet_entries DISABLE TRIGGER wallet_entries_immutable;
DELETE FROM wallet_entries WHERE tournament_id IS NOT NULL;
ALTER TABLE wallet_entries ENABLE TRIGGER wallet_entries_immutable;
ALTER TABLE wallet_entries
    DROP CONSTRAINT wallet_entries_tournament_check,
    DROP COLUMN tournament_id,
    DROP CONSTRAINT wallet_entries_amount_check,
    ADD CONSTRAINT wallet_entries_amount_check CHECK (
        CASE kind
            WHEN 'welcome' THEN amount > 0
            WHEN 'refill' THEN amount > 0
            WHEN 'table_cash_out' THEN amount > 0
            WHEN 'table_buy_in' THEN amount < 0
            WHEN 'account_closed' THEN amount <= 0
            ELSE false
        END);
DROP TABLE tournament_players;
DROP TABLE tournaments;
DELETE FROM tables WHERE chip_kind = 'tournament';
ALTER TABLE tables DROP CONSTRAINT tables_chip_kind_check;
ALTER TABLE tables ADD CONSTRAINT tables_chip_kind_check CHECK (chip_kind IN ('table', 'wallet'));
