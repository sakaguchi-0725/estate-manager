# 物件をお気に入りに追加・解除する

## 目的

ユーザーが物件をお気に入りに追加し、または解除する。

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

    User->>FE: お気に入りに追加・解除
    FE->>API: お気に入りを追加・解除
    API->>DB: お気に入りを記録・削除
    API-->>FE: 完了
```

## 受け入れ基準

[toggle-favorite.feature](../features/toggle-favorite.feature)
