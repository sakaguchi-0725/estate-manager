package property

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/google/uuid"

	"github.com/sakaguchi-0725/estate-manager/server/internal/model"
)

type UpdatePropertyInput struct {
	ID              uuid.UUID
	Name            *string
	Address         *string
	Rent            *int
	ManagementFee   *int
	Deposit         *int
	KeyMoney        *int
	Layout          *string
	NearestStations []NearestStationInput
	ImageIDs        []uuid.UUID
	ReplaceImages   bool
}

func (u *UseCase) UpdateProperty(ctx context.Context, in *UpdatePropertyInput) (AgencyPropertyOutput, error) {
	a, err := authStaff(ctx)
	if err != nil {
		return AgencyPropertyOutput{}, err
	}

	var (
		p       model.Property
		removed []model.PropertyImage
	)
	if err := u.store.WithTx(ctx, func(ctx context.Context) error {
		var err error
		p, err = u.store.GetPropertyForUpdate(ctx, in.ID)
		if err != nil {
			return err
		}
		err = p.CheckStore(a.StoreID)
		if err != nil {
			return err
		}

		applyChanges(&p, in)
		var added []newImage
		if in.ReplaceImages {
			var images []model.PropertyImage
			images, added = u.buildImages(&p, in.ImageIDs)
			removed = p.ReplaceImages(images)
		}
		err = p.Validate()
		if err != nil {
			return err
		}

		saved, err := u.saveImages(ctx, added)
		if err == nil {
			err = u.store.UpdateProperty(ctx, &p)
		}
		if err != nil {
			if delErr := u.deleteObjects(ctx, saved); delErr != nil {
				return errors.Join(err, fmt.Errorf("property.UpdateProperty: %w", delErr))
			}
			return err
		}
		return nil
	}); err != nil {
		return AgencyPropertyOutput{}, err
	}

	for _, img := range removed {
		if err := u.storage.DeleteObject(ctx, img.StorageKey); err != nil {
			slog.WarnContext(ctx, "delete property image", "key", img.StorageKey, "error", err)
		}
	}
	return u.newAgencyPropertyOutput(ctx, &p)
}

func applyChanges(p *model.Property, in *UpdatePropertyInput) {
	if in.Name != nil {
		p.Name = *in.Name
	}
	if in.Address != nil {
		p.Address = *in.Address
	}
	if in.Rent != nil {
		p.Rent = *in.Rent
	}
	if in.ManagementFee != nil {
		p.ManagementFee = *in.ManagementFee
	}
	if in.Deposit != nil {
		p.Deposit = *in.Deposit
	}
	if in.KeyMoney != nil {
		p.KeyMoney = *in.KeyMoney
	}
	if in.Layout != nil {
		p.Layout = model.Layout(*in.Layout)
	}
	if in.NearestStations != nil {
		p.NearestStations = toNearestStations(in.NearestStations)
	}
}
