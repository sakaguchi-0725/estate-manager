package http

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/getkin/kin-openapi/openapi3filter"
	"github.com/labstack/echo/v5"
	echomiddleware "github.com/oapi-codegen/echo-v5-middleware"

	"github.com/sakaguchi-0725/estate-manager/server/internal/apperr"
)

type Handlers struct {
	*PropertyHandler
	*UserHandler
	*AuthHandler
	*StoreApplicationHandler
	*StoreHandler
	*LineHandler
	*FavoriteHandler
	*InquiryHandler
}

var _ StrictServerInterface = (*Handlers)(nil)

type Config struct {
	Port   string
	Cookie CookieConfig
}

type Server struct {
	*echo.Echo
	addr     string
	handlers *Handlers
}

func NewServer(cfg Config) (*Server, error) {
	spec, err := GetSpec()
	if err != nil {
		return nil, fmt.Errorf("http.NewServer: %w", err)
	}

	e := echo.New()
	s := &Server{Echo: e, addr: ":" + cfg.Port}
	e.Logger = slog.Default()
	e.HTTPErrorHandler = handleError
	e.Use(withCookieWriter(cfg.Cookie))
	e.Use(echomiddleware.OapiRequestValidatorWithOptions(spec, &echomiddleware.Options{
		DoNotValidateServers: true,
		ErrorHandler:         handleValidationError,
		Options:              openapi3filter.Options{AuthenticationFunc: s.authenticate},
	}))
	return s, nil
}

func (s *Server) Routes(h *Handlers) {
	s.handlers = h
	RegisterHandlers(s.Echo, NewStrictHandler(h, nil))
}

func (s *Server) Run(ctx context.Context) error {
	sc := echo.StartConfig{Address: s.addr, HideBanner: true}
	if err := sc.Start(ctx, s.Echo); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("http.Run: %w", err)
	}
	return nil
}

type errorResponse struct {
	Code    apperr.ErrCode `json:"code"`
	Message string         `json:"message"`
}

func handleValidationError(_ *echo.Context, err *echo.HTTPError) error {
	switch err.Code {
	case http.StatusBadRequest:
		return apperr.Invalid("入力内容が正しくありません").Wrap(err)
	case http.StatusUnauthorized:
		return apperr.Unauthorized("ログインしてください").Wrap(err)
	default:
		return err
	}
}

func handleError(c *echo.Context, err error) {
	if res, uerr := echo.UnwrapResponse(c.Response()); uerr == nil && res.Committed {
		return
	}

	appErr, ok := errors.AsType[*apperr.Error](err)
	if !ok {
		appErr = fromHTTPError(err)
	}

	status := appErr.HTTPStatus()
	if status >= http.StatusInternalServerError {
		slog.ErrorContext(c.Request().Context(), "internal error", "error", err)
	}

	if werr := c.JSON(status, errorResponse{Code: appErr.ErrCode(), Message: appErr.Message()}); werr != nil {
		slog.ErrorContext(c.Request().Context(), "write error response", "error", werr)
	}
}

func fromHTTPError(err error) *apperr.Error {
	switch status := echo.StatusCode(err); {
	case status == http.StatusNotFound, status == http.StatusMethodNotAllowed:
		return apperr.NotFound("ページが見つかりません").Wrap(err)
	case status >= http.StatusBadRequest && status < http.StatusInternalServerError:
		return apperr.Invalid("入力内容が正しくありません").Wrap(err)
	default:
		return (&apperr.Error{}).Wrap(err)
	}
}
