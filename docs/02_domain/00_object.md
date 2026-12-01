# オブジェクト図

## 路線ごとの駅の表示順

```plantuml
@startuml
left to right direction
skinparam roundCorner 15
skinparam defaultTextAlignment left
skinparam rectangle {
  BackgroundColor #F2F2F2
  BorderColor #555555
}

rectangle "(路線)\n路線名: 京都線" as r1
rectangle "(路線)\n路線名: 神戸線" as r2
rectangle "(停車駅)\n表示順: 1" as t1
rectangle "(停車駅)\n表示順: 2" as t2
rectangle "(停車駅)\n表示順: 1" as t3
rectangle "(停車駅)\n表示順: 2" as t4
rectangle "(停車駅)\n表示順: 3" as t5
rectangle "(駅)\n駅名: 大阪梅田" as s1
rectangle "(駅)\n駅名: 中津" as s2
rectangle "(駅)\n駅名: 十三" as s3

r1 *-- t1
r1 *-- t2
r2 *-- t3
r2 *-- t4
r2 *-- t5
t1 --> s1
t2 --> s3
t3 --> s1
t4 --> s2
t5 --> s3
@enduml
```

## 物件と最寄り駅

```plantuml
@startuml
left to right direction
skinparam roundCorner 15
skinparam defaultTextAlignment left
skinparam rectangle {
  BackgroundColor #F2F2F2
  BorderColor #555555
}

rectangle "(駅)\n駅名: 十三" as s1
rectangle "(駅)\n駅名: 神崎川" as s2
rectangle "(最寄り駅)\n徒歩分数: 5" as n1
rectangle "(最寄り駅)\n徒歩分数: 12" as n2
rectangle "(物件)\n物件名: 十三グリーンハイツ 201\n住所: 大阪市淀川区十三東1-1-1\n賃料: 8万円\n管理費: 5千円\n敷金: 8万円\n礼金: 8万円\n間取り: 1LDK\n公開状態: 公開" as p1
rectangle "(物件画像)\nストレージキー: properties/101/3f9a2c.jpg\n表示順: 1" as i1
rectangle "(物件画像)\nストレージキー: properties/101/b71e05.jpg\n表示順: 2" as i2
rectangle "(店舗)\n店舗名: みどり不動産 十三店\n住所: 大阪市淀川区十三本町1-2-3\n免許番号: 大阪府知事(2)第10001号" as c1

p1 *-- n1
p1 *-- n2
n1 --> s1
n2 --> s2
p1 *-- i1
p1 *-- i2
p1 --> c1
@enduml
```

## 店舗の管理責任者と一般スタッフ

```plantuml
@startuml
left to right direction
skinparam roundCorner 15
skinparam defaultTextAlignment left
skinparam rectangle {
  BackgroundColor #F2F2F2
  BorderColor #555555
}

rectangle "(店舗)\n店舗名: みどり不動産 十三店\n住所: 大阪市淀川区十三本町1-2-3\n免許番号: 大阪府知事(2)第10001号" as c1
rectangle "(店舗スタッフ)\n姓: 山田\n名: 太郎\nメールアドレス: yamada@example.com\n区分: 管理責任者" as m1
rectangle "(店舗スタッフ)\n姓: 鈴木\n名: 花子\nメールアドレス: suzuki@example.com\n区分: 一般" as m2

c1 *-- m1
c1 *-- m2
@enduml
```

## 利用申請の審査

