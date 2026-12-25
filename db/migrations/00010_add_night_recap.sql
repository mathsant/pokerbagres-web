-- +goose Up
-- What a private table keeps of its hands for the recap shown when it closes.
-- Null where there is no recap: public tables, tournaments, and the tables
-- from before this column.
ALTER TABLE tables ADD COLUMN night_stats jsonb;

-- +goose Down
ALTER TABLE tables DROP COLUMN night_stats;
