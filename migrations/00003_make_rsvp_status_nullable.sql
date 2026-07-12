-- +goose Up
ALTER TABLE guests ALTER COLUMN rsvp_status DROP DEFAULT;
ALTER TABLE guests ALTER COLUMN rsvp_status DROP NOT NULL;
ALTER TABLE guests DROP CONSTRAINT guests_rsvp_status_check;
UPDATE guests SET rsvp_status = NULL WHERE rsvp_status = 'pending';
ALTER TABLE guests ADD CONSTRAINT guests_rsvp_status_check
    CHECK (rsvp_status IN ('attending', 'declined', 'unsure'));

-- +goose Down
UPDATE guests SET rsvp_status = 'pending' WHERE rsvp_status IS NULL;
ALTER TABLE guests DROP CONSTRAINT guests_rsvp_status_check;
ALTER TABLE guests ADD CONSTRAINT guests_rsvp_status_check
    CHECK (rsvp_status IN ('pending', 'attending', 'declined', 'unsure'));
ALTER TABLE guests ALTER COLUMN rsvp_status SET NOT NULL;
ALTER TABLE guests ALTER COLUMN rsvp_status SET DEFAULT 'pending';
