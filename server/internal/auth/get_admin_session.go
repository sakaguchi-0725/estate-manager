package auth

import (
	"context"

	"github.com/sakaguchi-0725/estate-manager/server/internal/model"
)

func (u *UseCase) GetAdminSession(ctx context.Context) (AdminSessionOutput, error) {
	authAdmin, ok := model.AuthAdminFromContext(ctx)
	if !ok {
		return AdminSessionOutput{}, unauthenticated()
	}

	adm, err := u.store.GetAdminByCognitoSub(ctx, authAdmin.CognitoSub)
	if err != nil {
		return AdminSessionOutput{}, err
	}
	return AdminSessionOutput{Status: string(model.Active), Email: adm.Email}, nil
}
