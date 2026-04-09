-- +migrate Up
CREATE TYPE zone_type AS ENUM ('GROWING', 'NURSERY', 'PROPAGATION');

CREATE TABLE IF NOT EXISTS zones (
    id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    greenhouse_id  UUID NOT NULL REFERENCES greenhouses(id) ON DELETE CASCADE,
    name           TEXT NOT NULL,
    type           zone_type NOT NULL DEFAULT 'GROWING',
    created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX zones_greenhouse_id_idx ON zones(greenhouse_id);

-- +migrate Down
DROP TABLE IF EXISTS zones;
DROP TYPE IF EXISTS zone_type;
