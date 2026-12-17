# 物件の公開状態を切り替える

## 目的

店舗スタッフが自店舗の物件を公開または非公開に切り替える。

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
    participant DB as DB

    Staff->>FE: 公開・非公開を切り替え
    FE->>API: 公開状態を変更
    API->>DB: 公開状態を更新
    API-->>FE: 変更完了
```

## 受け入れ基準

[toggle-property-visibility.feature](../features/toggle-property-visibility.feature)
