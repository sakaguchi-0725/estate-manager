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

-- +migrate Down
DROP TABLE IF EXISTS stores;
