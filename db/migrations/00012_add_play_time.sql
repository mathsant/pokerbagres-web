-- +goose Up
-- first_hand_at is when the first hand started: null before it, and at tables
-- that had played before this column. hands_won counts the hands in which the
-- player took a share of a pot.
ALTER TABLE tables ADD COLUMN first_hand_at timestamptz;
ALTER TABLE table_players
    ADD COLUMN hands_won integer NOT NULL DEFAULT 0,
    ADD CONSTRAINT table_players_hands_won_check CHECK (hands_won >= 0);

-- +goose Down
ALTER TABLE table_players DROP COLUMN hands_won;
ALTER TABLE tables DROP COLUMN first_hand_at;
