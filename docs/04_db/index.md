# DB 設計

## ER 図

```plantuml
@startuml
hide circle
hide empty members
skinparam linetype ortho

entity lines {
  id : bigint
  --
  name : text
  created_at : timestamptz
  updated_at : timestamptz
}
entity stations {
  id : bigint
  --
  name : text
  created_at : timestamptz
  updated_at : timestamptz
}
entity line_stations {
  line_id : bigint <<FK>>
  station_id : bigint <<FK>>
  --
  display_order : integer
  created_at : timestamptz
  updated_at : timestamptz
}
entity properties {
  id : uuid
  --
  store_id : uuid <<FK>>
  name : text
  address : text
  rent : integer
  management_fee : integer
  deposit : integer
  key_money : integer
  layout : text
  published : boolean
  created_at : timestamptz
  updated_at : timestamptz
}
entity property_stations {
  property_id : uuid <<FK>>
  station_id : bigint <<FK>>
  --
  walk_minutes : integer
  created_at : timestamptz
  updated_at : timestamptz
}
entity property_images {
  id : uuid
  --
  property_id : uuid <<FK>>
  storage_key : text
  display_order : integer
  created_at : timestamptz
  updated_at : timestamptz
}
entity stores {
  id : uuid
  --
  name : text
  address : text
  license_authority : smallint
  license_renewal_count : smallint
  license_number : integer
  created_at : timestamptz
  updated_at : timestamptz
}
entity staffs {
  id : uuid
  --
  store_id : uuid <<FK>>
  cognito_sub : uuid
  last_name : text
  first_name : text
  email : text
  role : text
  created_at : timestamptz
  updated_at : timestamptz
}
entity applications {
  id : uuid
  --
  store_name : text
  address : text
  license_authority : smallint
  license_renewal_count : smallint
  license_number : integer
  manager_last_name : text
  manager_first_name : text
  manager_email : text
  status : text
  reviewer_id : uuid <<FK>>
  reviewed_at : timestamptz
  rejection_reason : text
  store_id : uuid <<FK>>
  created_at : timestamptz
  updated_at : timestamptz
}
entity admins {
  id : uuid
  --
  cognito_sub : uuid
  email : text
  created_at : timestamptz
  updated_at : timestamptz
}
entity users {
  id : uuid
  --
  cognito_sub : uuid
  last_name : text
  first_name : text
  email : text
  phone : text
  created_at : timestamptz
  updated_at : timestamptz
}
entity favorites {
  user_id : uuid <<FK>>
  property_id : uuid <<FK>>
  --
  created_at : timestamptz
  updated_at : timestamptz
}
entity inquiries {
  id : uuid
  --
  property_id : uuid <<FK>>
  user_id : uuid <<FK>>
  last_name : text
  first_name : text
  email : text
  phone : text
  body : text
  created_at : timestamptz
  updated_at : timestamptz
}

lines ||--|{ line_stations
stations ||--o{ line_stations
properties ||--|{ property_stations
stations ||--o{ property_stations
properties ||--o{ property_images
stores ||--o{ properties
stores ||--|{ staffs
applications |o--o| stores
admins |o--o{ applications
users ||--o{ favorites
properties ||--o{ favorites
properties ||--o{ inquiries
users |o--o{ inquiries
@enduml
```

## テーブル一覧

| テーブル | 内容 | 集約 |
|---|---|---|
| lines | 路線 | 路線 |
| line_stations | 停車駅 | 路線 |
| stations | 駅 | 駅 |
| properties | 物件 | 物件 |
| property_stations | 最寄り駅 | 物件 |
| property_images | 物件画像 | 物件 |
| stores | 店舗 | 店舗 |
| staffs | 店舗スタッフ | 店舗 |
| applications | 利用申請 | 利用申請 |
| admins | システム管理者 | システム管理者 |
| users | ユーザー | ユーザー |
| favorites | お気に入り | ユーザー |
| inquiries | 問い合わせ | 問い合わせ |

