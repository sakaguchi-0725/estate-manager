package store

import (
	"context"

	"github.com/google/uuid"

	"github.com/sakaguchi-0725/estate-manager/server/internal/apperr"
	"github.com/sakaguchi-0725/estate-manager/server/internal/model"
)

type Store interface {
	GetStore(ctx context.Context, id uuid.UUID) (model.Store, error)
	GetStoreForUpdate(ctx context.Context, id uuid.UUID) (model.Store, error)
	GetStoreByStaffEmail(ctx context.Context, email string) (model.Store, error)
	UpdateStore(ctx context.Context, s *model.Store) error
	WithTx(ctx context.Context, fn func(ctx context.Context) error) error
}

type AuthProvider interface {
	CreateAccount(ctx context.Context, email string) (uuid.UUID, error)
	DeleteAccount(ctx context.Context, sub uuid.UUID) error
}

type UseCase struct {
	store Store
	auth  AuthProvider
}

func New(s Store, a AuthProvider) *UseCase {
	return &UseCase{store: s, auth: a}
}

type MemberOutput struct {
	ID        uuid.UUID
	LastName  string
	FirstName string
	Email     string
	Role      string
}

func newMemberOutput(s *model.Staff) MemberOutput {
	return MemberOutput{
		ID:        s.ID,
		LastName:  s.LastName,
		FirstName: s.FirstName,
		Email:     s.Email,
		Role:      string(s.Role),
	}
}

func authManager(ctx context.Context) (model.AuthStaff, error) {
	a, ok := model.AuthStaffFromContext(ctx)
	if !ok {
		return model.AuthStaff{}, apperr.Unauthorized("ログインしてください")
	}
	if err := a.CheckManager(); err != nil {
		return model.AuthStaff{}, err
	}
	return a, nil
}
