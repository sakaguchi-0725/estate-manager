package auth

import (
	"context"

	"github.com/sakaguchi-0725/estate-manager/server/internal/apperr"
	"github.com/sakaguchi-0725/estate-manager/server/internal/model"
)

func (u *UseCase) AuthenticateAdmin(ctx context.Context, in AuthenticateInput) (AuthenticateOutput, error) {
	sub, refreshed, err := verifyToken(ctx, u.admin, in)
	if err != nil {
		return AuthenticateOutput{}, err
	}

	adm, err := u.store.GetAdminByCognitoSub(ctx, sub)
	if err != nil {
		if apperr.IsKind(err, apperr.KindNotFound) {
			return AuthenticateOutput{}, unauthenticated()
		}
		return AuthenticateOutput{}, err
	}

	return authenticated(model.WithAuthAdmin(ctx, model.AuthAdmin{ID: adm.ID, CognitoSub: sub}), refreshed), nil
}
