# API 仕様書ガイドライン

## ディレクトリ構成

```
docs/05_api/
├── openapi.yml     # ルート。info・securitySchemes・tags と paths の $ref だけを書く
├── paths/          # ゲスト・ユーザー用。ドメイン単位で1ファイル（例: property.yml）
│   ├── agency/     # 不動産管理店用（例: agency/property.yml）
│   └── admin/      # システム管理者用（例: admin/store-application.yml）
└── components/     # 複数のファイルで使う型・パラメータ・レスポンス（例: error.yml）
```

- ドメインファイルは `paths` と `components` をトップレベルに持つ
- 1ファイルでしか使わない型は、そのファイルの `components` に書く
- 2つ目のファイルで必要になった型だけ `components/` に移す
- `openapi.yml` からは JSON ポインタで参照する。パスの `/` は `~1` と書く

```yaml
paths:
  /properties/{propertyId}:
    $ref: ./paths/property.yml#/paths/~1properties~1{propertyId}
```

## 命名

| 対象 | 形式 | 例 |
|---|---|---|
| パス | kebab-case。コレクションは複数形 | `/store-applications` |
| パスパラメータ | camelCase。`{リソースの単数形}Id` | `{propertyId}` |
| クエリパラメータ | camelCase | `pageSize` |
| ボディのフィールド | camelCase | `nearestStation` |
| operationId | PascalCase。不動産管理店用は `Agency`、システム管理者用は `Admin` を先頭に付ける | `ListProperties`, `AgencyListProperties` |
| スキーマ | PascalCase。単数形。アクター間で同名になるときは `Agency`・`Admin` を先頭に付ける | `Property`, `AgencyProperty` |
| Enum の値 | UPPER_SNAKE_CASE | `PUBLISHED` |

フィールド名:

- 日時は `{過去分詞}At`、`format: date-time`（例: `createdAt`, `publishedAt`）
- 日付だけのものは `{名詞}Date`、`format: date`
- 真偽値に `is` を付けない（例: `oneTimeCodeEnabled`）
- 単位が自明でない数値は単位を接尾辞にする（例: `walkMinutes`）
- 他リソースの参照は `{リソースの単数形}Id`（例: `storeId`）

## パス

アクターごとにパスを分ける。アクターごとに認証基盤（UserPool）と Cookie が分かれ、返す範囲・項目も違うため。

| アクター | プレフィックス | 例 |
|---|---|---|
| ゲスト・ユーザー | なし | `/properties` |
| 不動産管理店 | `/agency` | `/agency/properties` |
| システム管理者 | `/admin` | `/admin/store-applications` |

- 同じリソースでもアクターごとに別の操作にする。1つの操作で呼び出し元によって返す範囲を変えない（例: `GET /properties` は公開中の物件、`GET /agency/properties` は自店舗の全物件）
- ログイン不要で返す内容がアクターによらない操作（路線一覧など）はプレフィックスなしにだけ置く
- アクターのスコープ（店舗スタッフの自店舗、ユーザー本人）はログイン状態から決め、パスに含めない（例: `/agency/inquiries`、`/me/favorites`）
- バージョン（`/v1`）を付けない
- 親子関係は入れ子で表す（例: `/properties/{propertyId}/inquiries`）

## 操作

| 操作 | メソッド・パス | operationId | リクエストボディ | 成功時 |
|---|---|---|---|---|
| Get | `GET /properties/{propertyId}` | `GetProperty` | なし | 200 `Property` |
| List | `GET /properties` | `ListProperties` | なし | 200 `ListPropertiesResponse` |
| Create | `POST /properties` | `CreateProperty` | `CreatePropertyRequest` | 201 `Property` |
| Update | `PATCH /properties/{propertyId}` | `UpdateProperty` | `UpdatePropertyRequest` | 200 `Property` |
| Delete | `DELETE /properties/{propertyId}` | `DeleteProperty` | なし | 204 本文なし |
| 状態変更 | `POST /properties/{propertyId}/publish` | `PublishProperty` | 必要なときだけ `PublishPropertyRequest` | 200 `Property` |

