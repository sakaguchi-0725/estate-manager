# 自店舗の物件一覧を見る

## 目的

店舗スタッフが自店舗の物件を、非公開の物件も含めて一覧で確認する。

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

    Staff->>FE: 物件一覧を開く
    FE->>API: 自店舗の物件一覧を取得
    API->>DB: 自店舗の物件を取得
    API-->>FE: 物件一覧
```

## 受け入れ基準

[get-store-properties.feature](../features/get-store-properties.feature)
