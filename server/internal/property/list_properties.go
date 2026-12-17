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

func (u *UseCase) ListProperties(ctx context.Context, in *ListPropertiesInput) (ListPropertiesOutput, error) {
	layouts := make([]model.Layout, len(in.Layouts))
	for i, l := range in.Layouts {
		layouts[i] = model.Layout(l)
	}

	return u.listProperties(ctx, &model.PropertyFilter{
		StationIDs:     in.StationIDs,
		MinRent:        in.MinRent,
		MaxRent:        in.MaxRent,
		Layouts:        layouts,
		MaxWalkMinutes: in.MaxWalkMinutes,
		PublishedOnly:  true,
		Pagination:     model.NewPagination(in.Page, in.PageSize),
	})
}

func (u *UseCase) listProperties(ctx context.Context, f *model.PropertyFilter) (ListPropertiesOutput, error) {
	props, total, err := u.store.ListProperties(ctx, f)
	if err != nil {
		return ListPropertiesOutput{}, err
	}

	ids := make([]int64, len(props))
	for i := range props {
		ids[i] = props[i].ClosestStation().StationID
	}
	stationNames, err := u.stationNames(ctx, ids)
	if err != nil {
		return ListPropertiesOutput{}, err
	}

	summaries := make([]PropertySummary, len(props))
	for i := range props {
		p := &props[i]
		closest := p.ClosestStation()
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
		if img, ok := p.CoverImage(); ok {
			imageURL := u.imageURL(img.StorageKey)
			summaries[i].ImageURL = &imageURL
		}
	}

	return ListPropertiesOutput{Properties: summaries, TotalSize: total}, nil
}
