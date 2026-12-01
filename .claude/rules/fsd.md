---
paths:
  - "client/src/**/*.{vue,ts}"
---

# Feature-Sliced Design

## レイヤー

使うのは次の4つだけ。widgets・entities・processes は作らない。

| レイヤー | 置くもの | 構成 |
|---|---|---|
| `app` | エントリポイント、ルーター設定、グローバルスタイル、プロバイダー | セグメントのみ |
| `pages` | 画面。1画面1スライス。似た画面は1スライスにまとめてよい | スライス → セグメント |
| `features` | 複数の画面で使うユーザー操作（フォーム、ボタン＋処理など） | スライス → セグメント |
| `shared` | API クライアント、UI キット、設定など業務を含まない基盤 | セグメントのみ |

- 1画面でしか使わないコードは features に出さず、その画面の pages スライスに置く
- 2つ目の画面で必要になった時点で features に移す

## import の向き

上位から下位へのみ import する。順位は `app` > `pages` > `features` > `shared`。

- `app` → `pages`, `features`, `shared`
- `pages` → `features`, `shared`
- `features` → `shared`
- `shared` → なし
- 同じレイヤーの別スライスは import しない（`pages/a` → `pages/b`、`features/a` → `features/b` は不可）
- `app` と `shared` の中のセグメント同士は互いに import してよい

## セグメント

目的で名前を付ける。`components`・`hooks`・`types`・`utils` のような種類名は使わない。

- `ui`: コンポーネント
- `api`: バックエンドへのリクエスト
- `model`: 状態・バリデーション
- `lib`: 1つの目的に絞った内部ライブラリ
- `config`: 環境変数・フラグなどの設定
- `routes`: `app` ではルーター設定、`shared` ではルートの定数

## 公開 API

- 各スライスは `index.ts` で外部に使わせるものだけを export する
- `export * from` は使わない
- スライスの外からは `index.ts` 経由でのみ import する。内部ファイルを直接 import しない
- `shared/ui` と `shared/lib` は部品ごとに `index.ts` を置き、部品の外からは部品の `index.ts` 経由で import する（例: `@/shared/ui/button`）。shared 内の部品同士も同じ
- 同じスライス内は相対パス、スライスをまたぐときは `@/` エイリアスで import する
