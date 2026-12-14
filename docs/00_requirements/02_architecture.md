# システム構成

```plantuml
@startuml
left to right direction
actor ゲスト as guest
actor ユーザー as user
actor 店舗スタッフ as manager
actor システム管理者 as admin

rectangle "CDN\n(CloudFront)" as cdn
rectangle "画面\n(S3)" as front
rectangle "API\n(Lambda)" as api
database "DB\n(Neon)" as db
storage "画像ストレージ\n(S3)" as images
cloud "外部認証サービス\n(Cognito)" as idp
cloud "メール送信サービス\n(SES)" as mail

guest --> cdn : 物件を検索・閲覧・問い合わせ
user --> cdn : お気に入りを保存
manager --> cdn : 物件を登録・管理
admin --> cdn : 利用申請を審査

cdn --> front
cdn --> api : /api/*
cdn --> images : 画像の取得
api --> idp : 認証
api --> db
api --> images : 画像の保存
api --> mail : 問い合わせ通知・却下通知
idp --> mail : 仮パスワード・ワンタイムコード
mail --> manager : 通知メール
@enduml
```

| 要素 | 役割 | サービス | 選定理由 |
|---|---|---|---|
| CDN | 画面・API・画像を同じドメインで配信する | CloudFront（定額プランの無料プラン） | S3 の容量クレジットを含めて無料。同じドメインにまとめ、Cookie を同一サイトで扱い CORS を不要にする |
| 画面 | SPA | S3 | CloudFront の無料プランに含まれる |
| API | 業務処理 | Lambda（Go・Lambda Web Adapter） | 短いリクエストのみでアクセスも少ないため。Web Adapter で通常の HTTP サーバーとして書き、他の実行環境へ移せる形を保つ |
| DB | 物件・問い合わせ・お気に入りなどのデータ | Neon | 無料枠があり、停止しても次の接続で自動で再開する |
| 画像ストレージ | 物件画像 | S3 | 画像はブラウザから CloudFront の署名付き URL で直接アップロードする。Lambda のリクエストサイズ上限を避けるため（[ADR 0002](../06_adr/0002-image-upload-cloudfront-signed-url.md)） |
| 外部認証サービス | ログイン・ユーザー登録・仮パスワードの発行・ワンタイムコード | Cognito（Essentials） | 仮パスワードと初回変更、メールのワンタイムコードを無料枠の標準機能で使える |
| メール送信サービス | 問い合わせ通知・却下通知、Cognito のメール | SES | Cognito のメールのワンタイムコードに必要。送信量が少なく費用はごく少額 |
