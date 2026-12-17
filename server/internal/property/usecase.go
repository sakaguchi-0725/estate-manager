package property

import (
	"context"
	"slices"
	"time"

	"github.com/google/uuid"

	"github.com/sakaguchi-0725/estate-manager/server/internal/apperr"
	"github.com/sakaguchi-0725/estate-manager/server/internal/model"
)

type Store interface {
	GetProperty(ctx context.Context, id uuid.UUID) (model.Property, error)
	GetPropertyForUpdate(ctx context.Context, id uuid.UUID) (model.Property, error)
	ListProperties(ctx context.Context, f *model.PropertyFilter) ([]model.Property, int, error)
	CreateProperty(ctx context.Context, p *model.Property) error
	UpdateProperty(ctx context.Context, p *model.Property) error
	ListStations(ctx context.Context, ids []int64) ([]model.Station, error)
	GetFavorite(ctx context.Context, userID, propertyID uuid.UUID) (model.Favorite, error)
	GetStore(ctx context.Context, id uuid.UUID) (model.Store, error)
	WithTx(ctx context.Context, fn func(ctx context.Context) error) error
}

type StorageProvider interface {
	CreateUploadURL(ctx context.Context, key string, expiresAt time.Time) (string, error)
	StatObject(ctx context.Context, key string) (int64, error)
	GetObject(ctx context.Context, key string) ([]byte, error)
	PutObject(ctx context.Context, key string, body []byte, contentType string) error
	DeleteObject(ctx context.Context, key string) error
}

type UseCase struct {
	store        Store
	storage      StorageProvider
	imageBaseURL string
	now          func() time.Time
}

func New(s Store, st StorageProvider, imageBaseURL string) *UseCase {
	return &UseCase{store: s, storage: st, imageBaseURL: imageBaseURL, now: time.Now}
}

type NearestStation struct {
	StationID   int64
	StationName string
	WalkMinutes int
}

type NearestStationInput struct {
	StationID   int64
	WalkMinutes int
}

type PropertyImage struct {
	ID  uuid.UUID
	URL string
}

type AgencyPropertyOutput struct {
	ID              uuid.UUID
	Name            string
	Address         string
	Rent            int
	ManagementFee   int
	Deposit         int
	KeyMoney        int
	Layout          string
	Published       bool
	NearestStations []NearestStation
	Images          []PropertyImage
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

func authStaff(ctx context.Context) (model.AuthStaff, error) {
	a, ok := model.AuthStaffFromContext(ctx)
	if !ok {
		return model.AuthStaff{}, apperr.Unauthorized("ログインしてください")
	}
	return a, nil
}

func toNearestStations(in []NearestStationInput) []model.NearestStation {
	out := make([]model.NearestStation, len(in))
	for i, s := range in {
		out[i] = model.NearestStation{StationID: s.StationID, WalkMinutes: s.WalkMinutes}
	}
	return out
}

func (u *UseCase) imageURL(storageKey string) string {
	return u.imageBaseURL + "/" + storageKey
}

func (u *UseCase) newAgencyPropertyOutput(ctx context.Context, p *model.Property) (AgencyPropertyOutput, error) {
	ids := make([]int64, len(p.NearestStations))
	for i, s := range p.NearestStations {
		ids[i] = s.StationID
	}
	names, err := u.stationNames(ctx, ids)
	if err != nil {
		return AgencyPropertyOutput{}, err
	}

	stations := make([]NearestStation, len(p.NearestStations))
	for i, s := range p.NearestStations {
		stations[i] = NearestStation{StationID: s.StationID, StationName: names[s.StationID], WalkMinutes: s.WalkMinutes}
	}
	slices.SortStableFunc(stations, func(a, b NearestStation) int { return a.WalkMinutes - b.WalkMinutes })

	images := slices.Clone(p.Images)
	slices.SortFunc(images, func(a, b model.PropertyImage) int { return a.DisplayOrder - b.DisplayOrder })
	out := make([]PropertyImage, len(images))
	for i, img := range images {
		out[i] = PropertyImage{ID: img.ID, URL: u.imageURL(img.StorageKey)}
	}

	return AgencyPropertyOutput{
		ID:              p.ID,
		Name:            p.Name,
		Address:         p.Address,
		Rent:            p.Rent,
		ManagementFee:   p.ManagementFee,
		Deposit:         p.Deposit,
		KeyMoney:        p.KeyMoney,
		Layout:          string(p.Layout),
		Published:       p.Published,
		NearestStations: stations,
		Images:          out,
		CreatedAt:       p.CreatedAt,
		UpdatedAt:       p.UpdatedAt,
	}, nil
}

func (u *UseCase) stationNames(ctx context.Context, ids []int64) (map[int64]string, error) {
	stations, err := u.store.ListStations(ctx, ids)
	if err != nil {
		return nil, err
	}
	names := make(map[int64]string, len(stations))
	for _, s := range stations {
		names[s.ID] = s.Name
	}
	return names, nil
}
