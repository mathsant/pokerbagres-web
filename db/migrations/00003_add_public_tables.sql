-- +goose Up
ALTER TABLE tables
    ADD COLUMN visibility       text NOT NULL DEFAULT 'private' CHECK (visibility IN ('private', 'public')),
    ADD COLUMN creator_guest_id text NOT NULL DEFAULT '',
    ADD COLUMN creator_address  text;
UPDATE tables SET creator_guest_id = host_guest_id;
-- The address only serves the limit of open public tables, and goes away with them.
ALTER TABLE tables ADD CONSTRAINT tables_creator_address_check
    CHECK (creator_address IS NULL OR (visibility = 'public' AND status = 'open'));

-- +goose Down
-- Without the column a public table would turn into an open private one.
UPDATE tables SET status = 'closed', closed_at = now(), creator_address = NULL
WHERE visibility = 'public' AND status = 'open';
ALTER TABLE tables
    DROP CONSTRAINT tables_creator_address_check,
    DROP COLUMN creator_address,
    DROP COLUMN creator_guest_id,
    DROP COLUMN visibility;
