# public.applications

## Description

利用申請。status ごとの他の列は CHECK 制約で強制する（pending: 審査者ID・審査日時・却下理由・店舗IDが NULL / approved: 却下理由だけ NULL / rejected: 店舗IDだけ NULL）

## Columns

| Name                  | Type                     | Default  | Nullable | Children | Parents                           | Comment                                                                      |
| --------------------- | ------------------------ | -------- | -------- | -------- | --------------------------------- | ---------------------------------------------------------------------------- |
| id                    | uuid                     | uuidv7() | false    |          |                                   | ID                                                                           |
| store_name            | text                     |          | false    |          |                                   | 店舗名                                                                       |
| address               | text                     |          | false    |          |                                   | 住所                                                                         |
| license_authority     | smallint                 |          | false    |          |                                   | 免許権者                                                                     |
| license_renewal_count | smallint                 |          | false    |          |                                   | 免許の更新回数                                                               |
| license_number        | integer                  |          | false    |          |                                   | 免許番号                                                                     |
| manager_last_name     | text                     |          | false    |          |                                   | 管理責任者の姓                                                               |
| manager_first_name    | text                     |          | false    |          |                                   | 管理責任者の名                                                               |
| manager_email         | text                     |          | false    |          |                                   | 管理責任者のメールアドレス                                                   |
| status                | text                     |          | false    |          |                                   | 審査状態                                                                     |
| reviewer_id           | uuid                     |          | true     |          | [public.admins](public.admins.md) | 審査者ID。審査したシステム管理者                                             |
| reviewed_at           | timestamp with time zone |          | true     |          |                                   | 審査日時                                                                     |
| rejection_reason      | text                     |          | true     |          |                                   | 却下理由                                                                     |
| store_id              | uuid                     |          | true     |          | [public.stores](public.stores.md) | 店舗ID。承認で作成した店舗。承認後に店舗の情報が変わっても申請は書き換えない |
| created_at            | timestamp with time zone | now()    | false    |          |                                   | 申請日時                                                                     |
| updated_at            | timestamp with time zone | now()    | false    |          |                                   | 更新日時                                                                     |

## Constraints

| Name                                        | Type        | Definition                                                                                                                                                                                                                                                                                                                                                                                                                                                     |
| ------------------------------------------- | ----------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| applications_address_not_null               | n           | NOT NULL address                                                                                                                                                                                                                                                                                                                                                                                                                                               |
| applications_check                          | CHECK       | CHECK ((((status = 'pending'::text) AND (reviewer_id IS NULL) AND (reviewed_at IS NULL) AND (rejection_reason IS NULL) AND (store_id IS NULL)) OR ((status = 'approved'::text) AND (reviewer_id IS NOT NULL) AND (reviewed_at IS NOT NULL) AND (rejection_reason IS NULL) AND (store_id IS NOT NULL)) OR ((status = 'rejected'::text) AND (reviewer_id IS NOT NULL) AND (reviewed_at IS NOT NULL) AND (rejection_reason IS NOT NULL) AND (store_id IS NULL)))) |
| applications_created_at_not_null            | n           | NOT NULL created_at                                                                                                                                                                                                                                                                                                                                                                                                                                            |
| applications_id_not_null                    | n           | NOT NULL id                                                                                                                                                                                                                                                                                                                                                                                                                                                    |
| applications_license_authority_check        | CHECK       | CHECK (((license_authority >= 0) AND (license_authority <= 47)))                                                                                                                                                                                                                                                                                                                                                                                               |
| applications_license_authority_not_null     | n           | NOT NULL license_authority                                                                                                                                                                                                                                                                                                                                                                                                                                     |
| applications_license_number_not_null        | n           | NOT NULL license_number                                                                                                                                                                                                                                                                                                                                                                                                                                        |
| applications_license_renewal_count_check    | CHECK       | CHECK ((license_renewal_count >= 1))                                                                                                                                                                                                                                                                                                                                                                                                                           |
| applications_license_renewal_count_not_null | n           | NOT NULL license_renewal_count                                                                                                                                                                                                                                                                                                                                                                                                                                 |
| applications_manager_email_not_null         | n           | NOT NULL manager_email                                                                                                                                                                                                                                                                                                                                                                                                                                         |
| applications_manager_first_name_not_null    | n           | NOT NULL manager_first_name                                                                                                                                                                                                                                                                                                                                                                                                                                    |
| applications_manager_last_name_not_null     | n           | NOT NULL manager_last_name                                                                                                                                                                                                                                                                                                                                                                                                                                     |
| applications_status_check                   | CHECK       | CHECK ((status = ANY (ARRAY['pending'::text, 'approved'::text, 'rejected'::text])))                                                                                                                                                                                                                                                                                                                                                                            |
| applications_status_not_null                | n           | NOT NULL status                                                                                                                                                                                                                                                                                                                                                                                                                                                |
| applications_store_name_not_null            | n           | NOT NULL store_name                                                                                                                                                                                                                                                                                                                                                                                                                                            |
| applications_updated_at_not_null            | n           | NOT NULL updated_at                                                                                                                                                                                                                                                                                                                                                                                                                                            |
| applications_store_id_fkey                  | FOREIGN KEY | FOREIGN KEY (store_id) REFERENCES stores(id)                                                                                                                                                                                                                                                                                                                                                                                                                   |
| applications_reviewer_id_fkey               | FOREIGN KEY | FOREIGN KEY (reviewer_id) REFERENCES admins(id)                                                                                                                                                                                                                                                                                                                                                                                                                |
| applications_pkey                           | PRIMARY KEY | PRIMARY KEY (id)                                                                                                                                                                                                                                                                                                                                                                                                                                               |
| applications_store_id_key                   | UNIQUE      | UNIQUE (store_id)                                                                                                                                                                                                                                                                                                                                                                                                                                              |

