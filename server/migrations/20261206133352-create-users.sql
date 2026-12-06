-- +migrate Up
CREATE TABLE users (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    cognito_sub uuid NOT NULL UNIQUE,
    last_name text NOT NULL,
    first_name text NOT NULL,
    email text NOT NULL UNIQUE,
    phone text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TRIGGER users_set_updated_at
    BEFORE UPDATE ON users
    FOR EACH ROW
    EXECUTE FUNCTION set_updated_at();

-- +migrate Down
DROP TABLE IF EXISTS users;
