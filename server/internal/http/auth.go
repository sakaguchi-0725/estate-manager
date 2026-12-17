package http

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/getkin/kin-openapi/openapi3filter"
	"github.com/labstack/echo/v5"
	echomiddleware "github.com/oapi-codegen/echo-v5-middleware"
	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/sakaguchi-0725/estate-manager/server/internal/apperr"
	"github.com/sakaguchi-0725/estate-manager/server/internal/auth"
)

const (
	userCookieScheme   = "userCookie"
	agencyCookieScheme = "agencyCookie"
	adminCookieScheme  = "adminCookie"

	userCookiePrefix   = "user"
	agencyCookiePrefix = "agency"
	adminCookiePrefix  = "admin"
)

var unregisteredUserOperations = []string{"GetSession", "RegisterUser"}

type CookieConfig struct {
	MaxAge time.Duration
}

type cookieWriterKey struct{}

type cookieWriter struct {
	w   http.ResponseWriter
	cfg CookieConfig
}

func withCookieWriter(cfg CookieConfig) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			ctx := context.WithValue(c.Request().Context(), cookieWriterKey{}, &cookieWriter{w: c.Response(), cfg: cfg})
			c.SetRequest(c.Request().WithContext(ctx))
			return next(c)
		}
	}
}

func setSessionCookies(ctx context.Context, prefix, accessToken, refreshToken string) {
	cw, ok := ctx.Value(cookieWriterKey{}).(*cookieWriter)
	if !ok {
		return
	}
	maxAge := int(cw.cfg.MaxAge.Seconds())
	http.SetCookie(cw.w, cw.cookie(prefix+"_session", accessToken, maxAge))
	http.SetCookie(cw.w, cw.cookie(prefix+"_refresh", refreshToken, maxAge))
}

func clearSessionCookies(ctx context.Context, prefix string) {
	cw, ok := ctx.Value(cookieWriterKey{}).(*cookieWriter)
	if !ok {
		return
	}
	http.SetCookie(cw.w, cw.cookie(prefix+"_session", "", -1))
	http.SetCookie(cw.w, cw.cookie(prefix+"_refresh", "", -1))
}

func (cw *cookieWriter) cookie(name, value string, maxAge int) *http.Cookie {
	return &http.Cookie{
		Name:     name,
		Value:    value,
		Path:     "/",
		MaxAge:   maxAge,
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
	}
}

type authError struct {
	err error
}

func (e *authError) Error() string   { return e.err.Error() }
func (e *authError) Unwrap() error   { return e.err }
func (e *authError) StatusCode() int { return apperr.HTTPStatus(e.err) }

type authResult struct {
	ctx          context.Context
	accessToken  string
	refreshToken string
}

type authenticateFunc func(ctx context.Context, accessToken, refreshToken string) (authResult, error)

func (s *Server) authenticate(ctx context.Context, in *openapi3filter.AuthenticationInput) error {
	c := echomiddleware.GetEchoContext(ctx)
	if c == nil {
		return errors.New("http.authenticate: echo context not found")
	}

	var (
		prefix string
		fn     authenticateFunc
	)
	switch in.SecuritySchemeName {
	case userCookieScheme:
		prefix, fn = userCookiePrefix, s.authenticateUser(in.RequestValidationInput.Route.Operation.OperationID)
	case agencyCookieScheme:
		prefix, fn = agencyCookiePrefix, s.authenticateStaff
	case adminCookieScheme:
		prefix, fn = adminCookiePrefix, s.authenticateAdmin
	default:
		return &authError{err: apperr.Unauthorized("ログインしてください")}
	}

	if err := authenticateWithCookies(c, prefix, fn); err != nil {
		return &authError{err: err}
	}
	return nil
}

func authenticateWithCookies(c *echo.Context, prefix string, fn authenticateFunc) error {
	ctx := c.Request().Context()
	access, refresh := cookieValue(c, prefix+"_session"), cookieValue(c, prefix+"_refresh")
	if access == "" && refresh == "" {
		return apperr.Unauthorized("ログインしてください")
	}

	res, err := fn(ctx, access, refresh)
	if err != nil {
		if apperr.IsKind(err, apperr.KindUnauthorized) {
			clearSessionCookies(ctx, prefix)
		}
		return err
	}
	if res.accessToken != "" {
		setSessionCookies(ctx, prefix, res.accessToken, res.refreshToken)
	}
	c.SetRequest(c.Request().WithContext(res.ctx))
	return nil
}

