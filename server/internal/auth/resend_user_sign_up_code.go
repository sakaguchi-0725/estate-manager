package auth

import "context"

type ResendUserSignUpCodeInput struct {
	Email string
}

func (u *UseCase) ResendUserSignUpCode(ctx context.Context, in ResendUserSignUpCodeInput) error {
	return u.user.ResendConfirmationCode(ctx, in.Email)
}
