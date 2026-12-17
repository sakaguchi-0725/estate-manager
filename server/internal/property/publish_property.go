package property

import (
	"context"

	"github.com/google/uuid"

	"github.com/sakaguchi-0725/estate-manager/server/internal/model"
)

func (u *UseCase) PublishProperty(ctx context.Context, id uuid.UUID) (AgencyPropertyOutput, error) {
	return u.changeVisibility(ctx, id, (*model.Property).Publish)
}

func (u *UseCase) changeVisibility(ctx context.Context, id uuid.UUID, change func(*model.Property) error) (AgencyPropertyOutput, error) {
	a, err := authStaff(ctx)
	if err != nil {
		return AgencyPropertyOutput{}, err
	}

	var p model.Property
	if err := u.store.WithTx(ctx, func(ctx context.Context) error {
		var err error
		p, err = u.store.GetPropertyForUpdate(ctx, id)
		if err != nil {
			return err
		}
		err = p.CheckStore(a.StoreID)
		if err != nil {
			return err
		}
		err = change(&p)
		if err != nil {
			return err
		}
		err = p.Validate()
		if err != nil {
			return err
		}
		return u.store.UpdateProperty(ctx, &p)
	}); err != nil {
		return AgencyPropertyOutput{}, err
	}
	return u.newAgencyPropertyOutput(ctx, &p)
}
