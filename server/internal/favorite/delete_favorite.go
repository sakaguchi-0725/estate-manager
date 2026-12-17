package favorite

import (
	"context"

	"github.com/google/uuid"
)

func (u *UseCase) DeleteFavorite(ctx context.Context, propertyID uuid.UUID) error {
	a, err := authUser(ctx)
	if err != nil {
		return err
	}
	return u.store.DeleteFavorite(ctx, a.ID, propertyID)
}