```plantuml
@startuml
left to right direction
skinparam roundCorner 15
skinparam defaultTextAlignment left
skinparam rectangle {
  BackgroundColor #F2F2F2
  BorderColor #555555
}

rectangle "(システム管理者)\nメールアドレス: admin@example.com" as a1
rectangle "(利用申請)\n店舗名: みどり不動産 十三店\n住所: 大阪市淀川区十三本町1-2-3\n免許番号: 大阪府知事(2)第10001号\n管理責任者: 山田 太郎 yamada@example.com\n申請日: 2026-11-01\n審査状態: 承認\n審査日: 2026-11-03" as ap1
rectangle "(店舗)\n店舗名: みどり不動産 十三店\n住所: 大阪市淀川区十三本町1-2-3\n免許番号: 大阪府知事(2)第10001号" as c1
rectangle "(利用申請)\n店舗名: みどり不動産 梅田店\n住所: 大阪市北区芝田1-2-3\n免許番号: 大阪府知事(2)第10001号\n管理責任者: 田中 誠 tanaka@example.com\n申請日: 2026-11-15\n審査状態: 審査中" as ap5
rectangle "(利用申請)\n店舗名: あおば不動産 岡本店\n住所: 神戸市東灘区岡本2-3-4\n免許番号: 兵庫県知事(1)第20002号\n管理責任者: 高橋 健 takahashi@example.com\n申請日: 2026-11-10\n審査状態: 却下\n審査日: 2026-11-12\n却下理由: 宅建業の免許番号を確認できない" as ap2
rectangle "(利用申請)\n店舗名: あおば不動産 岡本店\n住所: 神戸市東灘区岡本2-3-4\n免許番号: 兵庫県知事(1)第20002号\n管理責任者: 高橋 健 takahashi@example.com\n申請日: 2026-11-20\n審査状態: 審査中" as ap4

ap1 --> c1
ap1 --> a1
ap2 --> a1
@enduml
```

## ログイン中のユーザーとゲストの問い合わせ

```plantuml
@startuml
left to right direction
skinparam roundCorner 15
skinparam defaultTextAlignment left
skinparam rectangle {
  BackgroundColor #F2F2F2
  BorderColor #555555
}

rectangle "(ユーザー)\n姓: 佐藤\n名: 一郎\nメールアドレス: sato@example.com\n電話番号: 080-1111-1111" as u1
rectangle "(問い合わせ)\n姓: 佐藤\n名: 一郎\nメールアドレス: sato@example.com\n電話番号: 080-1111-1111\n内容: 内覧したい\n送信日: 2026-11-25" as q1
rectangle "(問い合わせ)\n姓: 伊藤\n名: 美咲\nメールアドレス: ito@example.com\n電話番号: 090-0000-0000\n内容: 空室状況を知りたい\n送信日: 2026-11-28" as q2
rectangle "(物件)\n物件名: 十三グリーンハイツ 201\n住所: 大阪市淀川区十三東1-1-1\n賃料: 8万円\n管理費: 5千円\n敷金: 8万円\n礼金: 8万円\n間取り: 1LDK\n公開状態: 公開" as p1

q1 --> u1
q1 --> p1
q2 --> p1
@enduml
```

## 掲載終了した物件を含むお気に入り

```plantuml
@startuml
left to right direction
skinparam roundCorner 15
skinparam defaultTextAlignment left
skinparam rectangle {
  BackgroundColor #F2F2F2
  BorderColor #555555
}

rectangle "(ユーザー)\n姓: 佐藤\n名: 一郎\nメールアドレス: sato@example.com\n電話番号: 080-1111-1111" as u1
rectangle "(お気に入り)\n登録日: 2026-11-20" as f1
rectangle "(お気に入り)\n登録日: 2026-11-22" as f2
rectangle "(物件)\n物件名: 十三グリーンハイツ 201\n住所: 大阪市淀川区十三東1-1-1\n賃料: 8万円\n管理費: 5千円\n敷金: 8万円\n礼金: 8万円\n間取り: 1LDK\n公開状態: 公開" as p1
rectangle "(物件)\n物件名: 岡本テラス 102\n住所: 神戸市東灘区岡本1-1-1\n賃料: 10万円\n管理費: 8千円\n敷金: 10万円\n礼金: 0円\n間取り: 2LDK\n公開状態: 非公開" as p2

u1 *-- f1
u1 *-- f2
f1 --> p1
f2 --> p2
@enduml
```
