package auth

import "context"

func (u *UseCase) CreateAdminSession(ctx context.Context, in CreateSessionInput) (AdminSessionOutput, error) {
	res, err := u.admin.SignIn(ctx, in.Email, in.Password)
	if err != nil {
		return AdminSessionOutput{}, err
	}
	return u.continueAdminSession(ctx, "auth.CreateAdminSession", in.Email, res)
}
