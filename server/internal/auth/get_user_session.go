package auth

import (
	"context"

	"github.com/sakaguchi-0725/estate-manager/server/internal/model"
)

func (u *UseCase) GetUserSession(ctx context.Context) (UserSessionOutput, error) {
	authUser, ok := model.AuthUserFromContext(ctx)
	if !ok {
		return UserSessionOutput{}, unauthenticated()
	}

	if !authUser.Registered() {
		acc, err := u.user.GetAccount(ctx, authUser.CognitoSub)
		if err != nil {
			return UserSessionOutput{}, err
		}
		return UserSessionOutput{Status: string(model.ProfileRequired), Email: acc.Email}, nil
	}

	usr, err := u.store.GetUserByCognitoSub(ctx, authUser.CognitoSub)
	if err != nil {
		return UserSessionOutput{}, err
	}
	return UserSessionOutput{Status: string(model.Active), Email: usr.Email}, nil
}
