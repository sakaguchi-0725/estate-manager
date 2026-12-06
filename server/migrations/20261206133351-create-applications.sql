-- +migrate Up
CREATE TABLE applications (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    store_name text NOT NULL,
    address text NOT NULL,
    license_authority smallint NOT NULL CHECK (license_authority BETWEEN 0 AND 47),
    license_renewal_count smallint NOT NULL CHECK (license_renewal_count >= 1),
    license_number integer NOT NULL,
    manager_last_name text NOT NULL,
    manager_first_name text NOT NULL,
    manager_email text NOT NULL,
    status text NOT NULL CHECK (status IN ('pending', 'approved', 'rejected')),
    reviewer_id uuid REFERENCES admins (id),
    reviewed_at timestamptz,
    rejection_reason text,
    store_id uuid UNIQUE REFERENCES stores (id),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CHECK (
        (status = 'pending'
            AND reviewer_id IS NULL AND reviewed_at IS NULL
            AND rejection_reason IS NULL AND store_id IS NULL)
        OR (status = 'approved'
            AND reviewer_id IS NOT NULL AND reviewed_at IS NOT NULL
            AND rejection_reason IS NULL AND store_id IS NOT NULL)
        OR (status = 'rejected'
            AND reviewer_id IS NOT NULL AND reviewed_at IS NOT NULL
            AND rejection_reason IS NOT NULL AND store_id IS NULL)
    )
);

CREATE INDEX applications_status_created_at_idx ON applications (status, created_at);
CREATE INDEX applications_license_idx ON applications (license_authority, license_number);

CREATE TRIGGER applications_set_updated_at
    BEFORE UPDATE ON applications
    FOR EACH ROW
    EXECUTE FUNCTION set_updated_at();

-- +migrate Down
DROP TABLE IF EXISTS applications;
