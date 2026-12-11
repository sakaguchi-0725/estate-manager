package http

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/labstack/echo/v5"
	echomiddleware "github.com/oapi-codegen/echo-v5-middleware"

	"github.com/sakaguchi-0725/estate-manager/server/internal/apperr"
)

type Server struct {
	Unimplemented
	*PropertyHandler
}

var _ StrictServerInterface = (*Server)(nil)

func NewServer(p *PropertyHandler) *Server {
	return &Server{PropertyHandler: p}
}

func NewHandler(s *Server) (*echo.Echo, error) {
	spec, err := GetSpec()
	if err != nil {
		return nil, fmt.Errorf("http.NewHandler: %w", err)
	}

	e := echo.New()
	e.Logger = slog.Default()
	e.HTTPErrorHandler = handleError
	e.Use(echomiddleware.OapiRequestValidatorWithOptions(spec, &echomiddleware.Options{
		DoNotValidateServers: true,
		ErrorHandler:         handleValidationError,
	}))
	RegisterHandlers(e, NewStrictHandler(s, nil))
	return e, nil
}

type errorResponse struct {
	Code    apperr.ErrCode `json:"code"`
	Message string         `json:"message"`
}

func handleValidationError(_ *echo.Context, err *echo.HTTPError) error {
	if err.Code == http.StatusBadRequest {
		return apperr.Invalid("入力内容が正しくありません").Wrap(err)
	}
	return err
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
