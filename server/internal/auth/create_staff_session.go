package auth

import "context"

func (u *UseCase) CreateStaffSession(ctx context.Context, in CreateSessionInput) (StaffSessionOutput, error) {
	res, err := u.staff.SignIn(ctx, in.Email, in.Password)
	if err != nil {
		return StaffSessionOutput{}, err
	}
	return u.continueStaffSession(ctx, "auth.CreateStaffSession", in.Email, res)
}
