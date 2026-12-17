package property

import (
	"context"

	"github.com/sakaguchi-0725/estate-manager/server/internal/model"
)

type ListStorePropertiesInput struct {
	Page     *int
	PageSize *int
}

func (u *UseCase) ListStoreProperties(ctx context.Context, in ListStorePropertiesInput) (ListPropertiesOutput, error) {
	a, err := authStaff(ctx)
	if err != nil {
		return ListPropertiesOutput{}, err
	}
	return u.listProperties(ctx, &model.PropertyFilter{
		StoreID:    &a.StoreID,
		Pagination: model.NewPagination(in.Page, in.PageSize),
	})
}
