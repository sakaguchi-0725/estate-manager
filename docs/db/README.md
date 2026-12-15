# estate-manager

## Tables

| Name                                                    | Columns | Comment                                                                                                                                                                | Type       |
| ------------------------------------------------------- | ------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------- |
| [public.lines](public.lines.md)                         | 4       | 路線                                                                                                                                                                   | BASE TABLE |
| [public.stations](public.stations.md)                   | 4       | 駅                                                                                                                                                                     | BASE TABLE |
| [public.line_stations](public.line_stations.md)         | 5       | 停車駅                                                                                                                                                                 | BASE TABLE |
| [public.stores](public.stores.md)                       | 8       | 店舗                                                                                                                                                                   | BASE TABLE |
| [public.staffs](public.staffs.md)                       | 9       | 店舗スタッフ。削除は物理削除し、Cognito のアカウントも消す（参照するテーブルがなく、履歴を残す要件もないため）                                                         | BASE TABLE |
| [public.properties](public.properties.md)               | 12      | 物件。賃料・間取りなどの検索条件にはインデックスを作らない（数百件なので全件走査でも検索1秒以内の性能要件を満たすため）                                                | BASE TABLE |
| [public.property_stations](public.property_stations.md) | 5       | 最寄り駅                                                                                                                                                               | BASE TABLE |
| [public.property_images](public.property_images.md)     | 6       | 物件画像                                                                                                                                                               | BASE TABLE |
| [public.admins](public.admins.md)                       | 5       | システム管理者                                                                                                                                                         | BASE TABLE |
| [public.applications](public.applications.md)           | 16      | 利用申請。status ごとの他の列は CHECK 制約で強制する（pending: 審査者ID・審査日時・却下理由・店舗IDが NULL / approved: 却下理由だけ NULL / rejected: 店舗IDだけ NULL） | BASE TABLE |
| [public.users](public.users.md)                         | 8       | ユーザー                                                                                                                                                               | BASE TABLE |
| [public.favorites](public.favorites.md)                 | 4       | お気に入り。解除したら行を物理削除する                                                                                                                                 | BASE TABLE |
| [public.inquiries](public.inquiries.md)                 | 10      | 問い合わせ。氏名・連絡先はユーザーの登録内容と別に送信時の値を持つ（ゲストも送れるため）                                                                               | BASE TABLE |

## Stored procedures and functions

| Name                  | ReturnType | Arguments | Type     |
| --------------------- | ---------- | --------- | -------- |
| public.set_updated_at | trigger    |           | FUNCTION |

## Relations

```mermaid
erDiagram

"public.line_stations" }o--|| "public.lines" : "FOREIGN KEY (line_id) REFERENCES lines(id)"
"public.line_stations" }o--|| "public.stations" : "FOREIGN KEY (station_id) REFERENCES stations(id)"
"public.staffs" }o--|| "public.stores" : "FOREIGN KEY (store_id) REFERENCES stores(id)"
"public.properties" }o--|| "public.stores" : "FOREIGN KEY (store_id) REFERENCES stores(id)"
"public.property_stations" }o--|| "public.stations" : "FOREIGN KEY (station_id) REFERENCES stations(id)"
"public.property_stations" }o--|| "public.properties" : "FOREIGN KEY (property_id) REFERENCES properties(id)"
"public.property_images" }o--|| "public.properties" : "FOREIGN KEY (property_id) REFERENCES properties(id)"
"public.applications" |o--o| "public.stores" : "FOREIGN KEY (store_id) REFERENCES stores(id)"
"public.applications" }o--o| "public.admins" : "FOREIGN KEY (reviewer_id) REFERENCES admins(id)"
"public.favorites" }o--|| "public.properties" : "FOREIGN KEY (property_id) REFERENCES properties(id)"
"public.favorites" }o--|| "public.users" : "FOREIGN KEY (user_id) REFERENCES users(id)"
"public.inquiries" }o--|| "public.properties" : "FOREIGN KEY (property_id) REFERENCES properties(id)"
"public.inquiries" }o--o| "public.users" : "FOREIGN KEY (user_id) REFERENCES users(id)"

"public.lines" {
  bigint id "ID。初期データで登録する。選択肢は id 順に並べる"
  text name "路線名"
  timestamp_with_time_zone created_at "作成日時"
  timestamp_with_time_zone updated_at "更新日時"
}
"public.stations" {
  bigint id "ID。初期データで登録する"
  text name "駅名。複数の路線に停車する駅（大阪梅田・十三など）も1行にする"
  timestamp_with_time_zone created_at "作成日時"
  timestamp_with_time_zone updated_at "更新日時"
}
"public.line_stations" {
  bigint line_id FK "路線ID"
  bigint station_id FK "駅ID"
  integer display_order "路線内の表示順"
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
"public.admins" {
  uuid id "ID。初期データで登録する"
  uuid cognito_sub "Cognito ユーザーID"
  text email "メールアドレス"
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
