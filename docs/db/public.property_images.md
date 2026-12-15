# public.property_images

## Description

物件画像

## Columns

| Name          | Type                     | Default  | Nullable | Children | Parents                                   | Comment                                                                                                       |
| ------------- | ------------------------ | -------- | -------- | -------- | ----------------------------------------- | ------------------------------------------------------------------------------------------------------------- |
| id            | uuid                     | uuidv7() | false    |          |                                           | ID                                                                                                            |
| property_id   | uuid                     |          | false    |          | [public.properties](public.properties.md) | 物件ID                                                                                                        |
| storage_key   | text                     |          | false    |          |                                           | ストレージキー。S3 のキー。properties/{物件ID}/{ランダム}.jpg。画像を消したら行と S3 のオブジェクトを両方消す |
| display_order | integer                  |          | false    |          |                                           | 表示順。1が検索結果の画像になる                                                                               |
| created_at    | timestamp with time zone | now()    | false    |          |                                           | 作成日時                                                                                                      |
| updated_at    | timestamp with time zone | now()    | false    |          |                                           | 更新日時                                                                                                      |

## Constraints

| Name                                          | Type        | Definition                                          |
| --------------------------------------------- | ----------- | --------------------------------------------------- |
| property_images_created_at_not_null           | n           | NOT NULL created_at                                 |
| property_images_display_order_not_null        | n           | NOT NULL display_order                              |
| property_images_id_not_null                   | n           | NOT NULL id                                         |
| property_images_property_id_not_null          | n           | NOT NULL property_id                                |
| property_images_storage_key_not_null          | n           | NOT NULL storage_key                                |
| property_images_updated_at_not_null           | n           | NOT NULL updated_at                                 |
| property_images_property_id_fkey              | FOREIGN KEY | FOREIGN KEY (property_id) REFERENCES properties(id) |
| property_images_pkey                          | PRIMARY KEY | PRIMARY KEY (id)                                    |
| property_images_storage_key_key               | UNIQUE      | UNIQUE (storage_key)                                |
| property_images_property_id_display_order_key | UNIQUE      | UNIQUE (property_id, display_order)                 |

## Indexes

| Name                                          | Definition                                                                                                                           |
| --------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------ |
| property_images_pkey                          | CREATE UNIQUE INDEX property_images_pkey ON public.property_images USING btree (id)                                                  |
| property_images_storage_key_key               | CREATE UNIQUE INDEX property_images_storage_key_key ON public.property_images USING btree (storage_key)                              |
| property_images_property_id_display_order_key | CREATE UNIQUE INDEX property_images_property_id_display_order_key ON public.property_images USING btree (property_id, display_order) |

## Triggers

| Name                           | Definition                                                                                                                           |
| ------------------------------ | ------------------------------------------------------------------------------------------------------------------------------------ |
| property_images_set_updated_at | CREATE TRIGGER property_images_set_updated_at BEFORE UPDATE ON public.property_images FOR EACH ROW EXECUTE FUNCTION set_updated_at() |

## Relations

```mermaid
erDiagram

"public.property_images" }o--|| "public.properties" : "FOREIGN KEY (property_id) REFERENCES properties(id)"

"public.property_images" {
  uuid id "ID"
  uuid property_id FK "物件ID"
  text storage_key "ストレージキー。S3 のキー。properties/{物件ID}/{ランダム}.jpg。画像を消したら行と S3 のオブジェクトを両方消す"
  integer display_order "表示順。1が検索結果の画像になる"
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
```

---

> Generated by [tbls](https://github.com/k1LoW/tbls)
