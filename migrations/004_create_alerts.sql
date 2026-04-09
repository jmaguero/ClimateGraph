-- +migrate Up
CREATE TYPE alert_type     AS ENUM ('TEMPERATURE', 'HUMIDITY', 'CO2', 'DISEASE', 'PEST');
CREATE TYPE alert_severity AS ENUM ('LOW', 'MEDIUM', 'HIGH', 'CRITICAL');

CREATE TABLE IF NOT EXISTS alerts (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    crop_id    UUID NOT NULL REFERENCES crops(id) ON DELETE CASCADE,
    type       alert_type NOT NULL,
    severity   alert_severity NOT NULL,
    message    TEXT NOT NULL,
    resolved   BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX alerts_crop_id_idx ON alerts(crop_id);

-- +migrate Down
DROP TABLE IF EXISTS alerts;
DROP TYPE IF EXISTS alert_type;
DROP TYPE IF EXISTS alert_severity;
