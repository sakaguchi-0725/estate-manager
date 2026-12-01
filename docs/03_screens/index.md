# 画面一覧

## 画面遷移図

- 青: 画面
- 黄（点線）: モーダル

### ゲスト・ユーザー

```plantuml
@startuml
left to right direction
skinparam roundCorner 15
skinparam rectangle {
  BackgroundColor #E3F2FD
  BorderColor #1565C0
}
skinparam rectangle<<モーダル>> {
  BackgroundColor #FFF8E1
  BorderColor #F9A825
  BorderStyle dashed
}
hide stereotype

rectangle "SC-01 物件検索" as SC01
rectangle "SC-02 物件詳細" as SC02
rectangle "SC-03 閲覧履歴" as SC03
rectangle "SC-04 お気に入り一覧" as SC04
rectangle "SC-05 ユーザーログイン・登録" as SC05
rectangle "MD-01 問い合わせ" <<モーダル>> as MD01
rectangle "MD-02 ログイン誘導" <<モーダル>> as MD02

SC01 --> SC02
SC01 --> SC03
SC01 --> SC04
SC03 --> SC02
SC04 --> SC02
SC02 --> MD01
SC02 --> MD02
MD02 --> SC05
SC05 --> SC01
@enduml
```

### 店舗スタッフ

```plantuml
@startuml
left to right direction
skinparam roundCorner 15
skinparam rectangle {
  BackgroundColor #E3F2FD
  BorderColor #1565C0
}
skinparam rectangle<<モーダル>> {
  BackgroundColor #FFF8E1
  BorderColor #F9A825
  BorderStyle dashed
}
hide stereotype

rectangle "SC-06 利用申請" as SC06
rectangle "SC-07 初回パスワード変更" as SC07
rectangle "SC-08 店舗スタッフログイン" as SC08
rectangle "SC-09 物件一覧" as SC09
rectangle "SC-10 物件登録・編集" as SC10
rectangle "SC-11 問い合わせ一覧" as SC11
rectangle "SC-12 スタッフ一覧" as SC12
rectangle "MD-03 公開状態切替確認" <<モーダル>> as MD03
rectangle "MD-04 問い合わせ詳細" <<モーダル>> as MD04
rectangle "MD-05 スタッフ追加" <<モーダル>> as MD05
rectangle "MD-06 スタッフ削除確認" <<モーダル>> as MD06

SC08 --> SC07
SC07 --> SC09
SC08 --> SC09
SC09 --> SC10
SC09 --> MD03
SC09 --> SC11
SC09 --> SC12
SC11 --> MD04
SC12 --> MD05
SC12 --> MD06
@enduml
```

- SC-06 はログインせずに開く

### システム管理者

```plantuml
@startuml
left to right direction
skinparam roundCorner 15
skinparam rectangle {
  BackgroundColor #E3F2FD
  BorderColor #1565C0
}
skinparam rectangle<<モーダル>> {
  BackgroundColor #FFF8E1
  BorderColor #F9A825
  BorderStyle dashed
}
hide stereotype

rectangle "SC-13 システム管理者ログイン" as SC13
rectangle "SC-14 利用申請一覧" as SC14
rectangle "SC-15 利用申請詳細" as SC15
rectangle "MD-07 承認確認" <<モーダル>> as MD07
rectangle "MD-08 却下" <<モーダル>> as MD08

SC13 --> SC14
SC14 --> SC15
SC15 --> MD07
SC15 --> MD08
@enduml
```

## 共通ヘッダー

### ゲスト・ユーザー

SC-01〜SC-05 の上部に表示する。SP では右端のメニューに収める。

| 操作 | 表示条件 | 結果 |
|---|---|---|
| サイト名を押す | 常に | SC-01 物件検索へ遷移する |
| 閲覧履歴を押す | 常に | SC-03 閲覧履歴へ遷移する |
| お気に入りを押す | ログイン中 | SC-04 お気に入り一覧へ遷移する |
| ログインを押す | 未ログイン | SC-05 ユーザーログイン・登録へ遷移する |
| ログアウトを押す | ログイン中 | ログアウトし、SC-01 物件検索へ遷移する |

