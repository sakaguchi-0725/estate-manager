package inquiry

import (
	"context"

	"github.com/google/uuid"

	"github.com/sakaguchi-0725/estate-manager/server/internal/apperr"
)

func (u *UseCase) GetInquiry(ctx context.Context, id uuid.UUID) (InquiryOutput, error) {
	a, err := authStaff(ctx)
	if err != nil {
		return InquiryOutput{}, err
	}

	q, err := u.store.GetInquiry(ctx, id)
	if err != nil {
		return InquiryOutput{}, err
	}
	p, err := u.store.GetProperty(ctx, q.PropertyID)
	if err != nil {
		return InquiryOutput{}, err
	}
	if p.CheckStore(a.StoreID) != nil {
		return InquiryOutput{}, apperr.NotFound("問い合わせが見つかりません")
	}
	return newInquiryOutput(&q, p.Name), nil
}
