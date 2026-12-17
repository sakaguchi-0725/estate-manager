package auth

import (
	"context"

	"github.com/sakaguchi-0725/estate-manager/server/internal/apperr"
	"github.com/sakaguchi-0725/estate-manager/server/internal/model"
)

type AuthenticateUserInput struct {
	AuthenticateInput
	AllowUnregistered bool
}

func (u *UseCase) AuthenticateUser(ctx context.Context, in AuthenticateUserInput) (AuthenticateOutput, error) {
	sub, refreshed, err := verifyToken(ctx, u.user, in.AuthenticateInput)
	if err != nil {
		return AuthenticateOutput{}, err
	}

	authUser := model.AuthUser{CognitoSub: sub}
	usr, err := u.store.GetUserByCognitoSub(ctx, sub)
	switch {
	case err == nil:
		authUser.ID = usr.ID
	case apperr.IsKind(err, apperr.KindNotFound) && in.AllowUnregistered:
	case apperr.IsKind(err, apperr.KindNotFound):
		return AuthenticateOutput{}, unauthenticated()
	default:
		return AuthenticateOutput{}, err
	}

	return authenticated(model.WithAuthUser(ctx, authUser), refreshed), nil
}
