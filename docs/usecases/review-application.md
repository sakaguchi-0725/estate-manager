# 利用申請を承認・却下する

## 目的

システム管理者が利用申請を確認し、承認または却下する。  
承認すると店舗と管理責任者のアカウントを作成し、管理責任者に仮パスワードを送る。  
却下すると却下理由を管理責任者にメールで送る。

## アクター

- システム管理者

## 前提条件

- システム管理者としてログインしている

## フロー

```mermaid
sequenceDiagram
    actor Admin as システム管理者
    participant FE as 画面
    participant API as API
    participant DB as DB
    participant Auth as 外部認証サービス
    participant Mail as メール送信サービス
    actor Manager as 管理責任者

    Admin->>FE: 申請一覧を開く
    FE->>API: 申請一覧を取得（審査状態で絞り込み）
    API->>DB: 申請を取得
    API-->>FE: 申請一覧
    Admin->>FE: 申請を開く
    FE->>API: 申請を取得
    API->>DB: 申請を取得
    API-->>FE: 申請
    FE->>API: 申請一覧を取得（同じ免許権者・免許番号で絞り込み）
    API->>DB: 同じ免許番号の申請を取得
    API-->>FE: 過去の申請
    alt 承認
        Admin->>FE: 承認
        FE->>API: 承認
        API->>Auth: 管理責任者のアカウントを作成
        Auth->>Mail: 仮パスワードの送信を依頼
        Mail->>Manager: 仮パスワード
        API->>DB: 店舗・管理責任者を登録し、申請を承認として記録
    else 却下
        Admin->>FE: 却下理由を入力して却下
        FE->>API: 却下
        API->>DB: 申請を却下として記録
        API->>Mail: 却下通知の送信を依頼
        Mail->>Manager: 却下理由
    end
    API-->>FE: 審査完了
```

## 受け入れ基準

[review-application.feature](../features/review-application.feature)
