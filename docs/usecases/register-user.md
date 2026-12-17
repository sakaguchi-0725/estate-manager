# 氏名・電話番号を登録する

## 目的

会員登録（sign-up）後に初めてログインしたときに氏名・電話番号を登録し、ユーザーになる。

## アクター

- 氏名・電話番号の登録が必要な状態でログインしているゲスト

## 前提条件

- メールアドレスを確認済み
- 氏名・電話番号を登録していない

## フロー

```mermaid
sequenceDiagram
    actor Guest as ゲスト
    participant FE as 画面
    participant API as API
    participant Auth as 外部認証サービス
    participant DB as DB

    Guest->>FE: メールアドレス・パスワードを入力してログイン
    Note over FE,API: ユーザーとしてログインする（login-user）
    API-->>FE: 氏名・電話番号の登録を要求
    Guest->>FE: 姓・名・電話番号を入力して登録
    FE->>API: 氏名・電話番号を登録
    API->>Auth: メールアドレスを取得
    API->>DB: ユーザーを登録
    API-->>FE: 登録完了
```

## 受け入れ基準

[register-user.feature](../features/register-user.feature)
