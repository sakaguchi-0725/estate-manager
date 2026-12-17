package auth

import (
	"context"

	"github.com/google/uuid"

	"github.com/sakaguchi-0725/estate-manager/server/internal/model"
)

type Store interface {
	GetUserByCognitoSub(ctx context.Context, sub uuid.UUID) (model.User, error)
	GetStoreByStaffEmail(ctx context.Context, email string) (model.Store, error)
	GetStoreByStaffCognitoSub(ctx context.Context, sub uuid.UUID) (model.Store, error)
	GetAdminByCognitoSub(ctx context.Context, sub uuid.UUID) (model.Admin, error)
}

type AuthProvider interface {
	SignUp(ctx context.Context, email, password string) error
	ConfirmSignUp(ctx context.Context, email, code string) error
	ResendConfirmationCode(ctx context.Context, email string) error
	SignIn(ctx context.Context, email, password string) (model.AuthResult, error)
	RespondNewPassword(ctx context.Context, email, session, newPassword string) (model.AuthResult, error)
	RespondEmailOTP(ctx context.Context, email, session, code string) (model.AuthResult, error)
	VerifyAccessToken(ctx context.Context, token string) (uuid.UUID, error)
	RefreshTokens(ctx context.Context, refreshToken string) (model.Tokens, error)
	SignOut(ctx context.Context, sub uuid.UUID) error
	GetAccount(ctx context.Context, sub uuid.UUID) (model.AuthAccount, error)
}

type Providers struct {
	User  AuthProvider
	Staff AuthProvider
	Admin AuthProvider
}

type UseCase struct {
	store Store
	user  AuthProvider
	staff AuthProvider
	admin AuthProvider
}

func New(s Store, p Providers) *UseCase {
	return &UseCase{store: s, user: p.User, staff: p.Staff, admin: p.Admin}
}
