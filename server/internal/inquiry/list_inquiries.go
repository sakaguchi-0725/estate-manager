package inquiry

import (
	"context"

	"github.com/google/uuid"

	"github.com/sakaguchi-0725/estate-manager/server/internal/apperr"
	"github.com/sakaguchi-0725/estate-manager/server/internal/model"
)

type ListInquiriesInput struct {
	Page     *int
	PageSize *int
}

type ListInquiriesOutput struct {
	Inquiries []InquiryOutput
	TotalSize int
}

func authStaff(ctx context.Context) (model.AuthStaff, error) {
	a, ok := model.AuthStaffFromContext(ctx)
	if !ok {
		return model.AuthStaff{}, apperr.Unauthorized("ログインしてください")
	}
	return a, nil
}

func (u *UseCase) ListInquiries(ctx context.Context, in ListInquiriesInput) (ListInquiriesOutput, error) {
	a, err := authStaff(ctx)
	if err != nil {
		return ListInquiriesOutput{}, err
	}

	qs, total, err := u.store.ListInquiries(ctx, &Filter{StoreID: a.StoreID, Pagination: model.NewPagination(in.Page, in.PageSize)})
	if err != nil {
		return ListInquiriesOutput{}, err
	}
	names, err := u.propertyNames(ctx, qs)
	if err != nil {
		return ListInquiriesOutput{}, err
	}

	out := ListInquiriesOutput{Inquiries: make([]InquiryOutput, len(qs)), TotalSize: total}
	for i := range qs {
		out.Inquiries[i] = newInquiryOutput(&qs[i], names[qs[i].PropertyID])
	}
	return out, nil
}

func (u *UseCase) propertyNames(ctx context.Context, qs []model.Inquiry) (map[uuid.UUID]string, error) {
	if len(qs) == 0 {
		return map[uuid.UUID]string{}, nil
	}
	seen := make(map[uuid.UUID]struct{}, len(qs))
	ids := make([]uuid.UUID, 0, len(qs))
	for i := range qs {
		if _, ok := seen[qs[i].PropertyID]; !ok {
			seen[qs[i].PropertyID] = struct{}{}
			ids = append(ids, qs[i].PropertyID)
		}
	}
	props, _, err := u.store.ListProperties(ctx, &model.PropertyFilter{
		IDs:        ids,
		Pagination: model.Pagination{Page: 1, PageSize: len(ids)},
	})
	if err != nil {
		return nil, err
	}
	names := make(map[uuid.UUID]string, len(props))
	for i := range props {
		names[props[i].ID] = props[i].Name
	}
	return names, nil
}
