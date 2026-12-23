-- +goose Up
ALTER TABLE table_players
    ADD COLUMN bot_level       text    CHECK (bot_level IN ('easy', 'medium', 'hard')),
    ADD COLUMN sat_seq         bigint  NOT NULL DEFAULT 0,
    ADD COLUMN exit_after_hand boolean NOT NULL DEFAULT false,
    ADD COLUMN played          boolean NOT NULL DEFAULT false;
ALTER TABLE table_players DROP CONSTRAINT table_players_status_check;
ALTER TABLE table_players ADD CONSTRAINT table_players_status_check
    CHECK (status IN ('active', 'sitting_out', 'busted', 'left', 'removed', 'waiting'));

-- +goose Down
DELETE FROM table_players WHERE status = 'waiting';
ALTER TABLE table_players DROP CONSTRAINT table_players_status_check;
ALTER TABLE table_players ADD CONSTRAINT table_players_status_check
    CHECK (status IN ('active', 'sitting_out', 'busted', 'left', 'removed'));
ALTER TABLE table_players
    DROP COLUMN played,
    DROP COLUMN exit_after_hand,
    DROP COLUMN sat_seq,
    DROP COLUMN bot_level;
