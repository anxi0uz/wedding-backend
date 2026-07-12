-- +goose Up
CREATE TABLE guests (
    id UUID PRIMARY KEY,
    first_name TEXT NOT NULL,
    last_name TEXT NOT NULL,
    role TEXT NOT NULL DEFAULT 'guest' CHECK (role IN ('guest', 'admin')),
    rsvp_status TEXT CHECK (rsvp_status IN ('attending', 'declined', 'unsure')),
    allergies TEXT,
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL
);

CREATE UNIQUE INDEX guests_normalized_name_uidx
    ON guests (lower(btrim(first_name)), lower(btrim(last_name)));

CREATE TABLE menu_items (
    id UUID PRIMARY KEY,
    name TEXT NOT NULL,
    description TEXT,
    position INTEGER NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL
);

INSERT INTO guests (id, first_name, last_name, role, created_at, updated_at)
VALUES ('00000000-0000-0000-0000-000000000001', 'Полина', 'Наумова', 'admin', now(), now());

-- +goose Down
DROP TABLE menu_items;
DROP TABLE guests;
