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

-- +migrate Down
DROP TABLE IF EXISTS properties;
