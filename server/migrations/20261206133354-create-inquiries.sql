-- +migrate Up
CREATE TABLE inquiries (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    property_id uuid NOT NULL REFERENCES properties (id),
    user_id uuid REFERENCES users (id),
    last_name text NOT NULL,
    first_name text NOT NULL,
    email text NOT NULL,
    phone text,
    body text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX inquiries_property_id_created_at_idx ON inquiries (property_id, created_at);

CREATE TRIGGER inquiries_set_updated_at
    BEFORE UPDATE ON inquiries
    FOR EACH ROW
    EXECUTE FUNCTION set_updated_at();

-- +migrate Down
DROP TABLE IF EXISTS inquiries;
