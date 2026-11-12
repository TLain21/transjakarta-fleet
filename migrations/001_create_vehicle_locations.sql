CREATE TABLE IF NOT EXISTS vehicle_locations (
    id          SERIAL PRIMARY KEY,
    vehicle_id  VARCHAR(20)      NOT NULL,
    latitude    DOUBLE PRECISION NOT NULL,
    longitude   DOUBLE PRECISION NOT NULL,
    timestamp   TIMESTAMPTZ      NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_vehicle_locations_vehicle_id
    ON vehicle_locations (vehicle_id);

CREATE INDEX IF NOT EXISTS idx_vehicle_locations_timestamp
    ON vehicle_locations (timestamp);

CREATE INDEX IF NOT EXISTS idx_vehicle_locations_vehicle_ts
    ON vehicle_locations (vehicle_id, timestamp DESC);