## Indexes

| Name                               | Definition                                                                                                   | Comment                                                                                                |
| ---------------------------------- | ------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------ |
| applications_pkey                  | CREATE UNIQUE INDEX applications_pkey ON public.applications USING btree (id)                                |                                                                                                        |
| applications_store_id_key          | CREATE UNIQUE INDEX applications_store_id_key ON public.applications USING btree (store_id)                  |                                                                                                        |
| applications_status_created_at_idx | CREATE INDEX applications_status_created_at_idx ON public.applications USING btree (status, created_at)      | 審査状態での絞り込みと申請日順の一覧（SC-14）                                                          |
| applications_license_idx           | CREATE INDEX applications_license_idx ON public.applications USING btree (license_authority, license_number) | 同じ免許番号の過去の申請（SC-15）。更新回数は含めない（免許は5年ごとの更新で更新回数だけが増えるため） |

## Triggers

| Name                        | Definition                                                                                                                     |
| --------------------------- | ------------------------------------------------------------------------------------------------------------------------------ |
| applications_set_updated_at | CREATE TRIGGER applications_set_updated_at BEFORE UPDATE ON public.applications FOR EACH ROW EXECUTE FUNCTION set_updated_at() |

## Relations

```mermaid
erDiagram

"public.applications" }o--o| "public.admins" : "FOREIGN KEY (reviewer_id) REFERENCES admins(id)"
"public.applications" |o--o| "public.stores" : "FOREIGN KEY (store_id) REFERENCES stores(id)"

"public.applications" {
  uuid id "ID"
  text store_name "店舗名"
  text address "住所"
  smallint license_authority "免許権者"
  smallint license_renewal_count "免許の更新回数"
  integer license_number "免許番号"
  text manager_last_name "管理責任者の姓"
  text manager_first_name "管理責任者の名"
  text manager_email "管理責任者のメールアドレス"
  text status "審査状態"
  uuid reviewer_id FK "審査者ID。審査したシステム管理者"
  timestamp_with_time_zone reviewed_at "審査日時"
  text rejection_reason "却下理由"
  uuid store_id FK "店舗ID。承認で作成した店舗。承認後に店舗の情報が変わっても申請は書き換えない"
  timestamp_with_time_zone created_at "申請日時"
  timestamp_with_time_zone updated_at "更新日時"
}
"public.admins" {
  uuid id "ID。初期データで登録する"
  uuid cognito_sub "Cognito ユーザーID"
  text email "メールアドレス"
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
