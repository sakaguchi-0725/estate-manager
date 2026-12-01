# システム構成

```plantuml
@startuml
left to right direction
actor ゲスト as guest
actor ユーザー as user
actor 店舗スタッフ as manager
actor システム管理者 as admin

rectangle "不動産管理システム" as system
database "DB" as db
storage "画像ストレージ" as images
cloud "外部認証サービス" as idp
cloud "メール送信サービス" as mail

guest --> system : 物件を検索・閲覧・問い合わせ
user --> system : お気に入りを保存
manager --> system : 物件を登録・管理
admin --> system : 利用申請を審査

system --> idp : 認証
system --> db
system --> images : 画像の保存・取得
system --> mail : 問い合わせ通知・却下通知
mail --> manager : 通知メール
idp --> manager : 仮パスワード
@enduml
```

| 要素 | 役割 | サービス |
|---|---|---|
| 不動産管理システム | 画面・API | 未選定（Vercel・Render など） |
| DB | 物件・問い合わせ・お気に入りなどのデータ | 未選定 |
| 画像ストレージ | 物件画像 | 未選定 |
| 外部認証サービス | ログイン・ユーザー登録・店舗スタッフの仮パスワード送信 | 未選定 |
| メール送信サービス | 問い合わせ通知・却下通知 | 未選定 |
