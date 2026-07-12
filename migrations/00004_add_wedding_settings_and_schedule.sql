-- +goose Up
CREATE TABLE wedding_settings (
    id UUID PRIMARY KEY,
    wedding_at TIMESTAMPTZ,
    venue_name TEXT,
    venue_address TEXT,
    latitude DOUBLE PRECISION CHECK (latitude BETWEEN -90 AND 90),
    longitude DOUBLE PRECISION CHECK (longitude BETWEEN -180 AND 180),
    map_url TEXT,
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL
);

INSERT INTO wedding_settings (id, created_at, updated_at)
VALUES ('00000000-0000-0000-0000-000000000002', now(), now());

CREATE TABLE schedule_items (
    id UUID PRIMARY KEY,
    title TEXT NOT NULL,
    description TEXT,
    start_time TEXT NOT NULL CHECK (start_time ~ '^([01][0-9]|2[0-3]):[0-5][0-9]$'),
    position INTEGER NOT NULL DEFAULT 0 CHECK (position >= 0),
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL
);

-- +goose Down
DROP TABLE schedule_items;
DROP TABLE wedding_settings;