- ユースケースにある操作だけを定義する
- PUT は使わない
- operationId の名詞に親を含めない（例: `/me/favorites` の一覧は `ListFavorites`）
- ID はサーバーで採番する
- 状態（`status` などの Enum）は Create・Update で受け付けない。状態を変える操作は必ず状態変更で表す
- 状態変更の動詞は kebab-case、operationId は「動詞 + 単数形」にする
- 遷移できない状態からの状態変更は 409 を返す

## スキーマ

- リソースのスキーマ（`Property`）はレスポンス専用にする
- Create のボディは `Create{リソース}Request`。必須項目に `required` を付ける
- Update のボディは `Update{リソース}Request`。`required` を付けない。作成後に変えられない項目は含めない
- Update は送られたフィールドだけを更新し、`null` が送られたフィールドは値を消す。消せるフィールドは `type: [..., 'null']` にする
- フィールドはドメインモデル・DB 設計にあるものだけを定義する

## 一覧

- ページングは `page`（1始まり、既定 1）と `pageSize`（既定 20、上限 100、上限を超えたら上限に丸める）
- レスポンスは `{ リソースの複数形: [...], totalSize }`。`totalSize` は絞り込み後の件数
- 絞り込みは項目ごとのクエリにする（例: `minRent`, `status`）
- 並び順は `orderBy`。`フィールド名` で昇順、`フィールド名 desc` で降順、カンマ区切りで複数指定する。指定できるフィールドと既定の並び順を `description` に書く

## 認証

- `openapi.yml` でアクターごとに HttpOnly Cookie の `securitySchemes`（`userCookie`・`agencyCookie`・`adminCookie`）を定義する
- ルートに `security` を置かず、全操作に `security` を書く
- ログイン不要の操作は `security: []`、ログインしてもしなくても使える操作は `security: [{}, {userCookie: []}]` にする

## エラー

本文は `components/error.yml` の `Error`（`code` と `message`、どちらも必須）にする。`code` は同ファイルの Enum `ErrorCode` を参照する。

| ステータス | code | 使う場面 |
|---|---|---|
| 400 | `INVALID_ARGUMENT` | 入力値が不正 |
| 401 | `UNAUTHENTICATED` | ログインしていない |
| 403 | `PERMISSION_DENIED` | 権限がない（例: 一般のスタッフが管理責任者用の操作をする）。リソースの存在より先に判定する |
| 404 | `NOT_FOUND` | リソースが存在しない。アクターのスコープ外のリソース（他店舗の物件など）も含む |
| 409 | `ALREADY_EXISTS` | 同じリソースがすでにある |
| 409 | `FAILED_PRECONDITION` | 今の状態ではその操作ができない |

- `code` にリソース名を入れない
- 表のコードは使うときに `ErrorCode` に追加する。表にないコードは、クライアントが同じステータスの中で区別して扱う必要があるときだけ追加する
- 400・401・403・404 は `components/error.yml` の共通レスポンス（`InvalidArgument`・`Unauthenticated`・`PermissionDenied`・`NotFound`）を `$ref` する
- 409 は操作ごとに書き、レスポンスの `description` に返す条件を書く（例: `FAILED_PRECONDITION: 審査済みの申請`）
- 500 は書かない

## 記述

- `tags` はドメイン名。不動産管理店用は `agency-`、システム管理者用は `admin-` を先頭に付ける（例: `agency-property`）
- `openapi.yml` の `tags` に日本語の説明を付けて登録し、`x-tagGroups` でアクターごとにまとめる。表示名は `x-displayName` で接頭辞を除いたドメイン名にする（タグ名は文書内で一意にする必要があるため、名前からは接頭辞を外せない）
- `summary` は操作の内容を「〜する」で書く（例: `物件を公開する`）。同じタグの中で同じ summary を付けない
- 操作の `description` は、summary・パス・スキーマから読み取れない振る舞い（返す範囲、条件付きの権限など）があるときだけ書く
- フィールド・パラメータの `description` は、名前と型から読み取れないこと（単位、値の範囲、業務上の意味）があるときだけ書く
- 成功レスポンスの `description` は `OK`・`Created`・`No Content` にする
