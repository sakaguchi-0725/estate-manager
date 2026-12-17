package http

import (
	"context"
	"strings"

	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/sakaguchi-0725/estate-manager/server/internal/storeapplication"
)

type StoreApplicationUseCase interface {
	CreateStoreApplication(ctx context.Context, in *storeapplication.CreateStoreApplicationInput) (storeapplication.StoreApplicationOutput, error)
	ListStoreApplications(ctx context.Context, in *storeapplication.ListStoreApplicationsInput) (storeapplication.ListStoreApplicationsOutput, error)
	GetStoreApplication(ctx context.Context, id openapi_types.UUID) (storeapplication.StoreApplicationOutput, error)
	ApproveStoreApplication(ctx context.Context, id openapi_types.UUID) (storeapplication.StoreApplicationOutput, error)
	RejectStoreApplication(ctx context.Context, in storeapplication.RejectStoreApplicationInput) (storeapplication.StoreApplicationOutput, error)
}

type StoreApplicationHandler struct {
	uc StoreApplicationUseCase
}

func NewStoreApplicationHandler(uc StoreApplicationUseCase) *StoreApplicationHandler {
	return &StoreApplicationHandler{uc: uc}
}

func (h *StoreApplicationHandler) AgencyCreateStoreApplication(ctx context.Context, req AgencyCreateStoreApplicationRequestObject) (AgencyCreateStoreApplicationResponseObject, error) {
	out, err := h.uc.CreateStoreApplication(ctx, &storeapplication.CreateStoreApplicationInput{
		StoreName:           req.Body.StoreName,
		Address:             req.Body.Address,
		LicenseAuthority:    req.Body.LicenseAuthority,
		LicenseRenewalCount: req.Body.LicenseRenewalCount,
		LicenseNumber:       req.Body.LicenseNumber,
		ManagerLastName:     req.Body.ManagerLastName,
		ManagerFirstName:    req.Body.ManagerFirstName,
		ManagerEmail:        string(req.Body.ManagerEmail),
	})
	if err != nil {
		return nil, err
	}
	return AgencyCreateStoreApplication201JSONResponse(toStoreApplication(&out)), nil
}

func (h *StoreApplicationHandler) AdminListStoreApplications(ctx context.Context, req AdminListStoreApplicationsRequestObject) (AdminListStoreApplicationsResponseObject, error) {
	in := storeapplication.ListStoreApplicationsInput{
		LicenseAuthority: req.Params.LicenseAuthority,
		LicenseNumber:    req.Params.LicenseNumber,
		Page:             req.Params.Page,
		PageSize:         req.Params.PageSize,
	}
	if req.Params.Status != nil {
		status := strings.ToLower(string(*req.Params.Status))
		in.Status = &status
	}

	out, err := h.uc.ListStoreApplications(ctx, &in)
	if err != nil {
		return nil, err
	}

	res := AdminListStoreApplications200JSONResponse{
		StoreApplications: make([]StoreApplication, 0, len(out.StoreApplications)),
		TotalSize:         out.TotalSize,
	}
	for i := range out.StoreApplications {
		res.StoreApplications = append(res.StoreApplications, toStoreApplication(&out.StoreApplications[i]))
	}
	return res, nil
}

func (h *StoreApplicationHandler) AdminGetStoreApplication(ctx context.Context, req AdminGetStoreApplicationRequestObject) (AdminGetStoreApplicationResponseObject, error) {
	out, err := h.uc.GetStoreApplication(ctx, req.StoreApplicationId)
	if err != nil {
		return nil, err
	}
	return AdminGetStoreApplication200JSONResponse(toStoreApplication(&out)), nil
}

func (h *StoreApplicationHandler) AdminApproveStoreApplication(ctx context.Context, req AdminApproveStoreApplicationRequestObject) (AdminApproveStoreApplicationResponseObject, error) {
	out, err := h.uc.ApproveStoreApplication(ctx, req.StoreApplicationId)
	if err != nil {
		return nil, err
	}
	return AdminApproveStoreApplication200JSONResponse(toStoreApplication(&out)), nil
}

func (h *StoreApplicationHandler) AdminRejectStoreApplication(ctx context.Context, req AdminRejectStoreApplicationRequestObject) (AdminRejectStoreApplicationResponseObject, error) {
	out, err := h.uc.RejectStoreApplication(ctx, storeapplication.RejectStoreApplicationInput{
		ID:              req.StoreApplicationId,
		RejectionReason: req.Body.RejectionReason,
	})
	if err != nil {
		return nil, err
	}
	return AdminRejectStoreApplication200JSONResponse(toStoreApplication(&out)), nil
}

func toStoreApplication(out *storeapplication.StoreApplicationOutput) StoreApplication {
	return StoreApplication{
		Id:                  out.ID,
		StoreName:           out.StoreName,
		Address:             out.Address,
		LicenseAuthority:    out.LicenseAuthority,
		LicenseRenewalCount: out.LicenseRenewalCount,
		LicenseNumber:       out.LicenseNumber,
		ManagerLastName:     out.ManagerLastName,
		ManagerFirstName:    out.ManagerFirstName,
		ManagerEmail:        openapi_types.Email(out.ManagerEmail),
		Status:              StoreApplicationStatus(strings.ToUpper(out.Status)),
		ReviewerId:          out.ReviewerID,
		ReviewedAt:          out.ReviewedAt,
		RejectionReason:     out.RejectionReason,
		StoreId:             out.StoreID,
		CreatedAt:           out.CreatedAt,
		UpdatedAt:           out.UpdatedAt,
	}
}