### 店舗スタッフ

SC-09〜SC-12 の上部に店舗名・氏名・ログアウトを、左にメニューを表示する。

| 操作 | 表示条件 | 結果 |
|---|---|---|
| 物件一覧を押す | 常に | SC-09 物件一覧へ遷移する |
| 問い合わせ一覧を押す | 常に | SC-11 問い合わせ一覧へ遷移する |
| スタッフ一覧を押す | 管理責任者 | SC-12 スタッフ一覧へ遷移する |
| ログアウトを押す | 常に | ログアウトし、SC-08 店舗スタッフログインへ遷移する |

### システム管理者

SC-14・SC-15 の上部に表示する。

| 操作 | 結果 |
|---|---|
| 利用申請一覧を押す | SC-14 利用申請一覧へ遷移する |
| ログアウトを押す | ログアウトし、SC-13 システム管理者ログインへ遷移する |

## 画面

| ID | 画面 | 利用者 | ユースケース |
|---|---|---|---|
| [SC-01](SC-01-property-search.md) | 物件検索 | ゲスト・ユーザー | UC-01 |
| [SC-02](SC-02-property-detail.md) | 物件詳細 | ゲスト・ユーザー | UC-02, UC-06 |
| [SC-03](SC-03-view-history.md) | 閲覧履歴 | ゲスト・ユーザー | UC-03 |
| [SC-04](SC-04-favorites.md) | お気に入り一覧 | ユーザー | UC-07 |
| [SC-05](SC-05-user-login.md) | ユーザーログイン・登録 | ゲスト・ユーザー | UC-15, UC-16 |
| [SC-06](SC-06-application.md) | 利用申請 | 店舗スタッフ（管理責任者） | UC-11 |
| [SC-07](SC-07-initial-password.md) | 初回パスワード変更 | 店舗スタッフ | UC-17 |
| [SC-08](SC-08-staff-login.md) | 店舗スタッフログイン | 店舗スタッフ | UC-17 |
| [SC-09](SC-09-property-list.md) | 物件一覧 | 店舗スタッフ | UC-08, UC-09, UC-10 |
| [SC-10](SC-10-property-form.md) | 物件登録・編集 | 店舗スタッフ | UC-08, UC-09 |
| [SC-11](SC-11-inquiry-list.md) | 問い合わせ一覧 | 店舗スタッフ | UC-05 |
| [SC-12](SC-12-staff-list.md) | スタッフ一覧 | 店舗スタッフ（管理責任者） | UC-13, UC-14 |
| [SC-13](SC-13-admin-login.md) | システム管理者ログイン | システム管理者 | UC-18 |
| [SC-14](SC-14-application-list.md) | 利用申請一覧 | システム管理者 | UC-12 |
| [SC-15](SC-15-application-detail.md) | 利用申請詳細 | システム管理者 | UC-12 |

## モーダル

| ID | モーダル | 開く画面 | ユースケース |
|---|---|---|---|
| MD-01 | 問い合わせ | [SC-02](SC-02-property-detail.md) | UC-04 |
| MD-02 | ログイン誘導 | [SC-02](SC-02-property-detail.md) | UC-06 |
| MD-03 | 公開状態切替確認 | [SC-09](SC-09-property-list.md) | UC-10 |
| MD-04 | 問い合わせ詳細 | [SC-11](SC-11-inquiry-list.md) | UC-05 |
| MD-05 | スタッフ追加 | [SC-12](SC-12-staff-list.md) | UC-13 |
| MD-06 | スタッフ削除確認 | [SC-12](SC-12-staff-list.md) | UC-14 |
| MD-07 | 承認確認 | [SC-15](SC-15-application-detail.md) | UC-12 |
| MD-08 | 却下 | [SC-15](SC-15-application-detail.md) | UC-12 |
