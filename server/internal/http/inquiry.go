package http

import (
	"context"

	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/sakaguchi-0725/estate-manager/server/internal/inquiry"
)

type InquiryUseCase interface {
	CreateInquiry(ctx context.Context, in *inquiry.CreateInquiryInput) (inquiry.InquiryOutput, error)
	ListInquiries(ctx context.Context, in inquiry.ListInquiriesInput) (inquiry.ListInquiriesOutput, error)
	GetInquiry(ctx context.Context, id openapi_types.UUID) (inquiry.InquiryOutput, error)
}

type InquiryHandler struct {
	uc InquiryUseCase
}

func NewInquiryHandler(uc InquiryUseCase) *InquiryHandler {
	return &InquiryHandler{uc: uc}
}

func (h *InquiryHandler) CreateInquiry(ctx context.Context, req CreateInquiryRequestObject) (CreateInquiryResponseObject, error) {
	out, err := h.uc.CreateInquiry(ctx, &inquiry.CreateInquiryInput{
		PropertyID: req.PropertyId,
		LastName:   req.Body.LastName,
		FirstName:  req.Body.FirstName,
		Email:      string(req.Body.Email),
		Phone:      req.Body.Phone,
		Body:       req.Body.Body,
	})
	if err != nil {
		return nil, err
	}
	return CreateInquiry201JSONResponse{
		Id:         out.ID,
		PropertyId: out.PropertyID,
		LastName:   out.LastName,
		FirstName:  out.FirstName,
		Email:      openapi_types.Email(out.Email),
		Phone:      out.Phone,
		Body:       out.Body,
		CreatedAt:  out.CreatedAt,
	}, nil
}

func (h *InquiryHandler) AgencyListInquiries(ctx context.Context, req AgencyListInquiriesRequestObject) (AgencyListInquiriesResponseObject, error) {
	out, err := h.uc.ListInquiries(ctx, inquiry.ListInquiriesInput{Page: req.Params.Page, PageSize: req.Params.PageSize})
	if err != nil {
		return nil, err
	}
	res := AgencyListInquiries200JSONResponse{Inquiries: make([]AgencyInquiry, len(out.Inquiries)), TotalSize: out.TotalSize}
	for i := range out.Inquiries {
		res.Inquiries[i] = toAgencyInquiry(&out.Inquiries[i])
	}
	return res, nil
}

func (h *InquiryHandler) AgencyGetInquiry(ctx context.Context, req AgencyGetInquiryRequestObject) (AgencyGetInquiryResponseObject, error) {
	out, err := h.uc.GetInquiry(ctx, req.InquiryId)
	if err != nil {
		return nil, err
	}
	return AgencyGetInquiry200JSONResponse(toAgencyInquiry(&out)), nil
}

func toAgencyInquiry(q *inquiry.InquiryOutput) AgencyInquiry {
	return AgencyInquiry{
		Id:           q.ID,
		PropertyId:   q.PropertyID,
		PropertyName: q.PropertyName,
		LastName:     q.LastName,
		FirstName:    q.FirstName,
		Email:        openapi_types.Email(q.Email),
		Phone:        q.Phone,
		Body:         q.Body,
		CreatedAt:    q.CreatedAt,
	}
}
