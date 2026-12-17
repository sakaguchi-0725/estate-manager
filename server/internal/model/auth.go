package model

import (
	"context"

	"github.com/google/uuid"

	"github.com/sakaguchi-0725/estate-manager/server/internal/apperr"
)

type Tokens struct {
	AccessToken  string
	RefreshToken string
}

type SessionStatus string

const (
	Active                    SessionStatus = "ACTIVE"
	CodeRequired              SessionStatus = "CODE_REQUIRED"
	NewPasswordRequired       SessionStatus = "NEW_PASSWORD_REQUIRED"
	EmailVerificationRequired SessionStatus = "EMAIL_VERIFICATION_REQUIRED"
	ProfileRequired           SessionStatus = "PROFILE_REQUIRED"
)

type AuthResult struct {
	Status  SessionStatus
	Session string
	Tokens  Tokens
}

type AuthAccount struct {
	Email              string
	OneTimeCodeEnabled bool
}

type AuthUser struct {
	ID         uuid.UUID
	CognitoSub uuid.UUID
}

func (a AuthUser) Registered() bool {
	return a.ID != uuid.Nil
}

type AuthStaff struct {
	ID         uuid.UUID
	CognitoSub uuid.UUID
	StoreID    uuid.UUID
	Role       StaffRole
}

func (a AuthStaff) CheckManager() error {
	if a.Role != Manager {
		return apperr.Forbidden("管理責任者だけが操作できます")
	}
	return nil
}

type AuthAdmin struct {
	ID         uuid.UUID
	CognitoSub uuid.UUID
}

type (
	authUserKey  struct{}
	authStaffKey struct{}
	authAdminKey struct{}
)

func WithAuthUser(ctx context.Context, a AuthUser) context.Context {
	return context.WithValue(ctx, authUserKey{}, a)
}

func AuthUserFromContext(ctx context.Context) (AuthUser, bool) {
	a, ok := ctx.Value(authUserKey{}).(AuthUser)
	return a, ok
}

func WithAuthStaff(ctx context.Context, a AuthStaff) context.Context {
	return context.WithValue(ctx, authStaffKey{}, a)
}

func AuthStaffFromContext(ctx context.Context) (AuthStaff, bool) {
	a, ok := ctx.Value(authStaffKey{}).(AuthStaff)
	return a, ok
}

func WithAuthAdmin(ctx context.Context, a AuthAdmin) context.Context {
	return context.WithValue(ctx, authAdminKey{}, a)
}

func AuthAdminFromContext(ctx context.Context) (AuthAdmin, bool) {
	a, ok := ctx.Value(authAdminKey{}).(AuthAdmin)
	return a, ok
}
