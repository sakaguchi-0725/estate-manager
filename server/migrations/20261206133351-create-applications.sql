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

COMMENT ON TABLE applications IS '利用申請。status ごとの他の列は CHECK 制約で強制する（pending: 審査者ID・審査日時・却下理由・店舗IDが NULL / approved: 却下理由だけ NULL / rejected: 店舗IDだけ NULL）';
COMMENT ON COLUMN applications.id IS 'ID';
COMMENT ON COLUMN applications.store_name IS '店舗名';
COMMENT ON COLUMN applications.address IS '住所';
COMMENT ON COLUMN applications.license_authority IS '免許権者';
COMMENT ON COLUMN applications.license_renewal_count IS '免許の更新回数';
COMMENT ON COLUMN applications.license_number IS '免許番号';
COMMENT ON COLUMN applications.manager_last_name IS '管理責任者の姓';
COMMENT ON COLUMN applications.manager_first_name IS '管理責任者の名';
COMMENT ON COLUMN applications.manager_email IS '管理責任者のメールアドレス';
COMMENT ON COLUMN applications.status IS '審査状態';
COMMENT ON COLUMN applications.reviewer_id IS '審査者ID。審査したシステム管理者';
COMMENT ON COLUMN applications.reviewed_at IS '審査日時';
COMMENT ON COLUMN applications.rejection_reason IS '却下理由';
COMMENT ON COLUMN applications.store_id IS '店舗ID。承認で作成した店舗。承認後に店舗の情報が変わっても申請は書き換えない';
COMMENT ON COLUMN applications.created_at IS '申請日時';
COMMENT ON COLUMN applications.updated_at IS '更新日時';
COMMENT ON INDEX applications_status_created_at_idx IS '審査状態での絞り込みと申請日順の一覧（SC-14）';
COMMENT ON INDEX applications_license_idx IS '同じ免許番号の過去の申請（SC-15）。更新回数は含めない（免許は5年ごとの更新で更新回数だけが増えるため）';

-- +migrate Down
DROP TABLE IF EXISTS applications;
