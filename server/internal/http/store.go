package http

import (
	"context"
	"strings"

	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/sakaguchi-0725/estate-manager/server/internal/store"
)

type StoreUseCase interface {
	ListMembers(ctx context.Context, in store.ListMembersInput) (store.ListMembersOutput, error)
	CreateMember(ctx context.Context, in store.CreateMemberInput) (store.MemberOutput, error)
	DeleteMember(ctx context.Context, id openapi_types.UUID) error
}

type StoreHandler struct {
	uc StoreUseCase
}

func NewStoreHandler(uc StoreUseCase) *StoreHandler {
	return &StoreHandler{uc: uc}
}

func (h *StoreHandler) AgencyListMembers(ctx context.Context, req AgencyListMembersRequestObject) (AgencyListMembersResponseObject, error) {
	out, err := h.uc.ListMembers(ctx, store.ListMembersInput{
		Page:     req.Params.Page,
		PageSize: req.Params.PageSize,
	})
	if err != nil {
		return nil, err
	}

	res := AgencyListMembers200JSONResponse{
		Members:   make([]Member, 0, len(out.Members)),
		TotalSize: out.TotalSize,
	}
	for i := range out.Members {
		res.Members = append(res.Members, toMember(&out.Members[i]))
	}
	return res, nil
}

func (h *StoreHandler) AgencyCreateMember(ctx context.Context, req AgencyCreateMemberRequestObject) (AgencyCreateMemberResponseObject, error) {
	out, err := h.uc.CreateMember(ctx, store.CreateMemberInput{
		LastName:  req.Body.LastName,
		FirstName: req.Body.FirstName,
		Email:     string(req.Body.Email),
	})
	if err != nil {
		return nil, err
	}
	return AgencyCreateMember201JSONResponse(toMember(&out)), nil
}

func (h *StoreHandler) AgencyDeleteMember(ctx context.Context, req AgencyDeleteMemberRequestObject) (AgencyDeleteMemberResponseObject, error) {
	if err := h.uc.DeleteMember(ctx, req.MemberId); err != nil {
		return nil, err
	}
	return AgencyDeleteMember204Response{}, nil
}

func toMember(out *store.MemberOutput) Member {
	return Member{
		Id:        out.ID,
		LastName:  out.LastName,
		FirstName: out.FirstName,
		Email:     openapi_types.Email(out.Email),
		Role:      StaffRole(strings.ToUpper(out.Role)),
	}
}
