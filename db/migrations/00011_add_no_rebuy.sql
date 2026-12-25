-- +goose Up
-- no_rebuy is chosen when the table is created: who runs out of chips is out,
-- and the last one wins. match_state is the match, null until it starts.
ALTER TABLE tables
    ADD COLUMN no_rebuy boolean NOT NULL DEFAULT false,
    ADD COLUMN match_state jsonb,
    ADD CONSTRAINT tables_no_rebuy_check CHECK (NOT no_rebuy OR chip_kind <> 'tournament'),
    ADD CONSTRAINT tables_match_state_check CHECK (match_state IS NULL OR no_rebuy);

-- +goose Down
ALTER TABLE tables DROP COLUMN match_state, DROP COLUMN no_rebuy;
