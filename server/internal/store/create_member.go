package store

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"

	"github.com/sakaguchi-0725/estate-manager/server/internal/apperr"
	"github.com/sakaguchi-0725/estate-manager/server/internal/model"
)

type CreateMemberInput struct {
	LastName  string
	FirstName string
	Email     string
}

func (u *UseCase) CreateMember(ctx context.Context, in CreateMemberInput) (MemberOutput, error) {
	a, err := authManager(ctx)
	if err != nil {
		return MemberOutput{}, err
	}

	var out MemberOutput
	if err := u.store.WithTx(ctx, func(ctx context.Context) error {
		st, err := u.store.GetStoreForUpdate(ctx, a.StoreID)
		if err != nil {
			return err
		}
		err = u.checkEmailUnused(ctx, in.Email)
		if err != nil {
			return err
		}

		sub, err := u.auth.CreateAccount(ctx, in.Email)
		if err != nil {
			return err
		}
		out, err = u.addStaff(ctx, &st, sub, in)
		if err != nil {
			if delErr := u.auth.DeleteAccount(ctx, sub); delErr != nil {
				return errors.Join(err, fmt.Errorf("store.CreateMember: %w", delErr))
			}
			return err
		}
		return nil
	}); err != nil {
		return MemberOutput{}, err
	}
	return out, nil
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

func (u *UseCase) addStaff(ctx context.Context, st *model.Store, sub uuid.UUID, in CreateMemberInput) (MemberOutput, error) {
	st.AddStaff(sub, in.LastName, in.FirstName, in.Email)
	if err := st.Validate(); err != nil {
		return MemberOutput{}, err
	}
	if err := u.store.UpdateStore(ctx, st); err != nil {
		return MemberOutput{}, err
	}
	added, ok := st.StaffByCognitoSub(sub)
	if !ok {
		return MemberOutput{}, fmt.Errorf("store.CreateMember: added staff not found")
	}
	return newMemberOutput(&added), nil
}
