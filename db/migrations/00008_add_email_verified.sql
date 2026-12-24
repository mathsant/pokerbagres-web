-- +goose Up
-- False for an account made while EMAIL_CONFIRMATION was off: nobody proved
-- that the email is theirs. Until now every account had it proved.
ALTER TABLE accounts ADD COLUMN email_verified boolean NOT NULL DEFAULT true;

-- +goose Down
ALTER TABLE accounts DROP COLUMN email_verified;
