package property

import (
	"context"

	"github.com/google/uuid"
)

func (u *UseCase) GetStoreProperty(ctx context.Context, id uuid.UUID) (AgencyPropertyOutput, error) {
	a, err := authStaff(ctx)
	if err != nil {
		return AgencyPropertyOutput{}, err
	}

	p, err := u.store.GetProperty(ctx, id)
	if err != nil {
		return AgencyPropertyOutput{}, err
	}
	if err := p.CheckStore(a.StoreID); err != nil {
		return AgencyPropertyOutput{}, err
	}
	return u.newAgencyPropertyOutput(ctx, &p)
}
