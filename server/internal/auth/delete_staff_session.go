package auth

import (
	"context"

	"github.com/sakaguchi-0725/estate-manager/server/internal/model"
)

func (u *UseCase) DeleteStaffSession(ctx context.Context) error {
	authStaff, ok := model.AuthStaffFromContext(ctx)
	if !ok {
		return unauthenticated()
	}
	return u.staff.SignOut(ctx, authStaff.CognitoSub)
}
