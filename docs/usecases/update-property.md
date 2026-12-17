# 物件を編集する

## 目的

店舗スタッフが自店舗の物件の情報・最寄り駅・画像を変更する。

## アクター

- 店舗スタッフ

## 前提条件

- 店舗スタッフとしてログインしている
- 自店舗の物件が登録されている

## フロー

```mermaid
sequenceDiagram
    actor Staff as 店舗スタッフ
    participant FE as 画面
    participant API as API
    participant Storage as 画像ストレージ
    participant DB as DB

    Staff->>FE: 物件を開く
    FE->>API: 物件を取得
    API->>DB: 物件・最寄り駅・画像を取得
    API-->>FE: 物件
    FE->>API: 路線と停車駅の一覧を取得
    API->>DB: 路線と停車駅を取得
    API-->>FE: 路線と停車駅の一覧
    Staff->>FE: 内容を変更し、画像を追加・削除・並べ替え
    FE->>API: 追加画像のアップロード先を要求
    API-->>FE: アップロード先
    FE->>Storage: 追加画像をアップロード
    Staff->>FE: 保存
    FE->>API: 物件を更新
    API->>Storage: 追加画像を縮小・圧縮して保存
    API->>Storage: 削除した画像を消す
    API->>DB: 物件・最寄り駅・画像を更新
    API-->>FE: 更新完了
```

## 受け入れ基準

[update-property.feature](../features/update-property.feature)
