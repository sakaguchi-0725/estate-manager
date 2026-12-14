-- +migrate Up
CREATE TABLE property_images (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    property_id uuid NOT NULL REFERENCES properties (id),
    storage_key text NOT NULL UNIQUE,
    display_order integer NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (property_id, display_order)
);

CREATE TRIGGER property_images_set_updated_at
    BEFORE UPDATE ON property_images
    FOR EACH ROW
    EXECUTE FUNCTION set_updated_at();

COMMENT ON TABLE property_images IS '物件画像';
COMMENT ON COLUMN property_images.id IS 'ID';
COMMENT ON COLUMN property_images.property_id IS '物件ID';
COMMENT ON COLUMN property_images.storage_key IS 'ストレージキー。S3 のキー。properties/{物件ID}/{ランダム}.jpg。画像を消したら行と S3 のオブジェクトを両方消す';
COMMENT ON COLUMN property_images.display_order IS '表示順。1が検索結果の画像になる';
COMMENT ON COLUMN property_images.created_at IS '作成日時';
COMMENT ON COLUMN property_images.updated_at IS '更新日時';

-- +migrate Down
DROP TABLE IF EXISTS property_images;
