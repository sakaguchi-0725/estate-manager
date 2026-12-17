package auth

import (
	"context"

	"github.com/sakaguchi-0725/estate-manager/server/internal/model"
)

func (u *UseCase) DeleteAdminSession(ctx context.Context) error {
	authAdmin, ok := model.AuthAdminFromContext(ctx)
	if !ok {
		return unauthenticated()
	}
	return u.admin.SignOut(ctx, authAdmin.CognitoSub)
}
