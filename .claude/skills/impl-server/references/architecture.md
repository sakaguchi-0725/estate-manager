# アーキテクチャ規約

パスは `server/` からの相対で書く。

## ディレクトリ構成

Go 公式の推奨構成（`cmd/` と `internal/`）に従う。API サーバーは外部に公開するパッケージがないため、実装は全て `internal/` に置く。

```
cmd/
  api/main.go          # エントリーポイント・DI
internal/
  model/               # ドメインモデル（全ドメインで共有）
  apperr/              # アプリケーションエラー
  config/              # 環境変数の読み込み
  <domain>/            # ドメインパッケージ（集約単位）
    usecase.go         # UseCase 構造体・Store・Provider の interface・共有する型
    <usecase>.go
  http/                # 生成コード・ハンドラー・ミドルウェア
  postgres/            # Store の実装
  aws/                 # Provider の実装
migrations/            # sql-migrate のマイグレーション
test/                  # インテグレーションテスト
```

## 依存の向き

| パッケージ | import してよいもの |
|---|---|
| `cmd/api` | すべて |
| `internal/http` | ドメインパッケージ、`apperr` |
| ドメインパッケージ | `model`、`apperr` |
| `internal/postgres` | `model`、`apperr`、ドメインパッケージ（Store の引数の型だけ） |
| `internal/aws` | `model`、`apperr` |
| `internal/model` | `apperr` |

- ドメインパッケージ同士は import しない
- `http` は `model` を import しない。ユースケースの入出力の型だけを使う
- `postgres`・`aws` は interface を暗黙的に満たす。`postgres` がドメインパッケージから使うのは Store の引数の型（検索条件）だけ
- ドメインモデルを `model` に集めるのは、ドメインパッケージ間の循環参照を避けるため

## ドメインパッケージ

### 分け方

集約単位で1パッケージにする。パッケージ名は API のリソース名に合わせる。

| 集約 | パッケージ |
|---|---|
| 路線 | `line` |
| 駅 | `station` |
| 物件 | `property` |
| 店舗 | `store` |
| 利用申請 | `storeapplication` |
| システム管理者 | `admin` |
| ユーザー | `user` |
| お気に入り | `favorite` |
| 問い合わせ | `inquiry` |
| 認証（会員登録・ログイン・ログアウト・Cookie の検証） | `auth` |

- `auth` は集約ではなく、全アクターの認証を扱う。ドメインパッケージは認証の処理を持たず、認証済みのアクターを `ctx` から取り出すだけにする
- アクターが違っても、同じ集約の操作なら同じパッケージに置く（例: 利用者の物件検索と不動産会社の物件登録はどちらも `property`）
- 複数の集約を操作するユースケースは、きっかけになった集約のパッケージに置く。他の集約の変更はその副作用として扱う（例: 利用申請の承認で店舗を作る処理は `storeapplication`）

### ユースケース

- 1ユースケース1ファイル
- 入出力の型（`<UseCase>Input`・`<UseCase>Output`）を同じファイルに定義する
- 戻り値は `<UseCase>Output` にする。`model` の型を返さない
- 認証済みのアクターは `ctx` から取り出す
- 更新は「Store で集約を取得 → `model` のメソッドで変更 → `Validate()` → Store で保存」の順にする

### Store

`usecase.go` に `Store` interface を1つだけ定義する。そのパッケージのユースケースが使う DB 操作をすべて並べる。

- 操作は集約単位。引数と戻り値は `model` の集約にする
- 部分更新のメソッド（`UpdateUserEmail` など）や、集約の一部だけを返すメソッドは作らない
- メソッド名に集約名を含める（`GetUser`・`ListProperties`・`CreateStore`・`UpdateStoreApplication`・`DeleteStaff`）
- 同じ名前のメソッドは、全パッケージで同じシグネチャにする。`postgres.DB` 1つですべての Store を満たすため
- 行ロック（`FOR UPDATE`）を取る取得は、名前の末尾に `ForUpdate` を付けて別メソッドにする（`GetPropertyForUpdate`）。取得して更新するユースケースだけが使い、読むだけのユースケースはロックしない方を使う
- 検索条件の構造体は `usecase.go` に置く（`storeapplication.Filter`）。複数のドメインで同じ検索条件を使うときだけ `model` に置く（`model.PropertyFilter`）。ドメインパッケージ同士は import できないため
- 複数の集約にまたがる更新、または DB と外部サービスをまとめて戻したい処理は `WithTx` で囲む

```go
WithTx(ctx context.Context, fn func(ctx context.Context) error) error
```

