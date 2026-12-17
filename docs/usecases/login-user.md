# ユーザーとしてログインする

## 目的

ユーザーがメールアドレスとパスワードでログインする。  
ワンタイムコードを有効にしている場合は、メールで届いたコードも求める。  
氏名・電話番号を登録していない場合は、登録を求める。

## アクター

- ユーザー

## 前提条件

- 会員登録している

## フロー

```mermaid
sequenceDiagram
    actor User as ユーザー
    participant FE as 画面
    participant API as API
    participant Auth as 外部認証サービス
    participant Mail as メール送信サービス
    participant DB as DB

    User->>FE: 画面を開く
    FE->>API: ログイン状態を取得
    alt ログイン済み
        API-->>FE: ログイン中のユーザー
    else 未ログイン
        API-->>FE: ログインしていない
    end
    User->>FE: メールアドレス・パスワードを入力してログイン
    FE->>API: ログイン
    API->>Auth: 認証
    opt メールアドレスを確認していない
        Auth->>Mail: 新しい確認コードの送信を依頼
        Mail->>User: 確認コード
        API-->>FE: 確認コードの入力を要求
        User->>FE: 確認コードを入力
        FE->>API: 確認コードを送信
        API->>Auth: 確認コードを検証
        API-->>FE: 確認完了
        User->>FE: もう一度ログイン
        FE->>API: ログイン
        API->>Auth: 認証
    end
    opt ワンタイムコード有効
        Auth->>Mail: ワンタイムコードの送信を依頼
        Mail->>User: ワンタイムコード
        API-->>FE: ワンタイムコードの入力を要求
        User->>FE: ワンタイムコードを入力
        FE->>API: ワンタイムコードを送信
        API->>Auth: ワンタイムコードを検証
    end
    API->>DB: ユーザーを取得
    alt 氏名・電話番号を登録済み
        API-->>FE: ログイン完了
    else 未登録
        API-->>FE: ログイン完了（氏名・電話番号の登録を要求）
        Note over FE,DB: 氏名・電話番号を登録する（register-user）
    end
```

## 受け入れ基準

[login-user.feature](../features/login-user.feature)
