package auth

import (
	"context"

	"github.com/sakaguchi-0725/estate-manager/server/internal/apperr"
	"github.com/sakaguchi-0725/estate-manager/server/internal/model"
)

type UserSessionOutput struct {
	Status       string
	Email        string
	Session      string
	AccessToken  string
	RefreshToken string
}

func (u *UseCase) completeUserSession(ctx context.Context, email string, tokens model.Tokens) (UserSessionOutput, error) {
	sub, err := u.user.VerifyAccessToken(ctx, tokens.AccessToken)
	if err != nil {
		return UserSessionOutput{}, err
	}

	status := model.Active
	if _, err := u.store.GetUserByCognitoSub(ctx, sub); err != nil {
		if !apperr.IsKind(err, apperr.KindNotFound) {
			return UserSessionOutput{}, err
		}
		status = model.ProfileRequired
	}

	return UserSessionOutput{
		Status:       string(status),
		Email:        email,
		AccessToken:  tokens.AccessToken,
		RefreshToken: tokens.RefreshToken,
	}, nil
}

type StaffSessionOutput struct {
	Status       string
	Email        string
	LastName     string
	FirstName    string
	Role         string
	StoreName    string
	Session      string
	AccessToken  string
	RefreshToken string
}

func newStaffSessionOutput(status model.SessionStatus, st *model.Store, staff *model.Staff) StaffSessionOutput {
	return StaffSessionOutput{
		Status:    string(status),
		Email:     staff.Email,
		LastName:  staff.LastName,
		FirstName: staff.FirstName,
		Role:      string(staff.Role),
		StoreName: st.Name,
	}
}

func (u *UseCase) staffByEmail(ctx context.Context, email string) (model.Store, model.Staff, error) {
	st, err := u.store.GetStoreByStaffEmail(ctx, email)
	if err != nil {
		if apperr.IsKind(err, apperr.KindNotFound) {
			return model.Store{}, model.Staff{}, invalidCredentials()
		}
		return model.Store{}, model.Staff{}, err
	}
	staff, ok := st.StaffByEmail(email)
	if !ok {
		return model.Store{}, model.Staff{}, invalidCredentials()
	}
	return st, staff, nil
}

func (u *UseCase) continueStaffSession(ctx context.Context, op, email string, res model.AuthResult) (StaffSessionOutput, error) {
	st, staff, err := u.staffByEmail(ctx, email)
	if err != nil {
		return StaffSessionOutput{}, err
	}

	switch res.Status {
	case model.NewPasswordRequired, model.CodeRequired:
		out := newStaffSessionOutput(res.Status, &st, &staff)
		out.Session = res.Session
		return out, nil
	case model.Active:
		sub, err := u.staff.VerifyAccessToken(ctx, res.Tokens.AccessToken)
		if err != nil {
			return StaffSessionOutput{}, err
		}
		if sub != staff.CognitoSub {
			return StaffSessionOutput{}, invalidCredentials()
		}
		out := newStaffSessionOutput(model.Active, &st, &staff)
		out.AccessToken = res.Tokens.AccessToken
		out.RefreshToken = res.Tokens.RefreshToken
		return out, nil
	default:
		return StaffSessionOutput{}, unexpectedStatus(op, res.Status)
	}
}

type AdminSessionOutput struct {
	Status       string
	Email        string
	Session      string
	AccessToken  string
	RefreshToken string
}

func (u *UseCase) continueAdminSession(ctx context.Context, op, email string, res model.AuthResult) (AdminSessionOutput, error) {
	switch res.Status {
	case model.CodeRequired:
		return AdminSessionOutput{Status: string(res.Status), Email: email, Session: res.Session}, nil
	case model.Active:
		sub, err := u.admin.VerifyAccessToken(ctx, res.Tokens.AccessToken)
		if err != nil {
			return AdminSessionOutput{}, err
		}
		adm, err := u.store.GetAdminByCognitoSub(ctx, sub)
		if err != nil {
			if apperr.IsKind(err, apperr.KindNotFound) {
				return AdminSessionOutput{}, invalidCredentials()
			}
			return AdminSessionOutput{}, err
		}
		return AdminSessionOutput{
			Status:       string(model.Active),
			Email:        adm.Email,
			AccessToken:  res.Tokens.AccessToken,
			RefreshToken: res.Tokens.RefreshToken,
		}, nil
	default:
		return AdminSessionOutput{}, unexpectedStatus(op, res.Status)
	}
}
