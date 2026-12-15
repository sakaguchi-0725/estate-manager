# 0002 context にはログイン中の利用者の ID と認可に要る項目だけを入れる

## 決定

- ミドルウェアがトークンの `sub` で DB から利用者を引き、見つからなければ 401 を返す
- context には利用者の種別ごとに次の項目だけを持つ型を入れる。model の `User` / `Staff` / `Admin` は入れない
  - 一般ユーザー: `ID`, `CognitoSub`
  - 店舗スタッフ: `ID`, `CognitoSub`, `StoreID`, `Role`
  - 管理者: `ID`, `CognitoSub`
- 値は `echo.Context` ではなくリクエストの `context.Context` に入れる

## 理由

- 氏名・お気に入りなどは使うユースケースが限られる。毎リクエストで全項目を読むのは無駄で、context の値が古いまま更新処理に使われるおそれもある
- 店舗スタッフは、自店舗のデータか・管理責任者かの判定がほぼ全 API で要るため、`StoreID` と `Role` も持たせる
- strict handler はユースケースに `ctx.Request().Context()` を渡す。`echo.Context` に入れるとユースケースから読めない
- DB の ID をトークンのクレームに入れれば DB を引かずに済むが、Cognito のトークン生成前 Lambda が要る。削除済みの利用者を弾くためにも DB を引く

## 影響

- 認証が要るリクエストごとに DB を1回引く
- 氏名などが要るユースケースは、context の `ID` で利用者を引き直す
