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

-- +migrate Down
DROP TABLE IF EXISTS property_images;
