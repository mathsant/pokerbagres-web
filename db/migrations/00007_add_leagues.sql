-- +goose Up
-- A match of a league is a tournament with no buy-in, which never has a queue.
ALTER TABLE tournaments
    DROP CONSTRAINT tournaments_buy_in_check,
    ADD CONSTRAINT tournaments_buy_in_check CHECK (buy_in > 0 OR buy_in = 0 AND status <> 'waiting');

-- One Sit & Go at a time; matches of leagues do not count.
ALTER TABLE tournament_players ADD COLUMN league boolean NOT NULL DEFAULT false;
DROP INDEX tournament_players_active_idx;
CREATE UNIQUE INDEX tournament_players_active_idx ON tournament_players (account_id) WHERE ended_at IS NULL AND NOT league;
CREATE INDEX tournament_players_playing_idx ON tournament_players (account_id) WHERE ended_at IS NULL;

CREATE TABLE leagues (
    id           bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name         text        NOT NULL CHECK (char_length(name) BETWEEN 1 AND 24),
    invite_code  text        NOT NULL UNIQUE,
    organizer_id bigint      REFERENCES accounts (id), -- null: nobody is left
    created_at   timestamptz NOT NULL
);

-- Who comes back takes the same row.
CREATE TABLE league_members (
    id         bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    league_id  bigint      NOT NULL REFERENCES leagues (id),
    account_id bigint      NOT NULL REFERENCES accounts (id),
    joined_at  timestamptz NOT NULL,
    left_at    timestamptz,
    UNIQUE (league_id, account_id)
);
CREATE INDEX league_members_account_idx ON league_members (account_id) WHERE left_at IS NULL;

CREATE TABLE league_seasons (
    id         bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    league_id  bigint      NOT NULL REFERENCES leagues (id),
    number     integer     NOT NULL CHECK (number > 0),
    matches    integer     NOT NULL CHECK (matches BETWEEN 1 AND 100),
    win_bonus  integer     NOT NULL CHECK (win_bonus >= 0),
    started_at timestamptz NOT NULL,
    ended_at   timestamptz, -- only when the organizer ends it early
    UNIQUE (league_id, number)
);

CREATE TABLE league_matches (
    id            bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    season_id     bigint      NOT NULL REFERENCES league_seasons (id),
    starts_at     timestamptz NOT NULL,
    status        text        NOT NULL CHECK (status IN ('scheduled', 'started', 'missed', 'cancelled')),
    tournament_id bigint      UNIQUE REFERENCES tournaments (id),
    created_at    timestamptz NOT NULL,
    CHECK ((tournament_id IS NOT NULL) = (status = 'started'))
);
-- Asking twice for the same match makes one.
CREATE UNIQUE INDEX league_matches_scheduled_idx ON league_matches (season_id, starts_at) WHERE status = 'scheduled';
CREATE INDEX league_matches_due_idx ON league_matches (starts_at) WHERE status = 'scheduled';

-- After the start, who is here and did not play missed the match.
CREATE TABLE league_confirmations (
    match_id     bigint      NOT NULL REFERENCES league_matches (id),
    account_id   bigint      NOT NULL REFERENCES accounts (id),
    confirmed_at timestamptz NOT NULL,
    PRIMARY KEY (match_id, account_id)
);

-- +goose Down
-- Erases every league and its matches: only for development.
DROP TABLE league_confirmations;
DROP TABLE league_matches;
DROP TABLE league_seasons;
DROP TABLE league_members;
DROP TABLE leagues;
DELETE FROM tournament_players WHERE league;
CREATE TEMP TABLE league_tables ON COMMIT DROP AS SELECT table_id FROM tournaments WHERE buy_in = 0;
DELETE FROM tournaments WHERE buy_in = 0;
DELETE FROM tables WHERE id IN (SELECT table_id FROM league_tables);
DROP INDEX tournament_players_playing_idx;
DROP INDEX tournament_players_active_idx;
ALTER TABLE tournament_players DROP COLUMN league;
CREATE UNIQUE INDEX tournament_players_active_idx ON tournament_players (account_id) WHERE ended_at IS NULL;
ALTER TABLE tournaments
    DROP CONSTRAINT tournaments_buy_in_check,
    ADD CONSTRAINT tournaments_buy_in_check CHECK (buy_in > 0);
