package auth

import (
	"context"

	"github.com/sakaguchi-0725/estate-manager/server/internal/model"
)

type CreateSessionInput struct {
	Email    string
	Password string
}

func (u *UseCase) CreateUserSession(ctx context.Context, in CreateSessionInput) (UserSessionOutput, error) {
	res, err := u.user.SignIn(ctx, in.Email, in.Password)
	if err != nil {
		return UserSessionOutput{}, err
	}

	switch res.Status {
	case model.Active:
		return u.completeUserSession(ctx, in.Email, res.Tokens)
	case model.CodeRequired:
		return UserSessionOutput{Status: string(res.Status), Email: in.Email, Session: res.Session}, nil
	case model.EmailVerificationRequired:
		if err := u.user.ResendConfirmationCode(ctx, in.Email); err != nil {
			return UserSessionOutput{}, err
		}
		return UserSessionOutput{Status: string(res.Status), Email: in.Email}, nil
	default:
		return UserSessionOutput{}, unexpectedStatus("auth.CreateUserSession", res.Status)
	}
}
