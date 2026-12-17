package favorite

import (
	"context"

	"github.com/google/uuid"

	"github.com/sakaguchi-0725/estate-manager/server/internal/model"
)

type ListFavoritesInput struct {
	Page     *int
	PageSize *int
}

type ListFavoritesOutput struct {
	Favorites []FavoriteOutput
	TotalSize int
}

func (u *UseCase) ListFavorites(ctx context.Context, in ListFavoritesInput) (ListFavoritesOutput, error) {
	a, err := authUser(ctx)
	if err != nil {
		return ListFavoritesOutput{}, err
	}

	favs, total, err := u.store.ListFavorites(ctx, a.ID, model.NewPagination(in.Page, in.PageSize))
	if err != nil {
		return ListFavoritesOutput{}, err
	}
	if len(favs) == 0 {
		return ListFavoritesOutput{Favorites: []FavoriteOutput{}, TotalSize: total}, nil
	}

	ids := make([]uuid.UUID, len(favs))
	for i, f := range favs {
		ids[i] = f.PropertyID
	}
	props, _, err := u.store.ListProperties(ctx, &model.PropertyFilter{
		IDs:        ids,
		Pagination: model.Pagination{Page: 1, PageSize: len(ids)},
	})
	if err != nil {
		return ListFavoritesOutput{}, err
	}

	out, err := u.newFavoriteOutputs(ctx, favs, props)
	if err != nil {
		return ListFavoritesOutput{}, err
	}
	return ListFavoritesOutput{Favorites: out, TotalSize: total}, nil
}
