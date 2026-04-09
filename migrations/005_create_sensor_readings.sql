-- +migrate Up
CREATE TABLE IF NOT EXISTS sensor_readings (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    zone_id         UUID NOT NULL REFERENCES zones(id) ON DELETE CASCADE,
    temperature     NUMERIC(5,2) NOT NULL,
    humidity        NUMERIC(5,2) NOT NULL,
    co2             NUMERIC(7,2) NOT NULL,
    light_intensity NUMERIC(8,2) NOT NULL,
    soil_moisture   NUMERIC(5,2) NOT NULL,
    recorded_at     TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX sensor_readings_zone_id_recorded_at_idx ON sensor_readings(zone_id, recorded_at DESC);

-- +migrate Down
DROP TABLE IF EXISTS sensor_readings;
