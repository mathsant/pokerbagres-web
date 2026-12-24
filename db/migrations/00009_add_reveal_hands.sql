-- +goose Up
-- Opens the cards of everyone when a hand ends. Chosen when the table is
-- created, and only at private tables played with table chips.
ALTER TABLE tables
    ADD COLUMN reveal_hands boolean NOT NULL DEFAULT false,
    ADD CONSTRAINT tables_reveal_hands_check
        CHECK (NOT reveal_hands OR (visibility = 'private' AND chip_kind = 'table'));

-- +goose Down
ALTER TABLE tables DROP COLUMN reveal_hands;
