-- +goose Up
ALTER TABLE guests ADD COLUMN last_login_at TIMESTAMPTZ;

-- +goose Down
ALTER TABLE guests DROP COLUMN last_login_at;
