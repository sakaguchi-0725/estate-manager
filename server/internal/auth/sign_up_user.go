package auth

import "context"

type SignUpUserInput struct {
	Email    string
	Password string
}

type SignUpUserOutput struct {
	Email string
}

func (u *UseCase) SignUpUser(ctx context.Context, in SignUpUserInput) (SignUpUserOutput, error) {
	if err := u.user.SignUp(ctx, in.Email, in.Password); err != nil {
		return SignUpUserOutput{}, err
	}
	return SignUpUserOutput{Email: in.Email}, nil
}