func cookieValue(c *echo.Context, name string) string {
	ck, err := c.Cookie(name)
	if err != nil {
		return ""
	}
	return ck.Value
}

func (s *Server) authUseCase() (AuthUseCase, error) {
	if s.handlers == nil || s.handlers.AuthHandler == nil {
		return nil, apperr.Unauthorized("ログインしてください")
	}
	return s.handlers.AuthHandler.uc, nil
}

func toAuthResult(out auth.AuthenticateOutput, err error) (authResult, error) {
	if err != nil {
		return authResult{}, err
	}
	return authResult{ctx: out.Context, accessToken: out.AccessToken, refreshToken: out.RefreshToken}, nil
}

func (s *Server) authenticateUser(operationID string) authenticateFunc {
	return func(ctx context.Context, access, refresh string) (authResult, error) {
		uc, err := s.authUseCase()
		if err != nil {
			return authResult{}, err
		}
		return toAuthResult(uc.AuthenticateUser(ctx, auth.AuthenticateUserInput{
			AuthenticateInput: auth.AuthenticateInput{AccessToken: access, RefreshToken: refresh},
			AllowUnregistered: slices.Contains(unregisteredUserOperations, operationID),
		}))
	}
}

func (s *Server) authenticateStaff(ctx context.Context, access, refresh string) (authResult, error) {
	uc, err := s.authUseCase()
	if err != nil {
		return authResult{}, err
	}
	return toAuthResult(uc.AuthenticateStaff(ctx, auth.AuthenticateInput{AccessToken: access, RefreshToken: refresh}))
}

func (s *Server) authenticateAdmin(ctx context.Context, access, refresh string) (authResult, error) {
	uc, err := s.authUseCase()
	if err != nil {
		return authResult{}, err
	}
	return toAuthResult(uc.AuthenticateAdmin(ctx, auth.AuthenticateInput{AccessToken: access, RefreshToken: refresh}))
}

type AuthUseCase interface {
	SignUpUser(ctx context.Context, in auth.SignUpUserInput) (auth.SignUpUserOutput, error)
	ConfirmUserSignUp(ctx context.Context, in auth.ConfirmUserSignUpInput) error
	ResendUserSignUpCode(ctx context.Context, in auth.ResendUserSignUpCodeInput) error
	CreateUserSession(ctx context.Context, in auth.CreateSessionInput) (auth.UserSessionOutput, error)
	VerifyUserSession(ctx context.Context, in auth.VerifySessionInput) (auth.UserSessionOutput, error)
	GetUserSession(ctx context.Context) (auth.UserSessionOutput, error)
	DeleteUserSession(ctx context.Context) error
	AuthenticateUser(ctx context.Context, in auth.AuthenticateUserInput) (auth.AuthenticateOutput, error)
	CreateStaffSession(ctx context.Context, in auth.CreateSessionInput) (auth.StaffSessionOutput, error)
	ChangeStaffSessionPassword(ctx context.Context, in auth.ChangeStaffSessionPasswordInput) (auth.StaffSessionOutput, error)
	VerifyStaffSession(ctx context.Context, in auth.VerifySessionInput) (auth.StaffSessionOutput, error)
	GetStaffSession(ctx context.Context) (auth.StaffSessionOutput, error)
	DeleteStaffSession(ctx context.Context) error
	AuthenticateStaff(ctx context.Context, in auth.AuthenticateInput) (auth.AuthenticateOutput, error)
	CreateAdminSession(ctx context.Context, in auth.CreateSessionInput) (auth.AdminSessionOutput, error)
	VerifyAdminSession(ctx context.Context, in auth.VerifySessionInput) (auth.AdminSessionOutput, error)
	GetAdminSession(ctx context.Context) (auth.AdminSessionOutput, error)
	DeleteAdminSession(ctx context.Context) error
	AuthenticateAdmin(ctx context.Context, in auth.AuthenticateInput) (auth.AuthenticateOutput, error)
}

type AuthHandler struct {
	uc AuthUseCase
}

func NewAuthHandler(uc AuthUseCase) *AuthHandler {
	return &AuthHandler{uc: uc}
}

