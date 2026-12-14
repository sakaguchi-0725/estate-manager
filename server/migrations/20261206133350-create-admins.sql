-- +migrate Up
CREATE TABLE admins (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    cognito_sub uuid NOT NULL UNIQUE,
    email text NOT NULL UNIQUE,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TRIGGER admins_set_updated_at
    BEFORE UPDATE ON admins
    FOR EACH ROW
    EXECUTE FUNCTION set_updated_at();

COMMENT ON TABLE admins IS 'システム管理者';
COMMENT ON COLUMN admins.id IS 'ID。初期データで登録する';
COMMENT ON COLUMN admins.cognito_sub IS 'Cognito ユーザーID';
COMMENT ON COLUMN admins.email IS 'メールアドレス';
COMMENT ON COLUMN admins.created_at IS '作成日時';
COMMENT ON COLUMN admins.updated_at IS '更新日時';

-- +migrate Down
DROP TABLE IF EXISTS admins;
