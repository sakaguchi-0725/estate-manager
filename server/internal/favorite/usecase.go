package favorite

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/sakaguchi-0725/estate-manager/server/internal/apperr"
	"github.com/sakaguchi-0725/estate-manager/server/internal/model"
)

type Store interface {
	GetFavorite(ctx context.Context, userID, propertyID uuid.UUID) (model.Favorite, error)
	ListFavorites(ctx context.Context, userID uuid.UUID, p model.Pagination) ([]model.Favorite, int, error)
	CreateFavorite(ctx context.Context, f *model.Favorite) error
	DeleteFavorite(ctx context.Context, userID, propertyID uuid.UUID) error
	GetProperty(ctx context.Context, id uuid.UUID) (model.Property, error)
	ListProperties(ctx context.Context, f *model.PropertyFilter) ([]model.Property, int, error)
	ListStations(ctx context.Context, ids []int64) ([]model.Station, error)
}

type UseCase struct {
	store        Store
	imageBaseURL string
}

func New(s Store, imageBaseURL string) *UseCase {
	return &UseCase{store: s, imageBaseURL: imageBaseURL}
}

type FavoriteOutput struct {
	PropertyID     uuid.UUID
	Name           string
	Address        string
	Rent           int
	ManagementFee  int
	Layout         string
	Published      bool
	NearestStation NearestStation
	ImageURL       *string
	CreatedAt      time.Time
}

type NearestStation struct {
	StationID   int64
	StationName string
	WalkMinutes int
}

func authUser(ctx context.Context) (model.AuthUser, error) {
	a, ok := model.AuthUserFromContext(ctx)
	if !ok || !a.Registered() {
		return model.AuthUser{}, apperr.Unauthorized("ログインしてください")
	}
	return a, nil
}

func (u *UseCase) newFavoriteOutputs(ctx context.Context, favs []model.Favorite, props []model.Property) ([]FavoriteOutput, error) {
	ids := make([]int64, len(props))
	index := make(map[uuid.UUID]*model.Property, len(props))
	for i := range props {
		ids[i] = props[i].ClosestStation().StationID
		index[props[i].ID] = &props[i]
	}
	stations, err := u.store.ListStations(ctx, ids)
	if err != nil {
		return nil, err
	}
	names := make(map[int64]string, len(stations))
	for _, s := range stations {
		names[s.ID] = s.Name
	}

	out := make([]FavoriteOutput, 0, len(favs))
	for _, f := range favs {
		p, ok := index[f.PropertyID]
		if !ok {
			continue
		}
		closest := p.ClosestStation()
		o := FavoriteOutput{
			PropertyID:    p.ID,
			Name:          p.Name,
			Address:       p.Address,
			Rent:          p.Rent,
			ManagementFee: p.ManagementFee,
			Layout:        string(p.Layout),
			Published:     p.Published,
			NearestStation: NearestStation{
				StationID:   closest.StationID,
				StationName: names[closest.StationID],
				WalkMinutes: closest.WalkMinutes,
			},
			CreatedAt: f.CreatedAt,
		}
		if img, ok := p.CoverImage(); ok {
			url := u.imageBaseURL + "/" + img.StorageKey
			o.ImageURL = &url
		}
		out = append(out, o)
	}
	return out, nil
}
