# public.property_stations

## Description

最寄り駅

## Columns

| Name         | Type                     | Default | Nullable | Children | Parents                                   | Comment                                                                         |
| ------------ | ------------------------ | ------- | -------- | -------- | ----------------------------------------- | ------------------------------------------------------------------------------- |
| property_id  | uuid                     |         | false    |          | [public.properties](public.properties.md) | 物件ID。1物件あたり1〜3件。上限はテーブルの制約で表せないため、アプリで検証する |
| station_id   | bigint                   |         | false    |          | [public.stations](public.stations.md)     | 駅ID                                                                            |
| walk_minutes | integer                  |         | false    |          |                                           | 徒歩分数                                                                        |
| created_at   | timestamp with time zone | now()   | false    |          |                                           | 作成日時                                                                        |
| updated_at   | timestamp with time zone | now()   | false    |          |                                           | 更新日時                                                                        |

## Constraints

| Name                                    | Type        | Definition                                          |
| --------------------------------------- | ----------- | --------------------------------------------------- |
| property_stations_created_at_not_null   | n           | NOT NULL created_at                                 |
| property_stations_property_id_not_null  | n           | NOT NULL property_id                                |
| property_stations_station_id_not_null   | n           | NOT NULL station_id                                 |
| property_stations_updated_at_not_null   | n           | NOT NULL updated_at                                 |
| property_stations_walk_minutes_check    | CHECK       | CHECK ((walk_minutes > 0))                          |
| property_stations_walk_minutes_not_null | n           | NOT NULL walk_minutes                               |
| property_stations_station_id_fkey       | FOREIGN KEY | FOREIGN KEY (station_id) REFERENCES stations(id)    |
| property_stations_property_id_fkey      | FOREIGN KEY | FOREIGN KEY (property_id) REFERENCES properties(id) |
| property_stations_pkey                  | PRIMARY KEY | PRIMARY KEY (property_id, station_id)               |

## Indexes

| Name                             | Definition                                                                                                   | Comment                   |
| -------------------------------- | ------------------------------------------------------------------------------------------------------------ | ------------------------- |
| property_stations_pkey           | CREATE UNIQUE INDEX property_stations_pkey ON public.property_stations USING btree (property_id, station_id) |                           |
| property_stations_station_id_idx | CREATE INDEX property_stations_station_id_idx ON public.property_stations USING btree (station_id)           | 駅による物件検索（SC-01） |

## Triggers

| Name                             | Definition                                                                                                                               |
| -------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------- |
| property_stations_set_updated_at | CREATE TRIGGER property_stations_set_updated_at BEFORE UPDATE ON public.property_stations FOR EACH ROW EXECUTE FUNCTION set_updated_at() |

## Relations

```mermaid
erDiagram

"public.property_stations" }o--|| "public.properties" : "FOREIGN KEY (property_id) REFERENCES properties(id)"
"public.property_stations" }o--|| "public.stations" : "FOREIGN KEY (station_id) REFERENCES stations(id)"

"public.property_stations" {
  uuid property_id FK "物件ID。1物件あたり1〜3件。上限はテーブルの制約で表せないため、アプリで検証する"
  bigint station_id FK "駅ID"
  integer walk_minutes "徒歩分数"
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
"public.stations" {
  bigint id "ID。初期データで登録する"
  text name "駅名。複数の路線に停車する駅（大阪梅田・十三など）も1行にする"
  timestamp_with_time_zone created_at "作成日時"
  timestamp_with_time_zone updated_at "更新日時"
}
```

---

> Generated by [tbls](https://github.com/k1LoW/tbls)
