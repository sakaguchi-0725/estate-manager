package auth

import "context"

func (u *UseCase) VerifyStaffSession(ctx context.Context, in VerifySessionInput) (StaffSessionOutput, error) {
	res, err := u.staff.RespondEmailOTP(ctx, in.Email, in.Session, in.Code)
	if err != nil {
		return StaffSessionOutput{}, err
	}
	return u.continueStaffSession(ctx, "auth.VerifyStaffSession", in.Email, res)
}
