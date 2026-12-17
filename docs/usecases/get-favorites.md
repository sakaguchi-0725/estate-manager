# お気に入りの物件を見る

## 目的

ユーザーがお気に入りに登録した物件を取得する。

## アクター

- ユーザー

## 前提条件

- ユーザーとしてログインしている

## フロー

```mermaid
sequenceDiagram
    actor User as ユーザー
    participant FE as 画面
    participant API as API
    participant DB as DB

    User->>FE: お気に入りを開く
    FE->>API: お気に入りを取得
    API->>DB: 自分のお気に入りの物件を取得
    API-->>FE: お気に入りの物件一覧
```

## 受け入れ基準

[get-favorites.feature](../features/get-favorites.feature)