func (h *AuthHandler) CreateUser(ctx context.Context, req CreateUserRequestObject) (CreateUserResponseObject, error) {
	out, err := h.uc.SignUpUser(ctx, auth.SignUpUserInput{
		Email:    string(req.Body.Email),
		Password: req.Body.Password,
	})
	if err != nil {
		return nil, err
	}
	return CreateUser201JSONResponse{
		Status: SessionStatusEMAILVERIFICATIONREQUIRED,
		Email:  openapi_types.Email(out.Email),
	}, nil
}

func (h *AuthHandler) ConfirmUser(ctx context.Context, req ConfirmUserRequestObject) (ConfirmUserResponseObject, error) {
	if err := h.uc.ConfirmUserSignUp(ctx, auth.ConfirmUserSignUpInput{
		Email: string(req.Body.Email),
		Code:  req.Body.Code,
	}); err != nil {
		return nil, err
	}
	return ConfirmUser204Response{}, nil
}

func (h *AuthHandler) ResendUserCode(ctx context.Context, req ResendUserCodeRequestObject) (ResendUserCodeResponseObject, error) {
	if err := h.uc.ResendUserSignUpCode(ctx, auth.ResendUserSignUpCodeInput{Email: string(req.Body.Email)}); err != nil {
		return nil, err
	}
	return ResendUserCode204Response{}, nil
}

func (h *AuthHandler) CreateSession(ctx context.Context, req CreateSessionRequestObject) (CreateSessionResponseObject, error) {
	out, err := h.uc.CreateUserSession(ctx, auth.CreateSessionInput{
		Email:    string(req.Body.Email),
		Password: req.Body.Password,
	})
	if err != nil {
		return nil, err
	}
	setTokenCookies(ctx, userCookiePrefix, out.AccessToken, out.RefreshToken)
	return CreateSession201JSONResponse{Body: toSession(&out)}, nil
}

func (h *AuthHandler) VerifySession(ctx context.Context, req VerifySessionRequestObject) (VerifySessionResponseObject, error) {
	out, err := h.uc.VerifyUserSession(ctx, auth.VerifySessionInput{
		Email:   string(req.Body.Email),
		Code:    req.Body.Code,
		Session: req.Body.Session,
	})
	if err != nil {
		return nil, err
	}
	setTokenCookies(ctx, userCookiePrefix, out.AccessToken, out.RefreshToken)
	return VerifySession200JSONResponse{Body: toSession(&out)}, nil
}

func (h *AuthHandler) GetSession(ctx context.Context, _ GetSessionRequestObject) (GetSessionResponseObject, error) {
	out, err := h.uc.GetUserSession(ctx)
	if err != nil {
		return nil, err
	}
	return GetSession200JSONResponse(toSession(&out)), nil
}

func (h *AuthHandler) DeleteSession(ctx context.Context, _ DeleteSessionRequestObject) (DeleteSessionResponseObject, error) {
	if err := h.uc.DeleteUserSession(ctx); err != nil {
		return nil, err
	}
	clearSessionCookies(ctx, userCookiePrefix)
	return DeleteSession204Response{}, nil
}

func (h *AuthHandler) AgencyCreateSession(ctx context.Context, req AgencyCreateSessionRequestObject) (AgencyCreateSessionResponseObject, error) {
	out, err := h.uc.CreateStaffSession(ctx, auth.CreateSessionInput{
		Email:    string(req.Body.Email),
		Password: req.Body.Password,
	})
	if err != nil {
		return nil, err
	}
	setTokenCookies(ctx, agencyCookiePrefix, out.AccessToken, out.RefreshToken)
	return AgencyCreateSession201JSONResponse{Body: toAgencySession(&out)}, nil
}

func (h *AuthHandler) AgencyChangeSessionPassword(ctx context.Context, req AgencyChangeSessionPasswordRequestObject) (AgencyChangeSessionPasswordResponseObject, error) {
	out, err := h.uc.ChangeStaffSessionPassword(ctx, auth.ChangeStaffSessionPasswordInput{
		Email:       string(req.Body.Email),
		NewPassword: req.Body.NewPassword,
		Session:     req.Body.Session,
	})
	if err != nil {
		return nil, err
	}
	setTokenCookies(ctx, agencyCookiePrefix, out.AccessToken, out.RefreshToken)
	return AgencyChangeSessionPassword200JSONResponse(toAgencySession(&out)), nil
}

