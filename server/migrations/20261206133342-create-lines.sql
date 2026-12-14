-- +migrate Up
CREATE TABLE lines (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name text NOT NULL UNIQUE,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TRIGGER lines_set_updated_at
    BEFORE UPDATE ON lines
    FOR EACH ROW
    EXECUTE FUNCTION set_updated_at();

COMMENT ON TABLE lines IS '路線';
COMMENT ON COLUMN lines.id IS 'ID。初期データで登録する。選択肢は id 順に並べる';
COMMENT ON COLUMN lines.name IS '路線名';
COMMENT ON COLUMN lines.created_at IS '作成日時';
COMMENT ON COLUMN lines.updated_at IS '更新日時';

-- +migrate Down
DROP TABLE IF EXISTS lines;
