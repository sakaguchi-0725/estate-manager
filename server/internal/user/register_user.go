package user

import (
	"context"

	"github.com/sakaguchi-0725/estate-manager/server/internal/apperr"
	"github.com/sakaguchi-0725/estate-manager/server/internal/model"
)

type RegisterUserInput struct {
	LastName  string
	FirstName string
	Phone     string
}

func (u *UseCase) RegisterUser(ctx context.Context, in RegisterUserInput) (UserOutput, error) {
	authUser, ok := model.AuthUserFromContext(ctx)
	if !ok {
		return UserOutput{}, apperr.Unauthorized("ログインしてください")
	}
	if authUser.Registered() {
		return UserOutput{}, apperr.Conflict("氏名・電話番号は登録済みです")
	}

	acc, err := u.account.GetAccount(ctx, authUser.CognitoSub)
	if err != nil {
		return UserOutput{}, err
	}

	usr := model.User{
		CognitoSub: authUser.CognitoSub,
		LastName:   in.LastName,
		FirstName:  in.FirstName,
		Email:      acc.Email,
		Phone:      in.Phone,
	}
	if err := usr.Validate(); err != nil {
		return UserOutput{}, err
	}
	if err := u.store.CreateUser(ctx, &usr); err != nil {
		return UserOutput{}, err
	}

	return newUserOutput(&usr, acc.OneTimeCodeEnabled), nil
}
