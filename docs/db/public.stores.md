# public.stores

## Description

店舗

## Columns

| Name                  | Type                     | Default  | Nullable | Children                                                                                                                  | Parents | Comment                                                                         |
| --------------------- | ------------------------ | -------- | -------- | ------------------------------------------------------------------------------------------------------------------------- | ------- | ------------------------------------------------------------------------------- |
| id                    | uuid                     | uuidv7() | false    | [public.staffs](public.staffs.md) [public.properties](public.properties.md) [public.applications](public.applications.md) |         | ID                                                                              |
| name                  | text                     |          | false    |                                                                                                                           |         | 店舗名                                                                          |
| address               | text                     |          | false    |                                                                                                                           |         | 住所                                                                            |
| license_authority     | smallint                 |          | false    |                                                                                                                           |         | 免許権者。0 が国土交通大臣、1〜47 が都道府県知事（JIS X 0401 の都道府県コード） |
| license_renewal_count | smallint                 |          | false    |                                                                                                                           |         | 免許の更新回数                                                                  |
| license_number        | integer                  |          | false    |                                                                                                                           |         | 免許番号。同じ会社の複数店舗が同じ番号を持つため一意にしない                    |
| created_at            | timestamp with time zone | now()    | false    |                                                                                                                           |         | 作成日時                                                                        |
| updated_at            | timestamp with time zone | now()    | false    |                                                                                                                           |         | 更新日時                                                                        |

## Constraints

| Name                                  | Type        | Definition                                                       |
| ------------------------------------- | ----------- | ---------------------------------------------------------------- |
| stores_address_not_null               | n           | NOT NULL address                                                 |
| stores_created_at_not_null            | n           | NOT NULL created_at                                              |
| stores_id_not_null                    | n           | NOT NULL id                                                      |
| stores_license_authority_check        | CHECK       | CHECK (((license_authority >= 0) AND (license_authority <= 47))) |
| stores_license_authority_not_null     | n           | NOT NULL license_authority                                       |
| stores_license_number_not_null        | n           | NOT NULL license_number                                          |
| stores_license_renewal_count_check    | CHECK       | CHECK ((license_renewal_count >= 1))                             |
| stores_license_renewal_count_not_null | n           | NOT NULL license_renewal_count                                   |
| stores_name_not_null                  | n           | NOT NULL name                                                    |
| stores_updated_at_not_null            | n           | NOT NULL updated_at                                              |
| stores_pkey                           | PRIMARY KEY | PRIMARY KEY (id)                                                 |

## Indexes

| Name        | Definition                                                        |
| ----------- | ----------------------------------------------------------------- |
| stores_pkey | CREATE UNIQUE INDEX stores_pkey ON public.stores USING btree (id) |

## Triggers

| Name                  | Definition                                                                                                         |
| --------------------- | ------------------------------------------------------------------------------------------------------------------ |
| stores_set_updated_at | CREATE TRIGGER stores_set_updated_at BEFORE UPDATE ON public.stores FOR EACH ROW EXECUTE FUNCTION set_updated_at() |

## Relations

```mermaid
erDiagram

"public.staffs" }o--|| "public.stores" : "FOREIGN KEY (store_id) REFERENCES stores(id)"
"public.properties" }o--|| "public.stores" : "FOREIGN KEY (store_id) REFERENCES stores(id)"
"public.applications" |o--o| "public.stores" : "FOREIGN KEY (store_id) REFERENCES stores(id)"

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
```

---

> Generated by [tbls](https://github.com/k1LoW/tbls)
