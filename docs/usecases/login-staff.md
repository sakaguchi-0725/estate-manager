# 店舗スタッフとしてログインする

## 目的

店舗スタッフがメールアドレス・パスワードと、メールで届いたワンタイムコードでログインする。  
初回は仮パスワードを新しいパスワードに変更する。

## アクター

- 店舗スタッフ

## 前提条件

- 店舗スタッフとして登録されている

## フロー

```mermaid
sequenceDiagram
    actor Staff as 店舗スタッフ
    participant FE as 画面
    participant API as API
    participant Auth as 外部認証サービス
    participant Mail as メール送信サービス

    Staff->>FE: 画面を開く
    FE->>API: ログイン状態を取得
    alt ログイン済み
        API-->>FE: ログイン中のスタッフ
    else 未ログイン
        API-->>FE: ログインしていない
    end
    Staff->>FE: メールアドレス・パスワードを入力してログイン
    FE->>API: ログイン
    API->>Auth: 認証
    opt 初回ログイン
        API-->>FE: パスワードの変更を要求
        Staff->>FE: 新しいパスワードを入力
        FE->>API: 新しいパスワードを送信
        API->>Auth: パスワードを変更
    end
    Auth->>Mail: ワンタイムコードの送信を依頼
    Mail->>Staff: ワンタイムコード
    API-->>FE: ワンタイムコードの入力を要求
    Staff->>FE: ワンタイムコードを入力
    FE->>API: ワンタイムコードを送信
    API->>Auth: ワンタイムコードを検証
    API-->>FE: ログイン完了
```

## 受け入れ基準

[login-staff.feature](../features/login-staff.feature)
