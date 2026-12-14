-- +migrate Up
CREATE TABLE favorites (
    user_id uuid NOT NULL REFERENCES users (id),
    property_id uuid NOT NULL REFERENCES properties (id),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, property_id)
);

CREATE INDEX favorites_user_id_created_at_idx ON favorites (user_id, created_at);

CREATE TRIGGER favorites_set_updated_at
    BEFORE UPDATE ON favorites
    FOR EACH ROW
    EXECUTE FUNCTION set_updated_at();

COMMENT ON TABLE favorites IS 'お気に入り。解除したら行を物理削除する';
COMMENT ON COLUMN favorites.user_id IS 'ユーザーID';
COMMENT ON COLUMN favorites.property_id IS '物件ID';
COMMENT ON COLUMN favorites.created_at IS '登録日時';
COMMENT ON COLUMN favorites.updated_at IS '更新日時';
COMMENT ON INDEX favorites_user_id_created_at_idx IS '登録が新しい順の一覧（SC-04）';

-- +migrate Down
DROP TABLE IF EXISTS favorites;
