package auth

import (
	"context"

	"github.com/sakaguchi-0725/estate-manager/server/internal/model"
)

type VerifySessionInput struct {
	Email   string
	Code    string
	Session string
}

func (u *UseCase) VerifyUserSession(ctx context.Context, in VerifySessionInput) (UserSessionOutput, error) {
	res, err := u.user.RespondEmailOTP(ctx, in.Email, in.Session, in.Code)
	if err != nil {
		return UserSessionOutput{}, err
	}
	if res.Status != model.Active {
		return UserSessionOutput{}, unexpectedStatus("auth.VerifyUserSession", res.Status)
	}
	return u.completeUserSession(ctx, in.Email, res.Tokens)
}
