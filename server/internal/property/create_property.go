package property

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"

	"github.com/sakaguchi-0725/estate-manager/server/internal/model"
)

type CreatePropertyInput struct {
	Name            string
	Address         string
	Rent            int
	ManagementFee   int
	Deposit         int
	KeyMoney        int
	Layout          string
	NearestStations []NearestStationInput
	ImageIDs        []uuid.UUID
}

func (u *UseCase) CreateProperty(ctx context.Context, in *CreatePropertyInput) (AgencyPropertyOutput, error) {
	a, err := authStaff(ctx)
	if err != nil {
		return AgencyPropertyOutput{}, err
	}

	id, err := uuid.NewV7()
	if err != nil {
		return AgencyPropertyOutput{}, fmt.Errorf("property.CreateProperty: %w", err)
	}
	p := model.Property{
		ID:              id,
		StoreID:         a.StoreID,
		Name:            in.Name,
		Address:         in.Address,
		Rent:            in.Rent,
		ManagementFee:   in.ManagementFee,
		Deposit:         in.Deposit,
		KeyMoney:        in.KeyMoney,
		Layout:          model.Layout(in.Layout),
		NearestStations: toNearestStations(in.NearestStations),
	}
	images, added := u.buildImages(&p, in.ImageIDs)
	p.ReplaceImages(images)
	err = p.Validate()
	if err != nil {
		return AgencyPropertyOutput{}, err
	}

	saved, err := u.saveImages(ctx, added)
	if err == nil {
		err = u.store.CreateProperty(ctx, &p)
	}
	if err != nil {
		if delErr := u.deleteObjects(ctx, saved); delErr != nil {
			return AgencyPropertyOutput{}, errors.Join(err, fmt.Errorf("property.CreateProperty: %w", delErr))
		}
		return AgencyPropertyOutput{}, err
	}
	return u.newAgencyPropertyOutput(ctx, &p)
}
