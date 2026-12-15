# public.properties

## Description

物件。賃料・間取りなどの検索条件にはインデックスを作らない（数百件なので全件走査でも検索1秒以内の性能要件を満たすため）

## Columns

| Name           | Type                     | Default  | Nullable | Children                                                                                                                                                                                    | Parents                           | Comment                                                                                               |
| -------------- | ------------------------ | -------- | -------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------- | ----------------------------------------------------------------------------------------------------- |
| id             | uuid                     | uuidv7() | false    | [public.property_stations](public.property_stations.md) [public.property_images](public.property_images.md) [public.favorites](public.favorites.md) [public.inquiries](public.inquiries.md) |                                   | ID                                                                                                    |
| store_id       | uuid                     |          | false    |                                                                                                                                                                                             | [public.stores](public.stores.md) | 店舗ID。取り扱い店舗                                                                                  |
| name           | text                     |          | false    |                                                                                                                                                                                             |                                   | 物件名                                                                                                |
| address        | text                     |          | false    |                                                                                                                                                                                             |                                   | 住所                                                                                                  |
| rent           | integer                  |          | false    |                                                                                                                                                                                             |                                   | 賃料                                                                                                  |
| management_fee | integer                  |          | false    |                                                                                                                                                                                             |                                   | 管理費                                                                                                |
| deposit        | integer                  |          | false    |                                                                                                                                                                                             |                                   | 敷金                                                                                                  |
| key_money      | integer                  |          | false    |                                                                                                                                                                                             |                                   | 礼金                                                                                                  |
| layout         | text                     |          | false    |                                                                                                                                                                                             |                                   | 間取り。3LDK+ は3LDK以上                                                                              |
| published      | boolean                  |          | false    |                                                                                                                                                                                             |                                   | 公開状態。掲載をやめるときは false にし、物件は削除しない（お気に入り・問い合わせが参照し続けるため） |
| created_at     | timestamp with time zone | now()    | false    |                                                                                                                                                                                             |                                   | 作成日時                                                                                              |
| updated_at     | timestamp with time zone | now()    | false    |                                                                                                                                                                                             |                                   | 更新日時                                                                                              |

## Constraints

| Name                               | Type        | Definition                                                                                                                              |
| ---------------------------------- | ----------- | --------------------------------------------------------------------------------------------------------------------------------------- |
| properties_address_not_null        | n           | NOT NULL address                                                                                                                        |
| properties_created_at_not_null     | n           | NOT NULL created_at                                                                                                                     |
| properties_deposit_check           | CHECK       | CHECK ((deposit >= 0))                                                                                                                  |
| properties_deposit_not_null        | n           | NOT NULL deposit                                                                                                                        |
| properties_id_not_null             | n           | NOT NULL id                                                                                                                             |
| properties_key_money_check         | CHECK       | CHECK ((key_money >= 0))                                                                                                                |
| properties_key_money_not_null      | n           | NOT NULL key_money                                                                                                                      |
| properties_layout_check            | CHECK       | CHECK ((layout = ANY (ARRAY['1R'::text, '1K'::text, '1DK'::text, '1LDK'::text, '2K'::text, '2DK'::text, '2LDK'::text, '3LDK+'::text]))) |
| properties_layout_not_null         | n           | NOT NULL layout                                                                                                                         |
| properties_management_fee_check    | CHECK       | CHECK ((management_fee >= 0))                                                                                                           |
| properties_management_fee_not_null | n           | NOT NULL management_fee                                                                                                                 |
| properties_name_not_null           | n           | NOT NULL name                                                                                                                           |
| properties_published_not_null      | n           | NOT NULL published                                                                                                                      |
| properties_rent_check              | CHECK       | CHECK ((rent >= 0))                                                                                                                     |
| properties_rent_not_null           | n           | NOT NULL rent                                                                                                                           |
| properties_store_id_not_null       | n           | NOT NULL store_id                                                                                                                       |
| properties_updated_at_not_null     | n           | NOT NULL updated_at                                                                                                                     |
| properties_store_id_fkey           | FOREIGN KEY | FOREIGN KEY (store_id) REFERENCES stores(id)                                                                                            |
| properties_pkey                    | PRIMARY KEY | PRIMARY KEY (id)                                                                                                                        |

## Indexes

| Name                    | Definition                                                                       | Comment                   |
| ----------------------- | -------------------------------------------------------------------------------- | ------------------------- |
| properties_pkey         | CREATE UNIQUE INDEX properties_pkey ON public.properties USING btree (id)        |                           |
| properties_store_id_idx | CREATE INDEX properties_store_id_idx ON public.properties USING btree (store_id) | 自店舗の物件一覧（SC-09） |

## Triggers

| Name                      | Definition                                                                                                                 |
| ------------------------- | -------------------------------------------------------------------------------------------------------------------------- |
| properties_set_updated_at | CREATE TRIGGER properties_set_updated_at BEFORE UPDATE ON public.properties FOR EACH ROW EXECUTE FUNCTION set_updated_at() |

## Relations

```mermaid
erDiagram

"public.property_stations" }o--|| "public.properties" : "FOREIGN KEY (property_id) REFERENCES properties(id)"
"public.property_images" }o--|| "public.properties" : "FOREIGN KEY (property_id) REFERENCES properties(id)"
"public.favorites" }o--|| "public.properties" : "FOREIGN KEY (property_id) REFERENCES properties(id)"
"public.inquiries" }o--|| "public.properties" : "FOREIGN KEY (property_id) REFERENCES properties(id)"
"public.properties" }o--|| "public.stores" : "FOREIGN KEY (store_id) REFERENCES stores(id)"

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
"public.property_stations" {
  uuid property_id FK "物件ID。1物件あたり1〜3件。上限はテーブルの制約で表せないため、アプリで検証する"
  bigint station_id FK "駅ID"
  integer walk_minutes "徒歩分数"
  timestamp_with_time_zone created_at "作成日時"
  timestamp_with_time_zone updated_at "更新日時"
}
"public.property_images" {
  uuid id "ID"
  uuid property_id FK "物件ID"
  text storage_key "ストレージキー。S3 のキー。properties/{物件ID}/{ランダム}.jpg。画像を消したら行と S3 のオブジェクトを両方消す"
  integer display_order "表示順。1が検索結果の画像になる"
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