func (h *AuthHandler) AgencyVerifySession(ctx context.Context, req AgencyVerifySessionRequestObject) (AgencyVerifySessionResponseObject, error) {
	out, err := h.uc.VerifyStaffSession(ctx, auth.VerifySessionInput{
		Email:   string(req.Body.Email),
		Code:    req.Body.Code,
		Session: req.Body.Session,
	})
	if err != nil {
		return nil, err
	}
	setTokenCookies(ctx, agencyCookiePrefix, out.AccessToken, out.RefreshToken)
	return AgencyVerifySession200JSONResponse{Body: toAgencySession(&out)}, nil
}

func (h *AuthHandler) AgencyGetSession(ctx context.Context, _ AgencyGetSessionRequestObject) (AgencyGetSessionResponseObject, error) {
	out, err := h.uc.GetStaffSession(ctx)
	if err != nil {
		return nil, err
	}
	return AgencyGetSession200JSONResponse(toAgencySession(&out)), nil
}

func (h *AuthHandler) AgencyDeleteSession(ctx context.Context, _ AgencyDeleteSessionRequestObject) (AgencyDeleteSessionResponseObject, error) {
	if err := h.uc.DeleteStaffSession(ctx); err != nil {
		return nil, err
	}
	clearSessionCookies(ctx, agencyCookiePrefix)
	return AgencyDeleteSession204Response{}, nil
}

func (h *AuthHandler) AdminCreateSession(ctx context.Context, req AdminCreateSessionRequestObject) (AdminCreateSessionResponseObject, error) {
	out, err := h.uc.CreateAdminSession(ctx, auth.CreateSessionInput{
		Email:    string(req.Body.Email),
		Password: req.Body.Password,
	})
	if err != nil {
		return nil, err
	}
	setTokenCookies(ctx, adminCookiePrefix, out.AccessToken, out.RefreshToken)
	return AdminCreateSession201JSONResponse(toAdminSession(&out)), nil
}

func (h *AuthHandler) AdminVerifySession(ctx context.Context, req AdminVerifySessionRequestObject) (AdminVerifySessionResponseObject, error) {
	out, err := h.uc.VerifyAdminSession(ctx, auth.VerifySessionInput{
		Email:   string(req.Body.Email),
		Code:    req.Body.Code,
		Session: req.Body.Session,
	})
	if err != nil {
		return nil, err
	}
	setTokenCookies(ctx, adminCookiePrefix, out.AccessToken, out.RefreshToken)
	return AdminVerifySession200JSONResponse{Body: toAdminSession(&out)}, nil
}

func (h *AuthHandler) AdminGetSession(ctx context.Context, _ AdminGetSessionRequestObject) (AdminGetSessionResponseObject, error) {
	out, err := h.uc.GetAdminSession(ctx)
	if err != nil {
		return nil, err
	}
	return AdminGetSession200JSONResponse(toAdminSession(&out)), nil
}

func (h *AuthHandler) AdminDeleteSession(ctx context.Context, _ AdminDeleteSessionRequestObject) (AdminDeleteSessionResponseObject, error) {
	if err := h.uc.DeleteAdminSession(ctx); err != nil {
		return nil, err
	}
	clearSessionCookies(ctx, adminCookiePrefix)
	return AdminDeleteSession204Response{}, nil
}

func setTokenCookies(ctx context.Context, prefix, accessToken, refreshToken string) {
	if accessToken != "" {
		setSessionCookies(ctx, prefix, accessToken, refreshToken)
	}
}

func toSession(out *auth.UserSessionOutput) Session {
	s := Session{Status: SessionStatus(out.Status), Email: openapi_types.Email(out.Email)}
	if out.Session != "" {
		s.Session = &out.Session
	}
	return s
}

func toAgencySession(out *auth.StaffSessionOutput) AgencySession {
	s := AgencySession{
		Status:    AgencySessionStatus(out.Status),
		Email:     openapi_types.Email(out.Email),
		LastName:  out.LastName,
		FirstName: out.FirstName,
		Role:      StaffRole(strings.ToUpper(out.Role)),
		StoreName: out.StoreName,
	}
	if out.Session != "" {
		s.Session = &out.Session
	}
	return s
}

func toAdminSession(out *auth.AdminSessionOutput) AdminSession {
	s := AdminSession{Status: AdminSessionStatus(out.Status), Email: openapi_types.Email(out.Email)}
	if out.Session != "" {
		s.Session = &out.Session
	}
	return s
}
