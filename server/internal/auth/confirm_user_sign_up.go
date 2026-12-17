package auth

import "context"

type ConfirmUserSignUpInput struct {
	Email string
	Code  string
}

func (u *UseCase) ConfirmUserSignUp(ctx context.Context, in ConfirmUserSignUpInput) error {
	return u.user.ConfirmSignUp(ctx, in.Email, in.Code)
}
