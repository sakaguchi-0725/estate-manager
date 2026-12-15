# コーディング規約

## 命名

- ファイル名は snake_case（`create_user.go`・`store_application.go`）
- パッケージ名は小文字1語。`_` や大文字を使わない（`storeapplication`）
- 頭字語は大文字でそろえる（`ID`・`URL`・`HTTP`）。生成コードの命名はそのまま使う
- パッケージ名と重ねない（`user.UserStore` ではなく `user.Store`）
- `context.Context` は第1引数、`error` は最後の戻り値
- スコープが短い引数・変数は短くする（`func New(s Store, a AuthProvider)`）。構造体のフィールドのように長く使うものは省略しない

## コメント

書かない。ユーザーから指示されたものだけ書く。

## エラー

### apperr

クライアント起因のエラー（4xx）は `internal/apperr` のコンストラクタで作る。

- レスポンスの `code` は `docs/api/components/error.yml` の `ErrorCode` と一致させる。既定のコードと違う場合は `WithCode()` で指定する
- メッセージは利用者に表示する文言。平易な日本語で書く

### 追跡情報

操作名を付けるのは内部エラー（500）だけ。4xx はログに出さないため付けない。

- 下位のエラーを包む: `fmt.Errorf("postgres.GetUser: %w", err)`
- ユースケース・ハンドラーは受け取ったエラーをそのまま返す。二重に包まない

### 判定

- `errors.Is`・`errors.As` で判定する。`==` や型アサーションで比べない
- Echo v5 の `echo.ErrNotFound` などは `*echo.HTTPError` ではない。ステータスは `echo.StatusCode(err)` で取り出す

## 外部 SDK

- メソッド名・引数・戻り値・エラー型を推測で書かない
- `go doc` かモジュールのソースで確認してから書く

## テスト

- パッケージ外テスト（`package user_test`）で書く
- `model` の単体テストは `t.Run` のテーブル駆動で正常系・異常系をまとめる
- テスト名は「正常系: 〜できる」「異常系: 〜のとき〜になる」（`model` の単体テスト）

### ステップ実装（インテグレーションテスト）

- feature のシナリオがテストになる。シナリオ名がそのままサブテスト名になる
- `initialize<UseCase>(sc *godog.ScenarioContext)` で、シナリオごとの状態を持つ構造体を作り、ステップを `sc.Given`・`sc.When`・`sc.Then` で登録する
- 正規表現は `^` と `$` で囲み、文言全体に一致させる
- Given はデータを用意する。When は API を呼ぶ。Then はレスポンスと DB の状態を検証する
- アサーションには `godog.T(ctx)` を渡す
- 何も検証しない Then、何もしない Given・When を書かない
- スキップしない（`godog.ErrSkip`・`Skip` は失敗として扱われる）
- 検証はレスポンスと DB の状態で行う。mock の呼び出し回数は、結果に現れない副作用（二重送信の防止など）を保証するときだけ見る
- レスポンスは「ステータスコード → OpenAPI 仕様との整合 → ボディ」の順に検証する
- 後続の検証が意味をなさない前提条件は `require`、それ以外は `assert` を使う
- 標準・外部パッケージの機能を再テストしない

### mock

Provider の mock は、メソッドごとに関数フィールド（`<Method>Fn`）を持ち、本体はそこへ委譲するだけにする。

```go
type MailProvider struct {
	SendFn func(ctx context.Context, to, subject, body string) error
}

func (m *MailProvider) Send(ctx context.Context, to, subject, body string) error {
	return m.SendFn(ctx, to, subject, body)
}
```

- 既定値を持たせない。そのメソッドを呼ぶテストで `Fn` を設定する
- サーバーと mock は `TestMain` で1回だけ作る
