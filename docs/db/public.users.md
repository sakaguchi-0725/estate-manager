# public.users

## Description

ユーザー

## Columns

| Name        | Type                     | Default  | Nullable | Children                                                                        | Parents | Comment                                                                        |
| ----------- | ------------------------ | -------- | -------- | ------------------------------------------------------------------------------- | ------- | ------------------------------------------------------------------------------ |
| id          | uuid                     | uuidv7() | false    | [public.favorites](public.favorites.md) [public.inquiries](public.inquiries.md) |         | ID                                                                             |
| cognito_sub | uuid                     |          | false    |                                                                                 |         | Cognito ユーザーID                                                             |
| last_name   | text                     |          | false    |                                                                                 |         | 姓                                                                             |
| first_name  | text                     |          | false    |                                                                                 |         | 名                                                                             |
| email       | text                     |          | false    |                                                                                 |         | メールアドレス                                                                 |
| phone       | text                     |          | false    |                                                                                 |         | 電話番号。氏名・電話番号の正は DB で、Cognito にはメールアドレスだけを持たせる |
| created_at  | timestamp with time zone | now()    | false    |                                                                                 |         | 作成日時                                                                       |
| updated_at  | timestamp with time zone | now()    | false    |                                                                                 |         | 更新日時                                                                       |

## Constraints

| Name                       | Type        | Definition           |
| -------------------------- | ----------- | -------------------- |
| users_cognito_sub_not_null | n           | NOT NULL cognito_sub |
| users_created_at_not_null  | n           | NOT NULL created_at  |
| users_email_not_null       | n           | NOT NULL email       |
| users_first_name_not_null  | n           | NOT NULL first_name  |
| users_id_not_null          | n           | NOT NULL id          |
| users_last_name_not_null   | n           | NOT NULL last_name   |
| users_phone_not_null       | n           | NOT NULL phone       |
| users_updated_at_not_null  | n           | NOT NULL updated_at  |
| users_pkey                 | PRIMARY KEY | PRIMARY KEY (id)     |
| users_cognito_sub_key      | UNIQUE      | UNIQUE (cognito_sub) |
| users_email_key            | UNIQUE      | UNIQUE (email)       |

## Indexes

| Name                  | Definition                                                                          |
| --------------------- | ----------------------------------------------------------------------------------- |
| users_pkey            | CREATE UNIQUE INDEX users_pkey ON public.users USING btree (id)                     |
| users_cognito_sub_key | CREATE UNIQUE INDEX users_cognito_sub_key ON public.users USING btree (cognito_sub) |
| users_email_key       | CREATE UNIQUE INDEX users_email_key ON public.users USING btree (email)             |

## Triggers

| Name                 | Definition                                                                                                       |
| -------------------- | ---------------------------------------------------------------------------------------------------------------- |
| users_set_updated_at | CREATE TRIGGER users_set_updated_at BEFORE UPDATE ON public.users FOR EACH ROW EXECUTE FUNCTION set_updated_at() |

## Relations

```mermaid
erDiagram

"public.favorites" }o--|| "public.users" : "FOREIGN KEY (user_id) REFERENCES users(id)"
"public.inquiries" }o--o| "public.users" : "FOREIGN KEY (user_id) REFERENCES users(id)"

"public.users" {
  uuid id "ID"
  uuid cognito_sub "Cognito ユーザーID"
  text last_name "姓"
  text first_name "名"
  text email "メールアドレス"
  text phone "電話番号。氏名・電話番号の正は DB で、Cognito にはメールアドレスだけを持たせる"
  timestamp_with_time_zone created_at "作成日時"
  timestamp_with_time_zone updated_at "更新日時"
}
"public.favorites" {
  uuid user_id FK "ユーザーID"
  uuid property_id FK "物件ID"
  timestamp_with_time_zone created_at "登録日時"
  timestamp_with_time_zone updated_at "更新日時"
}
"public.inquiries" {
  uuid id "ID"
  uuid property_id FK "物件ID"
  uuid user_id FK "ユーザーID。ログイン中に送ったユーザー"
  text last_name "姓"
  text first_name "名"
  text email "メールアドレス"
  text phone "電話番号"
  text body "内容"
  timestamp_with_time_zone created_at "送信日時"
  timestamp_with_time_zone updated_at "更新日時"
}
```

---

> Generated by [tbls](https://github.com/k1LoW/tbls)
