package store

import (
	"context"

	"github.com/google/uuid"
)

func (u *UseCase) DeleteMember(ctx context.Context, id uuid.UUID) error {
	a, err := authManager(ctx)
	if err != nil {
		return err
	}

	return u.store.WithTx(ctx, func(ctx context.Context) error {
		st, err := u.store.GetStoreForUpdate(ctx, a.StoreID)
		if err != nil {
			return err
		}
		removed, err := st.RemoveStaff(id)
		if err != nil {
			return err
		}
		err = st.Validate()
		if err != nil {
			return err
		}
		err = u.store.UpdateStore(ctx, &st)
		if err != nil {
			return err
		}
		return u.auth.DeleteAccount(ctx, removed.CognitoSub)
	})
}
