# 物件について問い合わせる

## 目的

公開中の物件について氏名・連絡先・内容を送り、取り扱い店舗の店舗スタッフにメールで知らせる。

## アクター

- ゲスト
- ユーザー

## 前提条件

- なし

## フロー

```mermaid
sequenceDiagram
    actor U as ゲスト・ユーザー
    participant FE as 画面
    participant API as API
    participant DB as DB
    participant Mail as メール送信サービス
    actor Staff as 店舗スタッフ

    U->>FE: 氏名・連絡先・内容を入力して送信
    FE->>API: 問い合わせを送信
    API->>DB: 問い合わせを記録
    API->>Mail: 通知メールの送信を依頼
    Mail->>Staff: 問い合わせがあったことを知らせる
    API-->>FE: 受付完了
```

## 受け入れ基準

[send-inquiry.feature](../features/send-inquiry.feature)
