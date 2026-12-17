package auth

import (
	"context"

	"github.com/sakaguchi-0725/estate-manager/server/internal/model"
)

func (u *UseCase) DeleteUserSession(ctx context.Context) error {
	authUser, ok := model.AuthUserFromContext(ctx)
	if !ok {
		return unauthenticated()
	}
	return u.user.SignOut(ctx, authUser.CognitoSub)
}
