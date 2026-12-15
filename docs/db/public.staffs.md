# public.staffs

## Description

店舗スタッフ。削除は物理削除し、Cognito のアカウントも消す（参照するテーブルがなく、履歴を残す要件もないため）

## Columns

| Name        | Type                     | Default  | Nullable | Children | Parents                           | Comment                                                              |
| ----------- | ------------------------ | -------- | -------- | -------- | --------------------------------- | -------------------------------------------------------------------- |
| id          | uuid                     | uuidv7() | false    |          |                                   | ID                                                                   |
| store_id    | uuid                     |          | false    |          | [public.stores](public.stores.md) | 店舗ID                                                               |
| cognito_sub | uuid                     |          | false    |          |                                   | Cognito ユーザーID                                                   |
| last_name   | text                     |          | false    |          |                                   | 姓                                                                   |
| first_name  | text                     |          | false    |          |                                   | 名                                                                   |
| email       | text                     |          | false    |          |                                   | メールアドレス。問い合わせ通知（F-09）の宛先。ログインの正は Cognito |
| role        | text                     |          | false    |          |                                   | 区分。manager が管理責任者                                           |
| created_at  | timestamp with time zone | now()    | false    |          |                                   | 作成日時                                                             |
| updated_at  | timestamp with time zone | now()    | false    |          |                                   | 更新日時                                                             |

## Constraints

| Name                        | Type        | Definition                                                     |
| --------------------------- | ----------- | -------------------------------------------------------------- |
| staffs_cognito_sub_not_null | n           | NOT NULL cognito_sub                                           |
| staffs_created_at_not_null  | n           | NOT NULL created_at                                            |
| staffs_email_not_null       | n           | NOT NULL email                                                 |
| staffs_first_name_not_null  | n           | NOT NULL first_name                                            |
| staffs_id_not_null          | n           | NOT NULL id                                                    |
| staffs_last_name_not_null   | n           | NOT NULL last_name                                             |
| staffs_role_check           | CHECK       | CHECK ((role = ANY (ARRAY['manager'::text, 'general'::text]))) |
| staffs_role_not_null        | n           | NOT NULL role                                                  |
| staffs_store_id_not_null    | n           | NOT NULL store_id                                              |
| staffs_updated_at_not_null  | n           | NOT NULL updated_at                                            |
| staffs_store_id_fkey        | FOREIGN KEY | FOREIGN KEY (store_id) REFERENCES stores(id)                   |
| staffs_pkey                 | PRIMARY KEY | PRIMARY KEY (id)                                               |
| staffs_cognito_sub_key      | UNIQUE      | UNIQUE (cognito_sub)                                           |
| staffs_email_key            | UNIQUE      | UNIQUE (email)                                                 |

## Indexes

| Name                        | Definition                                                                                                             | Comment                    |
| --------------------------- | ---------------------------------------------------------------------------------------------------------------------- | -------------------------- |
| staffs_pkey                 | CREATE UNIQUE INDEX staffs_pkey ON public.staffs USING btree (id)                                                      |                            |
| staffs_cognito_sub_key      | CREATE UNIQUE INDEX staffs_cognito_sub_key ON public.staffs USING btree (cognito_sub)                                  |                            |
| staffs_email_key            | CREATE UNIQUE INDEX staffs_email_key ON public.staffs USING btree (email)                                              |                            |
| staffs_store_id_manager_key | CREATE UNIQUE INDEX staffs_store_id_manager_key ON public.staffs USING btree (store_id) WHERE (role = 'manager'::text) | 管理責任者を1店舗1人に限る |

## Triggers

| Name                  | Definition                                                                                                         |
| --------------------- | ------------------------------------------------------------------------------------------------------------------ |
| staffs_set_updated_at | CREATE TRIGGER staffs_set_updated_at BEFORE UPDATE ON public.staffs FOR EACH ROW EXECUTE FUNCTION set_updated_at() |

## Relations

```mermaid
erDiagram

"public.staffs" }o--|| "public.stores" : "FOREIGN KEY (store_id) REFERENCES stores(id)"

"public.staffs" {
  uuid id "ID"
  uuid store_id FK "店舗ID"
  uuid cognito_sub "Cognito ユーザーID"
  text last_name "姓"
  text first_name "名"
  text email "メールアドレス。問い合わせ通知（F-09）の宛先。ログインの正は Cognito"
  text role "区分。manager が管理責任者"
  timestamp_with_time_zone created_at "作成日時"
  timestamp_with_time_zone updated_at "更新日時"
}
"public.stores" {
  uuid id "ID"
  text name "店舗名"
  text address "住所"
  smallint license_authority "免許権者。0 が国土交通大臣、1〜47 が都道府県知事（JIS X 0401 の都道府県コード）"
  smallint license_renewal_count "免許の更新回数"
  integer license_number "免許番号。同じ会社の複数店舗が同じ番号を持つため一意にしない"
  timestamp_with_time_zone created_at "作成日時"
  timestamp_with_time_zone updated_at "更新日時"
}
```

---

> Generated by [tbls](https://github.com/k1LoW/tbls)
