package auth

import "context"

func (u *UseCase) VerifyAdminSession(ctx context.Context, in VerifySessionInput) (AdminSessionOutput, error) {
	res, err := u.admin.RespondEmailOTP(ctx, in.Email, in.Session, in.Code)
	if err != nil {
		return AdminSessionOutput{}, err
	}
	return u.continueAdminSession(ctx, "auth.VerifyAdminSession", in.Email, res)
}
