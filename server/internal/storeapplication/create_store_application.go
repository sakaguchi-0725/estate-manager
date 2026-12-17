package storeapplication

import (
	"context"

	"github.com/sakaguchi-0725/estate-manager/server/internal/model"
)

type CreateStoreApplicationInput struct {
	StoreName           string
	Address             string
	LicenseAuthority    int
	LicenseRenewalCount int
	LicenseNumber       int
	ManagerLastName     string
	ManagerFirstName    string
	ManagerEmail        string
}

func (u *UseCase) CreateStoreApplication(ctx context.Context, in *CreateStoreApplicationInput) (StoreApplicationOutput, error) {
	a := model.StoreApplication{
		StoreName: in.StoreName,
		Address:   in.Address,
		License: model.License{
			Authority:    in.LicenseAuthority,
			RenewalCount: in.LicenseRenewalCount,
			Number:       in.LicenseNumber,
		},
		ManagerLastName:  in.ManagerLastName,
		ManagerFirstName: in.ManagerFirstName,
		ManagerEmail:     in.ManagerEmail,
		Status:           model.Pending,
	}
	if err := a.Validate(); err != nil {
		return StoreApplicationOutput{}, err
	}
	if err := u.store.CreateStoreApplication(ctx, &a); err != nil {
		return StoreApplicationOutput{}, err
	}
	return newStoreApplicationOutput(&a), nil
}
