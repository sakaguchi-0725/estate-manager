package http

import (
	"context"

	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/sakaguchi-0725/estate-manager/server/internal/property"
)

const layout3LDKOrMore = "3LDK+"

type PropertyUseCase interface {
	ListProperties(ctx context.Context, in *property.ListPropertiesInput) (property.ListPropertiesOutput, error)
	ListStoreProperties(ctx context.Context, in property.ListStorePropertiesInput) (property.ListPropertiesOutput, error)
	GetStoreProperty(ctx context.Context, id openapi_types.UUID) (property.AgencyPropertyOutput, error)
	CreateProperty(ctx context.Context, in *property.CreatePropertyInput) (property.AgencyPropertyOutput, error)
	UpdateProperty(ctx context.Context, in *property.UpdatePropertyInput) (property.AgencyPropertyOutput, error)
	PublishProperty(ctx context.Context, id openapi_types.UUID) (property.AgencyPropertyOutput, error)
	UnpublishProperty(ctx context.Context, id openapi_types.UUID) (property.AgencyPropertyOutput, error)
	CreateImageUpload(ctx context.Context) (property.ImageUploadOutput, error)
	GetProperty(ctx context.Context, id openapi_types.UUID) (property.PropertyOutput, error)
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

	return ListProperties200JSONResponse{Properties: toPropertySummaries(out.Properties), TotalSize: out.TotalSize}, nil
}

func (h *PropertyHandler) GetProperty(ctx context.Context, req GetPropertyRequestObject) (GetPropertyResponseObject, error) {
	out, err := h.uc.GetProperty(ctx, req.PropertyId)
	if err != nil {
		return nil, err
	}
	detail := toAgencyProperty(&out.AgencyPropertyOutput)
	urls := make([]string, len(detail.Images))
	for i, img := range detail.Images {
		urls[i] = img.Url
	}
	return GetProperty200JSONResponse{
		Id:              detail.Id,
		StoreId:         out.StoreID,
		StoreName:       out.StoreName,
		StoreAddress:    out.StoreAddress,
		Name:            detail.Name,
		Address:         detail.Address,
		Rent:            detail.Rent,
		ManagementFee:   detail.ManagementFee,
		Deposit:         detail.Deposit,
		KeyMoney:        detail.KeyMoney,
		Layout:          detail.Layout,
		Status:          detail.Status,
		NearestStations: detail.NearestStations,
		ImageUrls:       urls,
		Favorited:       out.Favorited,
	}, nil
}

func (h *PropertyHandler) AgencyListProperties(ctx context.Context, req AgencyListPropertiesRequestObject) (AgencyListPropertiesResponseObject, error) {
	out, err := h.uc.ListStoreProperties(ctx, property.ListStorePropertiesInput{
		Page:     req.Params.Page,
		PageSize: req.Params.PageSize,
	})
	if err != nil {
		return nil, err
	}
	return AgencyListProperties200JSONResponse{Properties: toPropertySummaries(out.Properties), TotalSize: out.TotalSize}, nil
}

func (h *PropertyHandler) AgencyGetProperty(ctx context.Context, req AgencyGetPropertyRequestObject) (AgencyGetPropertyResponseObject, error) {
	out, err := h.uc.GetStoreProperty(ctx, req.PropertyId)
	if err != nil {
		return nil, err
	}
	return AgencyGetProperty200JSONResponse(toAgencyProperty(&out)), nil
}

func (h *PropertyHandler) AgencyCreateProperty(ctx context.Context, req AgencyCreatePropertyRequestObject) (AgencyCreatePropertyResponseObject, error) {
	b := req.Body
	in := property.CreatePropertyInput{
		Name:            b.Name,
		Address:         b.Address,
		Rent:            b.Rent,
		ManagementFee:   b.ManagementFee,
		Deposit:         b.Deposit,
		KeyMoney:        b.KeyMoney,
		Layout:          fromLayout(b.Layout),
		NearestStations: fromNearestStations(b.NearestStations),
	}
	if b.ImageIds != nil {
		in.ImageIDs = *b.ImageIds
	}
	out, err := h.uc.CreateProperty(ctx, &in)
	if err != nil {
		return nil, err
	}
	return AgencyCreateProperty201JSONResponse(toAgencyProperty(&out)), nil
}

