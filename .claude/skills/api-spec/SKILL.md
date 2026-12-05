---
name: api-spec
description: ユースケース・画面・ドメインモデルをもとに、docs/05_api/ に OpenAPI 形式の API 仕様書を作成するスキル。API 仕様書の作成・追加・修正を依頼されたら起動する。
---

# api-spec

指定されたドメインの API 仕様書を `docs/05_api/` に OpenAPI 形式で作成する。

## Step 0. ガイドラインの確認

以下を**必ず**確認する。

- `references/guidelines.md`（API 設計と仕様書の規約）
- `references/examples.md`（良い例・悪い例）

## Step 1. 入力の読み取り

対象ドメインに関係する以下を読む。

- `docs/01_usecases/`（ユースケース。操作の単位になる）
- `docs/03_screens/`（画面。一覧の単位・ページング・並び順・表示項目の根拠になる）
- `docs/02_domain/`（ドメインモデル。リソースと親子関係の根拠になる）
- `docs/04_db/`（DB 設計。フィールドと型の根拠になる）
- `docs/05_api/` の既存ファイル（命名・共通化済みの型を合わせる）

## Step 2. 不足情報の洗い出し

Step 1 の情報を踏まえて不明瞭な仕様を洗い出す。
一般的な方法やベストプラクティスを調査し、推奨案を採用して進める。
業務方針などユーザーにしか決められないことだけ、まとめて質問する。
入力内容が明確で質問する必要がない場合、無理に質問を作らない。

## Step 3. ファイル生成

1. アクターに応じて `docs/05_api/paths/{ドメイン}.yml`・`paths/agency/{ドメイン}.yml`・`paths/admin/{ドメイン}.yml` を作成・更新する
2. `openapi.yml` の `paths` に `$ref` を、`tags` と `x-tagGroups` にタグを追加する
3. 新しく使うエラーコードを `components/error.yml` の `ErrorCode` に追加する
4. 他のファイルの型が必要になったら `components/` に移し、両方から `$ref` する

## Step 4. 検証

```bash
mise run api-lint
```

エラーと警告がなくなるまで修正する。

## Step 5. HTML の生成

```bash
mise run api-build
open docs/05_api/openapi.html
```

## Step 6. 報告

作成・更新したファイルと、Step 2 で採用した推奨案を報告する。

```
以下のファイルを作成・更新しました。
- docs/05_api/paths/property.yml
- docs/05_api/openapi.yml
...
```