- 1つの集約が複数テーブルにまたがる場合、そのトランザクションは `postgres` 側で張る。ユースケースで `WithTx` を使わない

### Provider

`usecase.go` に外部サービス（認証・メール・ストレージ）の interface を定義する。

- 1種類でも役割を名前に入れる（`AuthProvider`・`MailProvider`・`StorageProvider`）
- interface 名・メソッド名にサービス名（Cognito・SES・S3）を入れない

## internal/model

- エンティティ・値オブジェクトを定義する
- 不変条件・状態遷移のロジックをメソッドとして持たせる
- 不正な値を検出する `Validate() error` を実装する。場面ごとの Validate（`ValidateForUpdate` など）は作らない
- API のリクエスト・レスポンス用の構造体を置かない

## internal/http

### 生成コード

`docs/api/` の OpenAPI から oapi-codegen で生成する（Echo v5・strict server）。

- 生成ファイル（`*.gen.go`）は編集しない。仕様を直して再生成する
- 4xx のレスポンス型は生成しない。oapi-codegen の設定で overlay を当て、生成時だけ仕様から 4xx を除く
- ハンドラーは生成された `StrictServerInterface` を実装する

### ハンドラー

1ドメイン1ファイル（`internal/http/<domain>.go`）にまとめる。

- そのドメインのユースケースを並べた interface（`<Domain>UseCase`）を定義する
- `<Domain>Handler` がその interface を持ち、生成された operation のメソッドを実装する
- `Handlers` に全ドメインの Handler を埋め込み、`StrictServerInterface` を満たす
- `Server` は echo を包む。`NewServer` で echo・ミドルウェア・エラーハンドラーを用意し、`Routes` で `Handlers` を登録し、`Run` で起動する
- ハンドラーの仕事は「生成された型 → `Input`」と「`Output` → 生成された型」の詰め替えだけ。業務ロジックを書かない

### リクエストの検証と認証

- 形式（必須・型・文字数・形式）は OpenAPI の定義で検証する。echo-v5-middleware の `OapiRequestValidatorWithOptions` を使う
- 業務ルールは `model` の `Validate()` で検証する。ハンドラーで個別に検証しない
- 認証は同じミドルウェアの `AuthenticationFunc` で行う。OpenAPI のセキュリティスキーム（`userCookie`・`agencyCookie`・`adminCookie`）ごとに、`auth` パッケージのそのアクターの認証処理を呼ぶ
- 認証処理はセッションを検証し、認証済みのアクターを `ctx` に入れて返す

### エラー

- ハンドラーはユースケースのエラーをそのまま返す（`return nil, err`）
- エラーハンドラーが `apperr` をステータスコードと `Error` スキーマ（`code`・`message`）に変換する

## internal/postgres

- `db.go` に接続・`WithTx` を置く
- 集約ごとに1ファイル（`user.go`・`store_application.go`）
- すべてのメソッドを `*DB` に実装する
- `model` の構造体に `db` タグを付け、そのままスキャンする。行用の構造体（`propertyRow` など）は作らない

## internal/aws

- サービスごとに1ファイル（`cognito.go`・`ses.go`・`s3.go`）
- 初期化と Provider の実装を同じファイルに置く

## migrations

sql-migrate を使う。

- 1テーブル1ファイル
- ファイルは `mise run migrate:new` で作る。手で作らない
- 参照されるテーブルを先に作る。適用順はファイル名先頭のタイムスタンプ順なので、続けて作るときは秒をずらす
- 全テーブルに `created_at`・`updated_at` を持たせ、`<テーブル名>_set_updated_at` トリガーで `updated_at` を更新する
- Down は `DROP TABLE IF EXISTS <テーブル名>`

## test

```
test/
  internal/          # 複数ドメインで使うヘルパー・mock
  <domain>/
    main_test.go     # TestMain・TestFeatures・そのドメインだけのヘルパー
    <usecase>_test.go  # <usecase>.feature のステップ実装
    mock/            # そのドメインだけで使う Provider の mock
```

- インテグレーションテストは `docs/features/` の feature を godog で実行する。`test/internal/featuretest` の `Run` に、実装済みのユースケースの feature を渡す
- インテグレーションテストは HTTP リクエストから DB までを通す
- DB は testcontainers の PostgreSQL を使う。Provider は mock に差し替える
- レスポンスが仕様に合うかの検証は `docs/api/openapi.yml` を読んで行う。生成コードに埋め込んだ仕様は 4xx を除いているので使わない
- 2つ目のドメインで同じヘルパー・mock が必要になったら `test/internal/` に移す
- `model` の単体テストは `internal/model/` に置く。それ以外の単体テストは依頼されない限り書かない
