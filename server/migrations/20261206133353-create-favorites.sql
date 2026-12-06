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

-- +migrate Down
DROP TABLE IF EXISTS favorites;
