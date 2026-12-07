package http

import (
	"context"

	"github.com/sakaguchi-0725/estate-manager/server/internal/property"
)

const layout3LDKOrMore = "3LDK+"

type PropertyUseCase interface {
	ListProperties(ctx context.Context, in *property.ListPropertiesInput) (property.ListPropertiesOutput, error)
}

type PropertyHandler struct {
	uc PropertyUseCase
}

func NewPropertyHandler(uc PropertyUseCase) *PropertyHandler {
	return &PropertyHandler{uc: uc}
}

func (h *PropertyHandler) ListProperties(ctx context.Context, req ListPropertiesRequestObject) (ListPropertiesResponseObject, error) {
	p := req.Params
	in := property.ListPropertiesInput{
		MinRent:        p.MinRent,
		MaxRent:        p.MaxRent,
		MaxWalkMinutes: p.MaxWalkMinutes,
		Page:           p.Page,
		PageSize:       p.PageSize,
	}
	if p.StationIds != nil {
		in.StationIDs = *p.StationIds
	}
	if p.Layouts != nil {
		for _, l := range *p.Layouts {
			in.Layouts = append(in.Layouts, fromLayout(l))
		}
	}

	out, err := h.uc.ListProperties(ctx, &in)
	if err != nil {
		return nil, err
	}

	props := make([]PropertySummary, len(out.Properties))
	for i := range out.Properties {
		s := &out.Properties[i]
		props[i] = PropertySummary{
			Id:            s.ID,
			Name:          s.Name,
			Address:       s.Address,
			Rent:          s.Rent,
			ManagementFee: s.ManagementFee,
			Layout:        toLayout(s.Layout),
			Status:        toPropertyStatus(s.Published),
			NearestStation: NearestStation{
				StationId:   s.NearestStation.StationID,
				StationName: s.NearestStation.StationName,
				WalkMinutes: s.NearestStation.WalkMinutes,
			},
			ImageUrl: s.ImageURL,
		}
	}

	return ListProperties200JSONResponse{Properties: props, TotalSize: out.TotalSize}, nil
}

func fromLayout(l Layout) string {
	if l == N3LDKORMORE {
		return layout3LDKOrMore
	}
	return string(l)
}

func toLayout(s string) Layout {
	if s == layout3LDKOrMore {
		return N3LDKORMORE
	}
	return Layout(s)
}

func toPropertyStatus(published bool) PropertyStatus {
	if published {
		return PUBLISHED
	}
	return UNPUBLISHED
}
