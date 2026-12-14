-- +migrate Up
CREATE TABLE stores (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    name text NOT NULL,
    address text NOT NULL,
    license_authority smallint NOT NULL CHECK (license_authority BETWEEN 0 AND 47),
    license_renewal_count smallint NOT NULL CHECK (license_renewal_count >= 1),
    license_number integer NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TRIGGER stores_set_updated_at
    BEFORE UPDATE ON stores
    FOR EACH ROW
    EXECUTE FUNCTION set_updated_at();

COMMENT ON TABLE stores IS '店舗';
COMMENT ON COLUMN stores.id IS 'ID';
COMMENT ON COLUMN stores.name IS '店舗名';
COMMENT ON COLUMN stores.address IS '住所';
COMMENT ON COLUMN stores.license_authority IS '免許権者。0 が国土交通大臣、1〜47 が都道府県知事（JIS X 0401 の都道府県コード）';
COMMENT ON COLUMN stores.license_renewal_count IS '免許の更新回数';
COMMENT ON COLUMN stores.license_number IS '免許番号。同じ会社の複数店舗が同じ番号を持つため一意にしない';
COMMENT ON COLUMN stores.created_at IS '作成日時';
COMMENT ON COLUMN stores.updated_at IS '更新日時';

-- +migrate Down
DROP TABLE IF EXISTS stores;
