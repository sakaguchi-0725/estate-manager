package auth

import "context"

type ChangeStaffSessionPasswordInput struct {
	Email       string
	NewPassword string
	Session     string
}

func (u *UseCase) ChangeStaffSessionPassword(ctx context.Context, in ChangeStaffSessionPasswordInput) (StaffSessionOutput, error) {
	res, err := u.staff.RespondNewPassword(ctx, in.Email, in.Session, in.NewPassword)
	if err != nil {
		return StaffSessionOutput{}, err
	}
	return u.continueStaffSession(ctx, "auth.ChangeStaffSessionPassword", in.Email, res)
}
