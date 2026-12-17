package auth

import (
	"context"

	"github.com/sakaguchi-0725/estate-manager/server/internal/apperr"
	"github.com/sakaguchi-0725/estate-manager/server/internal/model"
)

func (u *UseCase) AuthenticateStaff(ctx context.Context, in AuthenticateInput) (AuthenticateOutput, error) {
	sub, refreshed, err := verifyToken(ctx, u.staff, in)
	if err != nil {
		return AuthenticateOutput{}, err
	}

	st, err := u.store.GetStoreByStaffCognitoSub(ctx, sub)
	if err != nil {
		if apperr.IsKind(err, apperr.KindNotFound) {
			return AuthenticateOutput{}, unauthenticated()
		}
		return AuthenticateOutput{}, err
	}
	staff, ok := st.StaffByCognitoSub(sub)
	if !ok {
		return AuthenticateOutput{}, unauthenticated()
	}

	return authenticated(model.WithAuthStaff(ctx, model.AuthStaff{
		ID:         staff.ID,
		CognitoSub: sub,
		StoreID:    st.ID,
		Role:       staff.Role,
	}), refreshed), nil
}
