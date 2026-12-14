-- +migrate Up
CREATE TABLE line_stations (
    line_id bigint NOT NULL REFERENCES lines (id),
    station_id bigint NOT NULL REFERENCES stations (id),
    display_order integer NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (line_id, station_id),
    UNIQUE (line_id, display_order)
);

CREATE TRIGGER line_stations_set_updated_at
    BEFORE UPDATE ON line_stations
    FOR EACH ROW
    EXECUTE FUNCTION set_updated_at();

COMMENT ON TABLE line_stations IS '停車駅';
COMMENT ON COLUMN line_stations.line_id IS '路線ID';
COMMENT ON COLUMN line_stations.station_id IS '駅ID';
COMMENT ON COLUMN line_stations.display_order IS '路線内の表示順';
COMMENT ON COLUMN line_stations.created_at IS '作成日時';
COMMENT ON COLUMN line_stations.updated_at IS '更新日時';

-- +migrate Down
DROP TABLE IF EXISTS line_stations;
