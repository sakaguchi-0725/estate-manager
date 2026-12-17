# ログアウトする

## 目的

ログイン中の利用者がログアウトし、ログイン前の状態に戻る。

## アクター

- ユーザー
- 店舗スタッフ
- システム管理者

## 前提条件

- いずれかのロールでログインしている

## フロー

```mermaid
sequenceDiagram
    actor U as 利用者
    participant FE as 画面
    participant API as API
    participant Auth as 外部認証サービス

    U->>FE: ログアウト
    FE->>API: ログアウト
    API->>Auth: ログイン状態を無効化
    API-->>FE: ログイン状態を消してログアウト完了
```

## 受け入れ基準

[logout.feature](../features/logout.feature)
