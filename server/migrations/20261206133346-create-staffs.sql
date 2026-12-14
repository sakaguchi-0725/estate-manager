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

COMMENT ON TABLE staffs IS '店舗スタッフ。削除は物理削除し、Cognito のアカウントも消す（参照するテーブルがなく、履歴を残す要件もないため）';
COMMENT ON COLUMN staffs.id IS 'ID';
COMMENT ON COLUMN staffs.store_id IS '店舗ID';
COMMENT ON COLUMN staffs.cognito_sub IS 'Cognito ユーザーID';
COMMENT ON COLUMN staffs.last_name IS '姓';
COMMENT ON COLUMN staffs.first_name IS '名';
COMMENT ON COLUMN staffs.email IS 'メールアドレス。問い合わせ通知（F-09）の宛先。ログインの正は Cognito';
COMMENT ON COLUMN staffs.role IS '区分。manager が管理責任者';
COMMENT ON COLUMN staffs.created_at IS '作成日時';
COMMENT ON COLUMN staffs.updated_at IS '更新日時';
COMMENT ON INDEX staffs_store_id_manager_key IS '管理責任者を1店舗1人に限る';

-- +migrate Down
DROP TABLE IF EXISTS staffs;
