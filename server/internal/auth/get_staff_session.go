package auth

import (
	"context"

	"github.com/sakaguchi-0725/estate-manager/server/internal/model"
)

func (u *UseCase) GetStaffSession(ctx context.Context) (StaffSessionOutput, error) {
	authStaff, ok := model.AuthStaffFromContext(ctx)
	if !ok {
		return StaffSessionOutput{}, unauthenticated()
	}

	st, err := u.store.GetStoreByStaffCognitoSub(ctx, authStaff.CognitoSub)
	if err != nil {
		return StaffSessionOutput{}, err
	}
	staff, ok := st.StaffByCognitoSub(authStaff.CognitoSub)
	if !ok {
		return StaffSessionOutput{}, unauthenticated()
	}
	return newStaffSessionOutput(model.Active, &st, &staff), nil
}
