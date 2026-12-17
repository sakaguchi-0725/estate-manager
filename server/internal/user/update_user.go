package user

import (
	"context"

	"github.com/sakaguchi-0725/estate-manager/server/internal/apperr"
	"github.com/sakaguchi-0725/estate-manager/server/internal/model"
)

type UpdateUserInput struct {
	OneTimeCodeEnabled *bool
}

func (u *UseCase) UpdateUser(ctx context.Context, in UpdateUserInput) (UserOutput, error) {
	authUser, ok := model.AuthUserFromContext(ctx)
	if !ok || !authUser.Registered() {
		return UserOutput{}, apperr.Unauthorized("ログインしてください")
	}

	if in.OneTimeCodeEnabled != nil {
		if err := u.account.SetOneTimeCode(ctx, authUser.CognitoSub, *in.OneTimeCodeEnabled); err != nil {
			return UserOutput{}, err
		}
	}
	return u.GetUser(ctx)
}
