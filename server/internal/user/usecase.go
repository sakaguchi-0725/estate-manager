package user

import (
	"context"

	"github.com/google/uuid"

	"github.com/sakaguchi-0725/estate-manager/server/internal/model"
)

type Store interface {
	GetUserByCognitoSub(ctx context.Context, sub uuid.UUID) (model.User, error)
	CreateUser(ctx context.Context, u *model.User) error
}

type AccountProvider interface {
	GetAccount(ctx context.Context, sub uuid.UUID) (model.AuthAccount, error)
	SetOneTimeCode(ctx context.Context, sub uuid.UUID, enabled bool) error
}

type UseCase struct {
	store   Store
	account AccountProvider
}

func New(s Store, a AccountProvider) *UseCase {
	return &UseCase{store: s, account: a}
}
