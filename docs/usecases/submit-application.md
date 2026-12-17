# 店舗として利用を申請する

## 目的

店舗がログインせずに、店舗・宅建業の免許番号・管理責任者を送って利用を申請する。

## アクター

- 店舗スタッフ（管理責任者）

## 前提条件

- なし

## フロー

```mermaid
sequenceDiagram
    actor Manager as 管理責任者
    participant FE as 画面
    participant API as API
    participant DB as DB

    Manager->>FE: 店舗・免許番号・管理責任者を入力して申請
    FE->>API: 利用を申請
    API->>DB: 申請を審査中として記録
    API-->>FE: 受付完了
```

## 受け入れ基準

[submit-application.feature](../features/submit-application.feature)
