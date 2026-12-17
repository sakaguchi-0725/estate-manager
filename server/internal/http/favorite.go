package http

import (
	"context"

	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/sakaguchi-0725/estate-manager/server/internal/favorite"
)

type FavoriteUseCase interface {
	ListFavorites(ctx context.Context, in favorite.ListFavoritesInput) (favorite.ListFavoritesOutput, error)
	CreateFavorite(ctx context.Context, propertyID openapi_types.UUID) (favorite.CreateFavoriteOutput, error)
	DeleteFavorite(ctx context.Context, propertyID openapi_types.UUID) error
}

type FavoriteHandler struct {
	uc FavoriteUseCase
}

func NewFavoriteHandler(uc FavoriteUseCase) *FavoriteHandler {
	return &FavoriteHandler{uc: uc}
}

func (h *FavoriteHandler) ListFavorites(ctx context.Context, req ListFavoritesRequestObject) (ListFavoritesResponseObject, error) {
	out, err := h.uc.ListFavorites(ctx, favorite.ListFavoritesInput{Page: req.Params.Page, PageSize: req.Params.PageSize})
	if err != nil {
		return nil, err
	}
	res := ListFavorites200JSONResponse{Favorites: make([]Favorite, len(out.Favorites)), TotalSize: out.TotalSize}
	for i := range out.Favorites {
		res.Favorites[i] = toFavorite(&out.Favorites[i])
	}
	return res, nil
}

func (h *FavoriteHandler) CreateFavorite(ctx context.Context, req CreateFavoriteRequestObject) (CreateFavoriteResponseObject, error) {
	out, err := h.uc.CreateFavorite(ctx, req.Body.PropertyId)
	if err != nil {
		return nil, err
	}
	if out.Created {
		return CreateFavorite201JSONResponse(toFavorite(&out.Favorite)), nil
	}
	return CreateFavorite200JSONResponse(toFavorite(&out.Favorite)), nil
}

func (h *FavoriteHandler) DeleteFavorite(ctx context.Context, req DeleteFavoriteRequestObject) (DeleteFavoriteResponseObject, error) {
	if err := h.uc.DeleteFavorite(ctx, req.PropertyId); err != nil {
		return nil, err
	}
	return DeleteFavorite204Response{}, nil
}

func toFavorite(f *favorite.FavoriteOutput) Favorite {
	return Favorite{
		Id:            f.PropertyID,
		Name:          f.Name,
		Address:       f.Address,
		Rent:          f.Rent,
		ManagementFee: f.ManagementFee,
		Layout:        toLayout(f.Layout),
		Status:        toPropertyStatus(f.Published),
		NearestStation: NearestStation{
			StationId:   f.NearestStation.StationID,
			StationName: f.NearestStation.StationName,
			WalkMinutes: f.NearestStation.WalkMinutes,
		},
		ImageUrl:  f.ImageURL,
		CreatedAt: f.CreatedAt,
	}
}
