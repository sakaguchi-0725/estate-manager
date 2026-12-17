# 物件を検索する

## 目的

路線・駅・賃料・間取り・駅徒歩の条件で公開中の物件を絞り込む。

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

    U->>FE: 検索画面を開く
    FE->>API: 路線と停車駅の一覧を取得
    API->>DB: 路線と停車駅を取得
    API-->>FE: 路線と停車駅の一覧
    U->>FE: 条件を指定して検索
    FE->>API: 物件を検索
    API->>DB: 条件に合う公開中の物件を取得
    API-->>FE: 物件一覧
```

## 受け入れ基準

[search-properties.feature](../features/search-properties.feature)
