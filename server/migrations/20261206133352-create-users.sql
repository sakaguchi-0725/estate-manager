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

COMMENT ON TABLE users IS 'ユーザー';
COMMENT ON COLUMN users.id IS 'ID';
COMMENT ON COLUMN users.cognito_sub IS 'Cognito ユーザーID';
COMMENT ON COLUMN users.last_name IS '姓';
COMMENT ON COLUMN users.first_name IS '名';
COMMENT ON COLUMN users.email IS 'メールアドレス';
COMMENT ON COLUMN users.phone IS '電話番号。氏名・電話番号の正は DB で、Cognito にはメールアドレスだけを持たせる';
COMMENT ON COLUMN users.created_at IS '作成日時';
COMMENT ON COLUMN users.updated_at IS '更新日時';

-- +migrate Down
DROP TABLE IF EXISTS users;
