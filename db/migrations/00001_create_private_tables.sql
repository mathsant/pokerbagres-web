-- +goose Up
CREATE TABLE tables (
    id            bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    code          text        NOT NULL UNIQUE CHECK (code ~ '^[0-9A-HJKMNP-TV-Z]{8}$'),
    name          text        NOT NULL CHECK (char_length(name) BETWEEN 1 AND 24),
    small_blind   bigint      NOT NULL,
    big_blind     bigint      NOT NULL,
    seat_count    smallint    NOT NULL CHECK (seat_count BETWEEN 2 AND 9),
    host_guest_id text        NOT NULL,
    status        text        NOT NULL CHECK (status IN ('open', 'closed')),
    dealer_seat   smallint    NOT NULL DEFAULT -1,
    hand_seq      bigint      NOT NULL DEFAULT 0,
    created_at    timestamptz NOT NULL DEFAULT now(),
    closed_at     timestamptz,
    CHECK (small_blind > 0 AND big_blind >= small_blind)
);

CREATE INDEX tables_open_idx ON tables (id) WHERE status = 'open';

CREATE TABLE table_players (
    table_id          bigint      NOT NULL REFERENCES tables (id) ON DELETE CASCADE,
    guest_id          text        NOT NULL,
    nickname          text        NOT NULL CHECK (char_length(nickname) BETWEEN 1 AND 12),
    nickname_key      text        NOT NULL,
    seat              smallint,
    stack             bigint      NOT NULL CHECK (stack >= 0),
    status            text        NOT NULL CHECK (status IN ('active', 'sitting_out', 'busted', 'left', 'removed')),
    timeouts_in_a_row smallint    NOT NULL DEFAULT 0,
    updated_at        timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (table_id, guest_id)
);

CREATE UNIQUE INDEX table_players_seat_idx ON table_players (table_id, seat) WHERE seat IS NOT NULL;
CREATE UNIQUE INDEX table_players_nickname_idx ON table_players (table_id, nickname_key) WHERE seat IS NOT NULL;

CREATE TABLE table_ledger_entries (
    table_id   bigint      NOT NULL REFERENCES tables (id) ON DELETE CASCADE,
    seq        bigint      NOT NULL,
    guest_id   text        NOT NULL,
    kind       text        NOT NULL CHECK (kind IN ('buy_in', 'cash_out')),
    amount     bigint      NOT NULL CHECK (amount >= 0),
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (table_id, seq)
);

-- +goose Down
DROP TABLE table_ledger_entries;
DROP TABLE table_players;
DROP TABLE tables;
