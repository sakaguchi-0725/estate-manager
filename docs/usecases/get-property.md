# 物件の詳細を見る

## 目的

物件の情報・画像・最寄り駅・取り扱い店舗・公開状態を取得する。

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

    U->>FE: 物件を開く
    FE->>API: 物件を取得
    API->>DB: 物件・画像・最寄り駅・取り扱い店舗を取得
    opt ユーザーとしてログインしている
        API->>DB: お気に入り済みかを取得
    end
    API-->>FE: 物件の詳細
```

## 受け入れ基準

[get-property.feature](../features/get-property.feature)
