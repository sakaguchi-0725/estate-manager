# 物件を登録する

## 目的

店舗スタッフが自店舗の物件を、最寄り駅・画像とともに登録する。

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
    participant Storage as 画像ストレージ
    participant DB as DB

    Staff->>FE: 物件の登録画面を開く
    FE->>API: 路線と停車駅の一覧を取得
    API->>DB: 路線と停車駅を取得
    API-->>FE: 路線と停車駅の一覧
    Staff->>FE: 物件情報・最寄り駅を入力し、画像を選択
    FE->>API: 画像のアップロード先を要求
    API-->>FE: アップロード先
    FE->>Storage: 画像をアップロード
    Staff->>FE: 保存
    FE->>API: 物件を登録（画像の並びを含む）
    API->>Storage: 画像を縮小・圧縮して保存
    API->>DB: 物件・最寄り駅・画像を記録
    API-->>FE: 登録完了
```

## 受け入れ基準

[create-property.feature](../features/create-property.feature)
