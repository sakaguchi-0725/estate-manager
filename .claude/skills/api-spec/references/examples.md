# API 仕様書の良い例・悪い例

## description

```yaml
# 悪い: 名前の言い換え・自明な説明・処理の説明
summary: 物件取得API
description: このエンドポイントは指定されたIDの物件情報を取得して返却します。
properties:
  id:
    type: string
    description: 物件のID
  name:
    type: string
    description: 物件名
  createdAt:
    type: string
    format: date-time
    description: 作成日時

# 良い: 読み取れないことだけ書く
summary: 物件の詳細を見る
description: お気に入りから掲載終了の物件を開けるよう、非公開物件も返す。
properties:
  id:
    type: string
  name:
    type: string
  rent:
    type: integer
    description: 月額賃料（円）。管理費を含まない
```

```yaml
# 悪い: ユースケースの流れ・画面の振る舞い・実装の説明、情報のない ID の羅列を書く
description: |
  店舗スタッフが物件を登録する。登録後は物件一覧画面に遷移する。
  サーバーは入力値を検証し、DB の properties テーブルに INSERT する。
description: UC-08。ロール: 店舗スタッフ

# 良い: 読み取れないことがなければ書かない
summary: 物件を登録する
```

```yaml
# 悪い: レスポンスの description を飾る
'200':
  description: 成功時は物件情報を返却します
# 良い
'200':
  description: OK
```

## パス・操作

| 悪い | 良い | 理由 |
|---|---|---|
| `GET /properties/search` | `GET /properties?minRent=` | 検索は List の絞り込み |
| `GET /getProperty/{id}` | `GET /properties/{propertyId}` | パスに動詞を入れない |
| `PATCH /properties/{id}` に `{"status": "PUBLISHED"}` | `POST /properties/{propertyId}/publish` | 状態は状態変更で変える |
| `POST /properties/{id}/update` | `PATCH /properties/{propertyId}` | 標準の操作で表せるものは標準にする |
| ユースケースにない `DeleteProperty` を足す | 定義しない | 使われない API を作らない |
| `{id}` | `{propertyId}` | 入れ子で衝突する |
| `GET /properties?storeId=` をゲストと不動産管理店で共用する | `GET /properties` と `GET /agency/properties` に分ける | 呼び出し元で返す範囲を変えない |

## フィールド

| 悪い | 良い | 理由 |
|---|---|---|
| `created_at` / `createdDate` | `createdAt` | 日時は `{過去分詞}At` |
| `isOneTimeCodeEnabled` | `oneTimeCodeEnabled` | `is` を付けない |
| `walk: 5` | `walkMinutes: 5` | 単位を名前に入れる |
| `store: { id, name, ... }` を埋め込む | `storeId` | 他リソースは ID で参照する |
| DB にない `viewCount` を足す | 定義しない | 根拠のないフィールドを作らない |
| `example:` を全フィールドに付ける | 付けない | 型から分かる値の例は不要 |

## エラー

| 悪い | 良い | 理由 |
|---|---|---|
| `code: ERROR` / `code: 404` | `code: NOT_FOUND` | 理由が分かる文字列 Enum にする |
| `code: PROPERTY_NOT_FOUND` | `code: NOT_FOUND` | リソースごとにコードを増やさない |
| 全操作に 400〜500 を並べる | 返しうるものだけ書く | 起きないエラーを書かない |
| 400・401・403・404 を操作ごとに定義する | 共通レスポンスを `$ref` する | 重複させない |
| 一般のスタッフが管理責任者用の操作をしたときに 404 | 403 | 権限を存在より先に判定する |
| 他店舗の物件に 403 | 404 | スコープ外のリソースは存在しない扱いにする |
