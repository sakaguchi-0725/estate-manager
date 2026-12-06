-- +migrate Up
CREATE TABLE staffs (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    store_id uuid NOT NULL REFERENCES stores (id),
    cognito_sub uuid NOT NULL UNIQUE,
    last_name text NOT NULL,
    first_name text NOT NULL,
    email text NOT NULL UNIQUE,
    role text NOT NULL CHECK (role IN ('manager', 'general')),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX staffs_store_id_manager_key ON staffs (store_id) WHERE role = 'manager';

CREATE TRIGGER staffs_set_updated_at
    BEFORE UPDATE ON staffs
    FOR EACH ROW
    EXECUTE FUNCTION set_updated_at();

-- +migrate Down
DROP TABLE IF EXISTS staffs;
