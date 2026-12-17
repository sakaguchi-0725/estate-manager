package favorite

import (
	"context"

	"github.com/google/uuid"

	"github.com/sakaguchi-0725/estate-manager/server/internal/apperr"
	"github.com/sakaguchi-0725/estate-manager/server/internal/model"
)

type CreateFavoriteOutput struct {
	Favorite FavoriteOutput
	Created  bool
}

func (u *UseCase) CreateFavorite(ctx context.Context, propertyID uuid.UUID) (CreateFavoriteOutput, error) {
	a, err := authUser(ctx)
	if err != nil {
		return CreateFavoriteOutput{}, err
	}

	p, err := u.store.GetProperty(ctx, propertyID)
	if err != nil {
		return CreateFavoriteOutput{}, err
	}

	f, err := u.store.GetFavorite(ctx, a.ID, propertyID)
	created := false
	switch {
	case err == nil:
	case apperr.IsKind(err, apperr.KindNotFound):
		f, err = model.NewFavorite(a.ID, &p)
		if err != nil {
			return CreateFavoriteOutput{}, err
		}
		err = u.store.CreateFavorite(ctx, &f)
		if err != nil {
			return CreateFavoriteOutput{}, err
		}
		created = true
	default:
		return CreateFavoriteOutput{}, err
	}

	out, err := u.newFavoriteOutputs(ctx, []model.Favorite{f}, []model.Property{p})
	if err != nil {
		return CreateFavoriteOutput{}, err
	}
	return CreateFavoriteOutput{Favorite: out[0], Created: created}, nil
}