func (h *PropertyHandler) AgencyUpdateProperty(ctx context.Context, req AgencyUpdatePropertyRequestObject) (AgencyUpdatePropertyResponseObject, error) {
	b := req.Body
	in := property.UpdatePropertyInput{
		ID:            req.PropertyId,
		Name:          b.Name,
		Address:       b.Address,
		Rent:          b.Rent,
		ManagementFee: b.ManagementFee,
		Deposit:       b.Deposit,
		KeyMoney:      b.KeyMoney,
	}
	if b.Layout != nil {
		l := fromLayout(*b.Layout)
		in.Layout = &l
	}
	if b.NearestStations != nil {
		in.NearestStations = fromNearestStations(*b.NearestStations)
	}
	if b.ImageIds != nil {
		in.ImageIDs = *b.ImageIds
		in.ReplaceImages = true
	}
	out, err := h.uc.UpdateProperty(ctx, &in)
	if err != nil {
		return nil, err
	}
	return AgencyUpdateProperty200JSONResponse(toAgencyProperty(&out)), nil
}

func (h *PropertyHandler) AgencyPublishProperty(ctx context.Context, req AgencyPublishPropertyRequestObject) (AgencyPublishPropertyResponseObject, error) {
	out, err := h.uc.PublishProperty(ctx, req.PropertyId)
	if err != nil {
		return nil, err
	}
	return AgencyPublishProperty200JSONResponse(toAgencyProperty(&out)), nil
}

func (h *PropertyHandler) AgencyUnpublishProperty(ctx context.Context, req AgencyUnpublishPropertyRequestObject) (AgencyUnpublishPropertyResponseObject, error) {
	out, err := h.uc.UnpublishProperty(ctx, req.PropertyId)
	if err != nil {
		return nil, err
	}
	return AgencyUnpublishProperty200JSONResponse(toAgencyProperty(&out)), nil
}

func (h *PropertyHandler) AgencyCreateImageUpload(ctx context.Context, _ AgencyCreateImageUploadRequestObject) (AgencyCreateImageUploadResponseObject, error) {
	out, err := h.uc.CreateImageUpload(ctx)
	if err != nil {
		return nil, err
	}
	return AgencyCreateImageUpload201JSONResponse(ImageUpload{Id: out.ID, Url: out.URL, ExpiresAt: out.ExpiresAt}), nil
}

func toPropertySummaries(in []property.PropertySummary) []PropertySummary {
	props := make([]PropertySummary, len(in))
	for i := range in {
		s := &in[i]
		props[i] = PropertySummary{
			Id:             s.ID,
			Name:           s.Name,
			Address:        s.Address,
			Rent:           s.Rent,
			ManagementFee:  s.ManagementFee,
			Layout:         toLayout(s.Layout),
			Status:         toPropertyStatus(s.Published),
			NearestStation: toNearestStation(s.NearestStation),
			ImageUrl:       s.ImageURL,
		}
	}
	return props
}

func toAgencyProperty(out *property.AgencyPropertyOutput) AgencyProperty {
	stations := make([]NearestStation, len(out.NearestStations))
	for i, s := range out.NearestStations {
		stations[i] = toNearestStation(s)
	}
	images := make([]PropertyImage, len(out.Images))
	for i, img := range out.Images {
		images[i] = PropertyImage{Id: img.ID, Url: img.URL}
	}
	return AgencyProperty{
		Id:              out.ID,
		Name:            out.Name,
		Address:         out.Address,
		Rent:            out.Rent,
		ManagementFee:   out.ManagementFee,
		Deposit:         out.Deposit,
		KeyMoney:        out.KeyMoney,
		Layout:          toLayout(out.Layout),
		Status:          toPropertyStatus(out.Published),
		NearestStations: stations,
		Images:          images,
		CreatedAt:       out.CreatedAt,
		UpdatedAt:       out.UpdatedAt,
	}
}

func toNearestStation(s property.NearestStation) NearestStation {
	return NearestStation{StationId: s.StationID, StationName: s.StationName, WalkMinutes: s.WalkMinutes}
}

func fromNearestStations(in NearestStationsInput) []property.NearestStationInput {
	out := make([]property.NearestStationInput, len(in))
	for i, s := range in {
		out[i] = property.NearestStationInput{StationID: s.StationId, WalkMinutes: s.WalkMinutes}
	}
	return out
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
