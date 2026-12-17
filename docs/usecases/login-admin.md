# システム管理者としてログインする

## 目的

システム管理者がメールアドレス・パスワードと、メールで届いたワンタイムコードでログインする。

## アクター

- システム管理者

## 前提条件

- システム管理者のアカウントが初期データで登録されている

## フロー

```mermaid
sequenceDiagram
    actor Admin as システム管理者
    participant FE as 画面
    participant API as API
    participant Auth as 外部認証サービス
    participant Mail as メール送信サービス

    Admin->>FE: 画面を開く
    FE->>API: ログイン状態を取得
    alt ログイン済み
        API-->>FE: ログイン中のシステム管理者
    else 未ログイン
        API-->>FE: ログインしていない
    end
    Admin->>FE: メールアドレス・パスワードを入力してログイン
    FE->>API: ログイン
    API->>Auth: 認証
    Auth->>Mail: ワンタイムコードの送信を依頼
    Mail->>Admin: ワンタイムコード
    API-->>FE: ワンタイムコードの入力を要求
    Admin->>FE: ワンタイムコードを入力
    FE->>API: ワンタイムコードを送信
    API->>Auth: ワンタイムコードを検証
    API-->>FE: ログイン完了
```

## 受け入れ基準

[login-admin.feature](../features/login-admin.feature)
