package storeapplication

import (
	"context"

	"github.com/google/uuid"
)

func (u *UseCase) GetStoreApplication(ctx context.Context, id uuid.UUID) (StoreApplicationOutput, error) {
	a, err := u.store.GetStoreApplication(ctx, id)
	if err != nil {
		return StoreApplicationOutput{}, err
	}
	return newStoreApplicationOutput(&a), nil
}
