# 会員登録する

## 目的

ゲストがメールアドレス・パスワードを送り、メールで届いた確認コードでメールアドレスを確認する。  
確認後に初めてログインしたときに氏名・電話番号を登録する（register-user）。

## アクター

- ゲスト

## 前提条件

- 登録するメールアドレスが会員登録されていない

## フロー

```mermaid
sequenceDiagram
    actor Guest as ゲスト
    participant FE as 画面
    participant API as API
    participant Auth as 外部認証サービス
    participant Mail as メール送信サービス

    Guest->>FE: メールアドレス・パスワードを入力して登録
    FE->>API: 会員登録
    API->>Auth: アカウントを作成
    Auth->>Mail: 確認コードの送信を依頼
    Mail->>Guest: 確認コード
    API-->>FE: 確認コードの入力を要求
    Guest->>FE: 確認コードを入力
    FE->>API: 確認コードを送信
    API->>Auth: 確認コードを検証
    API-->>FE: 確認完了（ログインはしない）
```

## 受け入れ基準

[sign-up.feature](../features/sign-up.feature)
