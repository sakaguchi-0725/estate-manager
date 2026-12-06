-- +migrate Up
CREATE TABLE property_stations (
    property_id uuid NOT NULL REFERENCES properties (id),
    station_id bigint NOT NULL REFERENCES stations (id),
    walk_minutes integer NOT NULL CHECK (walk_minutes > 0),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (property_id, station_id)
);

CREATE INDEX property_stations_station_id_idx ON property_stations (station_id);

CREATE TRIGGER property_stations_set_updated_at
    BEFORE UPDATE ON property_stations
    FOR EACH ROW
    EXECUTE FUNCTION set_updated_at();

-- +migrate Down
DROP TABLE IF EXISTS property_stations;
