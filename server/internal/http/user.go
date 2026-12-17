package http

import (
	"context"

	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/sakaguchi-0725/estate-manager/server/internal/user"
)

type UserUseCase interface {
	RegisterUser(ctx context.Context, in user.RegisterUserInput) (user.UserOutput, error)
	GetUser(ctx context.Context) (user.UserOutput, error)
	UpdateUser(ctx context.Context, in user.UpdateUserInput) (user.UserOutput, error)
}

type UserHandler struct {
	uc UserUseCase
}

func NewUserHandler(uc UserUseCase) *UserHandler {
	return &UserHandler{uc: uc}
}

func (h *UserHandler) RegisterUser(ctx context.Context, req RegisterUserRequestObject) (RegisterUserResponseObject, error) {
	out, err := h.uc.RegisterUser(ctx, user.RegisterUserInput{
		LastName:  req.Body.LastName,
		FirstName: req.Body.FirstName,
		Phone:     req.Body.Phone,
	})
	if err != nil {
		return nil, err
	}
	return RegisterUser201JSONResponse(toUser(&out)), nil
}

func (h *UserHandler) GetUser(ctx context.Context, _ GetUserRequestObject) (GetUserResponseObject, error) {
	out, err := h.uc.GetUser(ctx)
	if err != nil {
		return nil, err
	}
	return GetUser200JSONResponse(toUser(&out)), nil
}

func (h *UserHandler) UpdateUser(ctx context.Context, req UpdateUserRequestObject) (UpdateUserResponseObject, error) {
	out, err := h.uc.UpdateUser(ctx, user.UpdateUserInput{OneTimeCodeEnabled: req.Body.OneTimeCodeEnabled})
	if err != nil {
		return nil, err
	}
	return UpdateUser200JSONResponse(toUser(&out)), nil
}

func toUser(out *user.UserOutput) User {
	return User{
		Id:                 out.ID,
		LastName:           out.LastName,
		FirstName:          out.FirstName,
		Email:              openapi_types.Email(out.Email),
		Phone:              out.Phone,
		OneTimeCodeEnabled: out.OneTimeCodeEnabled,
	}
}
