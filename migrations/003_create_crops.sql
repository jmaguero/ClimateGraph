-- +migrate Up
CREATE TYPE crop_status AS ENUM ('GROWING', 'HARVESTED', 'FAILED');

CREATE TABLE IF NOT EXISTS crops (
    id                   UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    zone_id              UUID NOT NULL REFERENCES zones(id) ON DELETE CASCADE,
    name                 TEXT NOT NULL,
    species              TEXT NOT NULL,
    planted_at           TIMESTAMPTZ NOT NULL,
    expected_harvest_at  TIMESTAMPTZ,
    status               crop_status NOT NULL DEFAULT 'GROWING'
);

CREATE INDEX crops_zone_id_idx ON crops(zone_id);

-- +migrate Down
DROP TABLE IF EXISTS crops;
DROP TYPE IF EXISTS crop_status;
