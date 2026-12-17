# 自店舗のスタッフを追加する

## 目的

管理責任者が自店舗のスタッフを確認し、一般のスタッフとして追加する。  
追加したスタッフのアカウントを作成し、仮パスワードを送る。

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
    participant Mail as メール送信サービス
    participant DB as DB
    actor Staff as 追加したスタッフ

    Manager->>FE: スタッフ一覧を開く
    FE->>API: スタッフ一覧を取得
    API->>DB: 自店舗のスタッフを取得
    API-->>FE: スタッフ一覧
    Manager->>FE: 姓・名・メールアドレスを入力して追加
    FE->>API: スタッフを追加
    API->>Auth: アカウントを作成
    Auth->>Mail: 仮パスワードの送信を依頼
    Mail->>Staff: 仮パスワード
    API->>DB: 一般のスタッフとして登録
    API-->>FE: 追加完了
```

## 受け入れ基準

[add-staff.feature](../features/add-staff.feature)
