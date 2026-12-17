# 自店舗のスタッフを削除する

## 目的

管理責任者が自店舗の一般のスタッフを削除し、そのアカウントでログインできなくする。

## アクター

- 店舗スタッフ（管理責任者）

## 前提条件

- 管理責任者としてログインしている

## フロー

```mermaid
sequenceDiagram
    actor Manager as 管理責任者
    participant FE as 画面
    participant API as API
    participant Auth as 外部認証サービス
    participant DB as DB

    Manager->>FE: スタッフを削除
    FE->>API: スタッフを削除
    API->>Auth: アカウントを削除
    API->>DB: スタッフを削除
    API-->>FE: 削除完了
```

## 受け入れ基準

[delete-staff.feature](../features/delete-staff.feature)
