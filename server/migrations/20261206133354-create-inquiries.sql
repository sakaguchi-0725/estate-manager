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

COMMENT ON TABLE inquiries IS '問い合わせ。氏名・連絡先はユーザーの登録内容と別に送信時の値を持つ（ゲストも送れるため）';
COMMENT ON COLUMN inquiries.id IS 'ID';
COMMENT ON COLUMN inquiries.property_id IS '物件ID';
COMMENT ON COLUMN inquiries.user_id IS 'ユーザーID。ログイン中に送ったユーザー';
COMMENT ON COLUMN inquiries.last_name IS '姓';
COMMENT ON COLUMN inquiries.first_name IS '名';
COMMENT ON COLUMN inquiries.email IS 'メールアドレス';
COMMENT ON COLUMN inquiries.phone IS '電話番号';
COMMENT ON COLUMN inquiries.body IS '内容';
COMMENT ON COLUMN inquiries.created_at IS '送信日時';
COMMENT ON COLUMN inquiries.updated_at IS '更新日時';
COMMENT ON INDEX inquiries_property_id_created_at_idx IS '自店舗の物件への問い合わせを送信日順に一覧（SC-11）';

-- +migrate Down
DROP TABLE IF EXISTS inquiries;
