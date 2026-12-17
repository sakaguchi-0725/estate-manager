package storeapplication

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"

	"github.com/sakaguchi-0725/estate-manager/server/internal/apperr"
	"github.com/sakaguchi-0725/estate-manager/server/internal/model"
)

func (u *UseCase) ApproveStoreApplication(ctx context.Context, id uuid.UUID) (StoreApplicationOutput, error) {
	authAdmin, ok := model.AuthAdminFromContext(ctx)
	if !ok {
		return StoreApplicationOutput{}, apperr.Unauthorized("ログインしてください")
	}

	var a model.StoreApplication
	err := u.store.WithTx(ctx, func(ctx context.Context) error {
		var err error
		a, err = u.store.GetStoreApplicationForUpdate(ctx, id)
		if err != nil {
			return err
		}
		err = a.CheckPending()
		if err != nil {
			return err
		}
		err = u.checkEmailUnused(ctx, a.ManagerEmail)
		if err != nil {
			return err
		}

		sub, err := u.auth.CreateAccount(ctx, a.ManagerEmail)
		if err != nil {
			return err
		}
		if err := u.createStore(ctx, &a, authAdmin.ID, sub); err != nil {
			if delErr := u.auth.DeleteAccount(ctx, sub); delErr != nil {
				return errors.Join(err, fmt.Errorf("storeapplication.ApproveStoreApplication: %w", delErr))
			}
			return err
		}
		return nil
	})
	if err != nil {
		return StoreApplicationOutput{}, err
	}
	return newStoreApplicationOutput(&a), nil
}

func (u *UseCase) checkEmailUnused(ctx context.Context, email string) error {
	_, err := u.store.GetStoreByStaffEmail(ctx, email)
	switch {
	case err == nil:
		return apperr.AlreadyExists("このメールアドレスは既に店舗スタッフとして登録されています")
	case apperr.IsKind(err, apperr.KindNotFound):
		return nil
	default:
		return err
	}
}

func (u *UseCase) createStore(ctx context.Context, a *model.StoreApplication, reviewerID, sub uuid.UUID) error {
	st := a.NewStore()
	st.Staffs[0].CognitoSub = sub
	if err := st.Validate(); err != nil {
		return err
	}
	if err := u.store.CreateStore(ctx, &st); err != nil {
		return err
	}

	if err := a.Approve(reviewerID, st.ID, u.now()); err != nil {
		return err
	}
	if err := a.Validate(); err != nil {
		return err
	}
	return u.store.UpdateStoreApplication(ctx, a)
}
