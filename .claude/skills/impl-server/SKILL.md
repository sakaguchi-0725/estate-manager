---
name: impl-server
description: バックエンド（Go / Echo v5 / oapi-codegen）の実装・修正スキル。ユースケース・API エンドポイント・不具合を受け取り、ドキュメント確認→計画の承認→実装→テスト→lint→報告まで行う。「〜API を実装して」「〜ユースケースを作って」「サーバーの〜を直して」など、server/ 配下の実装・修正を依頼されたら必ず使う。
---

# impl-server

`server/` の実装・修正を行う。コマンドは `server/` で実行する。

## Step 0. 規約の確認

以下を**必ず**読む。読まずに計画・実装しない。

- [references/architecture.md](references/architecture.md)（構成・レイヤーの責務）
- [references/coding.md](references/coding.md)（Go の書き方・エラー・テスト）
- [references/example.md](references/example.md)（良い例・悪い例）
- [references/report-format.md](references/report-format.md)（計画と報告の書式）

## Step 1. ドキュメントの確認

対象に関係する以下を読む。

- `docs/usecases/<usecase>.md`（アクター・前提条件・処理の流れ）
- `docs/features/<usecase>.feature`（シナリオ。テストの観点になる）
- `docs/db/`（テーブル定義）
- `docs/api/`（リクエスト・レスポンス・エラー）

ドキュメントがない、または食い違っている場合は実装せず、その旨を報告して止める。

`docs/features/` は編集しない。シナリオの追加・変更・削除が必要だと判断したら、実装せずに報告して止める。

## Step 2. コードの調査

既存コードから以下を把握する。

- `internal/model/` の既存モデル
- 対象ドメインパッケージの `usecase.go`（`Store`・Provider の interface）
- `internal/postgres/` の同じ集約の実装
- `internal/http/` の同じドメインのハンドラー
- `test/` の同じドメインのテスト

## Step 3. 計画の承認

作成・変更するファイルを [report-format.md](references/report-format.md) の「実装計画」の書式で提示する。
承認されるまで実装しない。

## Step 4. コード生成

`docs/api/` を変更した場合、または生成コードがない場合に実行する。

```bash
mise run generate
```

## Step 5. マイグレーション

対象のテーブルが `migrations/` にない場合だけ作成する。

```bash
mise run migrate:new -- <name>
```

## Step 6. 実装

次の順で実装する。

1. `internal/model/`（モデル・ロジック・`Validate()`）
2. `internal/<domain>/usecase.go`（`Store`・Provider の interface）
3. `internal/<domain>/<usecase>.go`（ユースケース）
4. `internal/postgres/<aggregate>.go`（Store の実装）
5. `internal/aws/<service>.go`（Provider の実装。外部サービスを使う場合のみ）
6. `internal/http/<domain>.go`（ユースケースの interface・ハンドラー）
7. `cmd/api/main.go`（DI）
8. `test/<domain>/<usecase>_test.go`（feature のステップ実装）。`test/<domain>/main_test.go` の `featuretest.Run` に `<usecase>.feature` を追加する
9. `internal/model/<file>_test.go`（ロジックを追加した場合のみ）

## Step 7. テスト

```bash
mise run test
```

全て pass するまで修正と再実行を繰り返す。
未実装のステップがあると失敗し、出力に正規表現の雛形が表示される。関数名は日本語を扱えず崩れるので、正規表現だけを使う。

## Step 8. format・lint

```bash
mise run format
mise run lint
```

エラーがなくなるまで修正する。`//nolint` で黙らせない。

## Step 9. 報告

[report-format.md](references/report-format.md) の「完了報告」の書式で報告する。
