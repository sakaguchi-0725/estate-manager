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

COMMENT ON TABLE property_stations IS '最寄り駅';
COMMENT ON COLUMN property_stations.property_id IS '物件ID。1物件あたり1〜3件。上限はテーブルの制約で表せないため、アプリで検証する';
COMMENT ON COLUMN property_stations.station_id IS '駅ID';
COMMENT ON COLUMN property_stations.walk_minutes IS '徒歩分数';
COMMENT ON COLUMN property_stations.created_at IS '作成日時';
COMMENT ON COLUMN property_stations.updated_at IS '更新日時';
COMMENT ON INDEX property_stations_station_id_idx IS '駅による物件検索（SC-01）';

-- +migrate Down
DROP TABLE IF EXISTS property_stations;
