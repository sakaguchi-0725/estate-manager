# ログイン時のワンタイムコードを設定する

## 目的

ユーザーがログイン時にメールのワンタイムコードを求めるかどうかを切り替える。

## アクター

- ユーザー

## 前提条件

- ユーザーとしてログインしている

## フロー

```mermaid
sequenceDiagram
    actor User as ユーザー
    participant FE as 画面
    participant API as API
    participant Auth as 外部認証サービス

    User->>FE: アカウント設定を開く
    FE->>API: 設定を取得
    API->>Auth: ワンタイムコードの設定を取得
    API-->>FE: 登録内容と設定
    User->>FE: 設定を切り替えて保存
    FE->>API: 設定を保存
    API->>Auth: ワンタイムコードの設定を変更
    API-->>FE: 保存完了
```

## 受け入れ基準

[set-one-time-code.feature](../features/set-one-time-code.feature)
