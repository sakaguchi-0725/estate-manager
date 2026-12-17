# 良い例・悪い例

形を示すための例。フィールド・メッセージ・生成コードの型名は、ドキュメントと生成されたファイルに合わせる。

## ユースケース

### パッケージの構造体

ドメインパッケージごとに1つ。`usecase.go` に `Store`・Provider の interface と一緒に置く。依存をまとめて持ち、ユースケースはそのメソッドにする。

```go
package user

type UseCase struct {
	store Store
	auth  AuthProvider
}

func New(s Store, a AuthProvider) *UseCase {
	return &UseCase{store: s, auth: a}
}
```

```go
// NG ユースケースごとに構造体とコンストラクタを作る
type UpdateUser struct {
	store Store
}

func NewUpdateUser(s Store) *UpdateUser
```

### 更新

```go
package user

type UpdateUserInput struct {
	OneTimeCodeEnabled *bool
}

type UpdateUserOutput struct {
	ID                 uuid.UUID
	LastName           string
	FirstName          string
	Email              string
	Phone              string
	OneTimeCodeEnabled bool
}

func (u *UseCase) UpdateUser(ctx context.Context, in UpdateUserInput) (UpdateUserOutput, error) {
	authUser, ok := model.AuthUserFromContext(ctx)
	if !ok {
		return UpdateUserOutput{}, apperr.Unauthorized("ログインしてください")
	}

	usr, err := u.store.GetUser(ctx, authUser.ID)
	if err != nil {
		return UpdateUserOutput{}, err
	}

	if in.OneTimeCodeEnabled != nil {
		usr.OneTimeCodeEnabled = *in.OneTimeCodeEnabled
	}

	if err := usr.Validate(); err != nil {
		return UpdateUserOutput{}, err
	}

	if err := u.store.UpdateUser(ctx, &usr); err != nil {
		return UpdateUserOutput{}, err
	}

	return UpdateUserOutput{
		ID:                 usr.ID,
		LastName:           usr.LastName,
		FirstName:          usr.FirstName,
		Email:              usr.Email,
		Phone:              usr.Phone,
		OneTimeCodeEnabled: usr.OneTimeCodeEnabled,
	}, nil
}
```

```go
// NG model の型を返す
func (u *UseCase) UpdateUser(ctx context.Context, in UpdateUserInput) (model.User, error)

// NG 集約を取得せず、リクエストの値をそのまま保存する
return u.store.UpdateUserOneTimeCode(ctx, authUser.ID, *in.OneTimeCodeEnabled)
```

### トランザクション

複数の集約の更新と外部サービスの呼び出しを1つにまとめる。外部サービスを最後に呼ぶと、失敗したときに DB の変更も戻る。

```go
err = u.store.WithTx(ctx, func(ctx context.Context) error {
	if err := u.store.UpdateStoreApplication(ctx, &app); err != nil {
		return err
	}
	if err := u.store.CreateStore(ctx, &newStore); err != nil {
		return err
	}
	return u.auth.CreateUser(ctx, email)
})
```

## Store

```go
// OK 引数・戻り値は集約（model の型）をまるごと使う。メソッド名に集約名を含める
type Store interface {
	GetStoreApplication(ctx context.Context, id uuid.UUID) (model.StoreApplication, error)
	UpdateStoreApplication(ctx context.Context, a *model.StoreApplication) error
	CreateStore(ctx context.Context, s *model.Store) error
	WithTx(ctx context.Context, fn func(ctx context.Context) error) error
}

// NG 部分更新
UpdateStoreApplicationStatus(ctx context.Context, id uuid.UUID, status model.StoreApplicationStatus) error

// NG 集約の一部だけを返す
GetStoreName(ctx context.Context, id uuid.UUID) (string, error)

// NG 集約名がない。他パッケージの Create と衝突する
Create(ctx context.Context, s *model.Store) error

// NG 1パッケージに複数の interface
type StoreApplicationStore interface { ... }
type StoreStore interface { ... }
```

## Provider

```go
// NG 役割がない
type Provider interface { ... }

// OK 役割で名付ける。1種類でも同じ
type AuthProvider interface { ... }
type MailProvider interface { ... }

// NG interface 名にサービス名
type CognitoProvider interface { ... }

// NG メソッド名にサービス名
SendSESMail(ctx context.Context, to, subject, body string) error
```

## internal/http

### ハンドラー

```go
package http

type UserUseCase interface {
	GetUser(ctx context.Context) (user.GetUserOutput, error)
	UpdateUser(ctx context.Context, in user.UpdateUserInput) (user.UpdateUserOutput, error)
}

type UserHandler struct {
	uc UserUseCase
}

func NewUserHandler(uc UserUseCase) *UserHandler {
	return &UserHandler{uc: uc}
}

func (h *UserHandler) UpdateUser(ctx context.Context, req UpdateUserRequestObject) (UpdateUserResponseObject, error) {
	out, err := h.uc.UpdateUser(ctx, user.UpdateUserInput{
		OneTimeCodeEnabled: req.Body.OneTimeCodeEnabled,
	})
	if err != nil {
		return nil, err
	}

	return UpdateUser200JSONResponse{
		Id:                 out.ID,
		LastName:           out.LastName,
		FirstName:          out.FirstName,
		Email:              openapi_types.Email(out.Email),
		Phone:              out.Phone,
		OneTimeCodeEnabled: out.OneTimeCodeEnabled,
	}, nil
}
```

```go
// NG ハンドラーで業務ルールを検証する
if req.Body.LastName == "" { ... }

// NG model を import する
import "github.com/sakaguchi-0725/estate-manager/server/internal/model"
```

### Handlers

```go
type Handlers struct {
	*UserHandler
	*PropertyHandler
	*StoreApplicationHandler
}

var _ StrictServerInterface = (*Handlers)(nil)
```

### Server

```go
srv, err := http.NewServer(cfg.Port)
if err != nil {
	return err
}
srv.Routes(&http.Handlers{
	PropertyHandler: http.NewPropertyHandler(property.New(db, cfg.ImageBaseURL)),
})
return srv.Run(ctx)
```

## エラーの追跡情報

```go
// NG ユースケースで二重に包む
usr, err := u.store.GetUser(ctx, authUser.ID)
if err != nil {
	return UpdateUserOutput{}, fmt.Errorf("user.UpdateUser: %w", err)
}
```
