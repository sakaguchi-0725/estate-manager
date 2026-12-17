package storeapplication

import (
	"context"

	"github.com/sakaguchi-0725/estate-manager/server/internal/model"
)

type ListStoreApplicationsInput struct {
	Status           *string
	LicenseAuthority *int
	LicenseNumber    *int
	Page             *int
	PageSize         *int
}

type ListStoreApplicationsOutput struct {
	StoreApplications []StoreApplicationOutput
	TotalSize         int
}

func (u *UseCase) ListStoreApplications(ctx context.Context, in *ListStoreApplicationsInput) (ListStoreApplicationsOutput, error) {
	f := Filter{
		LicenseAuthority: in.LicenseAuthority,
		LicenseNumber:    in.LicenseNumber,
		Pagination:       model.NewPagination(in.Page, in.PageSize),
	}
	if in.Status != nil {
		status := model.StoreApplicationStatus(*in.Status)
		f.Status = &status
	}

	apps, total, err := u.store.ListStoreApplications(ctx, &f)
	if err != nil {
		return ListStoreApplicationsOutput{}, err
	}

	out := ListStoreApplicationsOutput{StoreApplications: make([]StoreApplicationOutput, 0, len(apps)), TotalSize: total}
	for i := range apps {
		out.StoreApplications = append(out.StoreApplications, newStoreApplicationOutput(&apps[i]))
	}
	return out, nil
}
