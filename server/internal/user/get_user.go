package user

import (
	"context"

	"github.com/google/uuid"

	"github.com/sakaguchi-0725/estate-manager/server/internal/apperr"
	"github.com/sakaguchi-0725/estate-manager/server/internal/model"
)

type UserOutput struct {
	ID                 uuid.UUID
	LastName           string
	FirstName          string
	Email              string
	Phone              string
	OneTimeCodeEnabled bool
}

func newUserOutput(usr *model.User, oneTimeCodeEnabled bool) UserOutput {
	return UserOutput{
		ID:                 usr.ID,
		LastName:           usr.LastName,
		FirstName:          usr.FirstName,
		Email:              usr.Email,
		Phone:              usr.Phone,
		OneTimeCodeEnabled: oneTimeCodeEnabled,
	}
}

func (u *UseCase) GetUser(ctx context.Context) (UserOutput, error) {
	authUser, ok := model.AuthUserFromContext(ctx)
	if !ok || !authUser.Registered() {
		return UserOutput{}, apperr.Unauthorized("ログインしてください")
	}

	usr, err := u.store.GetUserByCognitoSub(ctx, authUser.CognitoSub)
	if err != nil {
		return UserOutput{}, err
	}
	acc, err := u.account.GetAccount(ctx, authUser.CognitoSub)
	if err != nil {
		return UserOutput{}, err
	}
	return newUserOutput(&usr, acc.OneTimeCodeEnabled), nil
}
