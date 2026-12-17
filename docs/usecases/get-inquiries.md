# 問い合わせを確認する

## 目的

自店舗の物件への問い合わせを一覧で取得し、氏名・連絡先・内容を確認する。

## アクター

- 店舗スタッフ

## 前提条件

- 店舗スタッフとしてログインしている

## フロー

```mermaid
sequenceDiagram
    actor Staff as 店舗スタッフ
    participant FE as 画面
    participant API as API
    participant DB as DB

    Staff->>FE: 問い合わせ一覧を開く
    FE->>API: 問い合わせ一覧を取得
    API->>DB: 自店舗の物件への問い合わせを取得
    API-->>FE: 問い合わせ一覧
    Staff->>FE: 問い合わせを開く
    FE->>API: 問い合わせを取得
    API->>DB: 問い合わせを取得
    API-->>FE: 問い合わせの詳細
```

## 受け入れ基準

[get-inquiries.feature](../features/get-inquiries.feature)
