package property

import (
	"context"

	"github.com/google/uuid"

	"github.com/sakaguchi-0725/estate-manager/server/internal/apperr"
	"github.com/sakaguchi-0725/estate-manager/server/internal/model"
)

type PropertyOutput struct {
	AgencyPropertyOutput
	StoreID      uuid.UUID
	StoreName    string
	StoreAddress string
	Favorited    bool
}

func (u *UseCase) GetProperty(ctx context.Context, id uuid.UUID) (PropertyOutput, error) {
	p, err := u.store.GetProperty(ctx, id)
	if err != nil {
		return PropertyOutput{}, err
	}
	st, err := u.store.GetStore(ctx, p.StoreID)
	if err != nil {
		return PropertyOutput{}, err
	}
	favorited, err := u.favorited(ctx, p.ID)
	if err != nil {
		return PropertyOutput{}, err
	}

	detail, err := u.newAgencyPropertyOutput(ctx, &p)
	if err != nil {
		return PropertyOutput{}, err
	}
	return PropertyOutput{
		AgencyPropertyOutput: detail,
		StoreID:              st.ID,
		StoreName:            st.Name,
		StoreAddress:         st.Address,
		Favorited:            favorited,
	}, nil
}

func (u *UseCase) favorited(ctx context.Context, propertyID uuid.UUID) (bool, error) {
	a, ok := model.AuthUserFromContext(ctx)
	if !ok || !a.Registered() {
		return false, nil
	}
	_, err := u.store.GetFavorite(ctx, a.ID, propertyID)
	switch {
	case err == nil:
		return true, nil
	case apperr.IsKind(err, apperr.KindNotFound):
		return false, nil
	default:
		return false, err
	}
}
