# public.inquiries

## Description

問い合わせ。氏名・連絡先はユーザーの登録内容と別に送信時の値を持つ（ゲストも送れるため）

## Columns

| Name        | Type                     | Default  | Nullable | Children | Parents                                   | Comment                                |
| ----------- | ------------------------ | -------- | -------- | -------- | ----------------------------------------- | -------------------------------------- |
| id          | uuid                     | uuidv7() | false    |          |                                           | ID                                     |
| property_id | uuid                     |          | false    |          | [public.properties](public.properties.md) | 物件ID                                 |
| user_id     | uuid                     |          | true     |          | [public.users](public.users.md)           | ユーザーID。ログイン中に送ったユーザー |
| last_name   | text                     |          | false    |          |                                           | 姓                                     |
| first_name  | text                     |          | false    |          |                                           | 名                                     |
| email       | text                     |          | false    |          |                                           | メールアドレス                         |
| phone       | text                     |          | true     |          |                                           | 電話番号                               |
| body        | text                     |          | false    |          |                                           | 内容                                   |
| created_at  | timestamp with time zone | now()    | false    |          |                                           | 送信日時                               |
| updated_at  | timestamp with time zone | now()    | false    |          |                                           | 更新日時                               |

## Constraints

| Name                           | Type        | Definition                                          |
| ------------------------------ | ----------- | --------------------------------------------------- |
| inquiries_body_not_null        | n           | NOT NULL body                                       |
| inquiries_created_at_not_null  | n           | NOT NULL created_at                                 |
| inquiries_email_not_null       | n           | NOT NULL email                                      |
| inquiries_first_name_not_null  | n           | NOT NULL first_name                                 |
| inquiries_id_not_null          | n           | NOT NULL id                                         |
| inquiries_last_name_not_null   | n           | NOT NULL last_name                                  |
| inquiries_property_id_not_null | n           | NOT NULL property_id                                |
| inquiries_updated_at_not_null  | n           | NOT NULL updated_at                                 |
| inquiries_property_id_fkey     | FOREIGN KEY | FOREIGN KEY (property_id) REFERENCES properties(id) |
| inquiries_user_id_fkey         | FOREIGN KEY | FOREIGN KEY (user_id) REFERENCES users(id)          |
| inquiries_pkey                 | PRIMARY KEY | PRIMARY KEY (id)                                    |

## Indexes

| Name                                 | Definition                                                                                                  | Comment                                             |
| ------------------------------------ | ----------------------------------------------------------------------------------------------------------- | --------------------------------------------------- |
| inquiries_pkey                       | CREATE UNIQUE INDEX inquiries_pkey ON public.inquiries USING btree (id)                                     |                                                     |
| inquiries_property_id_created_at_idx | CREATE INDEX inquiries_property_id_created_at_idx ON public.inquiries USING btree (property_id, created_at) | 自店舗の物件への問い合わせを送信日順に一覧（SC-11） |

## Triggers

| Name                     | Definition                                                                                                               |
| ------------------------ | ------------------------------------------------------------------------------------------------------------------------ |
| inquiries_set_updated_at | CREATE TRIGGER inquiries_set_updated_at BEFORE UPDATE ON public.inquiries FOR EACH ROW EXECUTE FUNCTION set_updated_at() |

## Relations

```mermaid
erDiagram

"public.inquiries" }o--|| "public.properties" : "FOREIGN KEY (property_id) REFERENCES properties(id)"
"public.inquiries" }o--o| "public.users" : "FOREIGN KEY (user_id) REFERENCES users(id)"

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
"public.properties" {
  uuid id "ID"
  uuid store_id FK "店舗ID。取り扱い店舗"
  text name "物件名"
  text address "住所"
  integer rent "賃料"
  integer management_fee "管理費"
  integer deposit "敷金"
  integer key_money "礼金"
  text layout "間取り。3LDK+ は3LDK以上"
  boolean published "公開状態。掲載をやめるときは false にし、物件は削除しない（お気に入り・問い合わせが参照し続けるため）"
  timestamp_with_time_zone created_at "作成日時"
  timestamp_with_time_zone updated_at "更新日時"
}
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
```

---

> Generated by [tbls](https://github.com/k1LoW/tbls)
