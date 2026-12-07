package property

import (
	"context"

	"github.com/google/uuid"

	"github.com/sakaguchi-0725/estate-manager/server/internal/model"
)

type ListPropertiesInput struct {
	StationIDs     []int64
	MinRent        *int
	MaxRent        *int
	Layouts        []string
	MaxWalkMinutes *int
	Page           *int
	PageSize       *int
}

type ListPropertiesOutput struct {
	Properties []PropertySummary
	TotalSize  int
}

type PropertySummary struct {
	ID             uuid.UUID
	Name           string
	Address        string
	Rent           int
	ManagementFee  int
	Layout         string
	Published      bool
	NearestStation NearestStation
	ImageURL       *string
}

type NearestStation struct {
	StationID   int64
	StationName string
	WalkMinutes int
}

func (u *UseCase) ListProperties(ctx context.Context, in *ListPropertiesInput) (ListPropertiesOutput, error) {
	layouts := make([]model.Layout, len(in.Layouts))
	for i, l := range in.Layouts {
		layouts[i] = model.Layout(l)
	}

	props, total, err := u.store.ListProperties(ctx, &Filter{
		StationIDs:     in.StationIDs,
		MinRent:        in.MinRent,
		MaxRent:        in.MaxRent,
		Layouts:        layouts,
		MaxWalkMinutes: in.MaxWalkMinutes,
		PublishedOnly:  true,
		Pagination:     model.NewPagination(in.Page, in.PageSize),
	})
	if err != nil {
		return ListPropertiesOutput{}, err
	}

	stationNames, err := u.stationNames(ctx, props)
	if err != nil {
		return ListPropertiesOutput{}, err
	}

	summaries := make([]PropertySummary, len(props))
	for i := range props {
		p := &props[i]
		closest := closestStation(p)
		summaries[i] = PropertySummary{
			ID:            p.ID,
			Name:          p.Name,
			Address:       p.Address,
			Rent:          p.Rent,
			ManagementFee: p.ManagementFee,
			Layout:        string(p.Layout),
			Published:     p.Published,
			NearestStation: NearestStation{
				StationID:   closest.StationID,
				StationName: stationNames[closest.StationID],
				WalkMinutes: closest.WalkMinutes,
			},
		}
		if img, ok := coverImage(p); ok {
			imageURL := u.imageURL(img.StorageKey)
			summaries[i].ImageURL = &imageURL
		}
	}

	return ListPropertiesOutput{Properties: summaries, TotalSize: total}, nil
}

func (u *UseCase) stationNames(ctx context.Context, props []model.Property) (map[int64]string, error) {
	ids := make([]int64, len(props))
	for i := range props {
		ids[i] = closestStation(&props[i]).StationID
	}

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

func (u *UseCase) imageURL(storageKey string) string {
	return u.imageBaseURL + "/" + storageKey
}

func closestStation(p *model.Property) model.NearestStation {
	var closest model.NearestStation
	for i, s := range p.NearestStations {
		if i == 0 || s.WalkMinutes < closest.WalkMinutes {
			closest = s
		}
	}
	return closest
}

func coverImage(p *model.Property) (model.PropertyImage, bool) {
	var cover model.PropertyImage
	for i, img := range p.Images {
		if i == 0 || img.DisplayOrder < cover.DisplayOrder {
			cover = img
		}
	}
	return cover, len(p.Images) > 0
}
