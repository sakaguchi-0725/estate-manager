-- +migrate Up
CREATE TABLE properties (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    store_id uuid NOT NULL REFERENCES stores (id),
    name text NOT NULL,
    address text NOT NULL,
    rent integer NOT NULL CHECK (rent >= 0),
    management_fee integer NOT NULL CHECK (management_fee >= 0),
    deposit integer NOT NULL CHECK (deposit >= 0),
    key_money integer NOT NULL CHECK (key_money >= 0),
    layout text NOT NULL CHECK (layout IN ('1R', '1K', '1DK', '1LDK', '2K', '2DK', '2LDK', '3LDK+')),
    published boolean NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX properties_store_id_idx ON properties (store_id);

CREATE TRIGGER properties_set_updated_at
    BEFORE UPDATE ON properties
    FOR EACH ROW
    EXECUTE FUNCTION set_updated_at();

COMMENT ON TABLE properties IS '物件。賃料・間取りなどの検索条件にはインデックスを作らない（数百件なので全件走査でも検索1秒以内の性能要件を満たすため）';
COMMENT ON COLUMN properties.id IS 'ID';
COMMENT ON COLUMN properties.store_id IS '店舗ID。取り扱い店舗';
COMMENT ON COLUMN properties.name IS '物件名';
COMMENT ON COLUMN properties.address IS '住所';
COMMENT ON COLUMN properties.rent IS '賃料';
COMMENT ON COLUMN properties.management_fee IS '管理費';
COMMENT ON COLUMN properties.deposit IS '敷金';
COMMENT ON COLUMN properties.key_money IS '礼金';
COMMENT ON COLUMN properties.layout IS '間取り。3LDK+ は3LDK以上';
COMMENT ON COLUMN properties.published IS '公開状態。掲載をやめるときは false にし、物件は削除しない（お気に入り・問い合わせが参照し続けるため）';
COMMENT ON COLUMN properties.created_at IS '作成日時';
COMMENT ON COLUMN properties.updated_at IS '更新日時';
COMMENT ON INDEX properties_store_id_idx IS '自店舗の物件一覧（SC-09）';

-- +migrate Down
DROP TABLE IF EXISTS properties;
