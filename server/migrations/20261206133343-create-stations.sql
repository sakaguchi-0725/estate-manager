-- +migrate Up
CREATE TABLE stations (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name text NOT NULL UNIQUE,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TRIGGER stations_set_updated_at
    BEFORE UPDATE ON stations
    FOR EACH ROW
    EXECUTE FUNCTION set_updated_at();

COMMENT ON TABLE stations IS '駅';
COMMENT ON COLUMN stations.id IS 'ID。初期データで登録する';
COMMENT ON COLUMN stations.name IS '駅名。複数の路線に停車する駅（大阪梅田・十三など）も1行にする';
COMMENT ON COLUMN stations.created_at IS '作成日時';
COMMENT ON COLUMN stations.updated_at IS '更新日時';

-- +migrate Down
DROP TABLE IF EXISTS stations;
