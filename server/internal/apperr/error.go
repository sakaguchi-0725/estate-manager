package apperr

import (
	"errors"
	"fmt"
	"net/http"
)

type Kind int

const (
	KindInternal Kind = iota
	KindInvalid
	KindUnauthorized
	KindForbidden
	KindNotFound
	KindConflict
	KindTooManyRequests
)

type ErrCode string

const (
	ErrCodeInternal           ErrCode = "INTERNAL"
	ErrCodeInvalidArgument    ErrCode = "INVALID_ARGUMENT"
	ErrCodeUnauthenticated    ErrCode = "UNAUTHENTICATED"
	ErrCodePermissionDenied   ErrCode = "PERMISSION_DENIED"
	ErrCodeNotFound           ErrCode = "NOT_FOUND"
	ErrCodeAlreadyExists      ErrCode = "ALREADY_EXISTS"
	ErrCodeFailedPrecondition ErrCode = "FAILED_PRECONDITION"
	ErrCodeResourceExhausted  ErrCode = "RESOURCE_EXHAUSTED"
)

type Error struct {
	kind    Kind
	code    ErrCode
	message string
	op      string
	err     error
}

func (e *Error) Error() string {
	var msg string
	switch {
	case e.op != "" && e.message != "":
		msg = e.op + ": " + e.message
	case e.op != "":
		msg = e.op
	default:
		msg = e.message
	}
	if e.err != nil {
		if msg == "" {
			return e.err.Error()
		}
		return msg + ": " + e.err.Error()
	}
	return msg
}

func (e *Error) Unwrap() error { return e.err }

func (e *Error) ErrCode() ErrCode {
	if e.code != "" {
		return e.code
	}
	switch e.kind {
	case KindInvalid:
		return ErrCodeInvalidArgument
	case KindUnauthorized:
		return ErrCodeUnauthenticated
	case KindForbidden:
		return ErrCodePermissionDenied
	case KindNotFound:
		return ErrCodeNotFound
	case KindConflict:
		return ErrCodeFailedPrecondition
	case KindTooManyRequests:
		return ErrCodeResourceExhausted
	default:
		return ErrCodeInternal
	}
}

func (e *Error) HTTPStatus() int {
	switch e.kind {
	case KindInvalid:
		return http.StatusBadRequest
	case KindUnauthorized:
		return http.StatusUnauthorized
	case KindForbidden:
		return http.StatusForbidden
	case KindNotFound:
		return http.StatusNotFound
	case KindConflict:
		return http.StatusConflict
	case KindTooManyRequests:
		return http.StatusTooManyRequests
	default:
		return http.StatusInternalServerError
	}
}

func (e *Error) Message() string {
	if e.HTTPStatus() >= http.StatusInternalServerError {
		return "予期しないエラーが発生しました"
	}
	return e.message
}

func (e *Error) WithCode(code ErrCode) *Error {
	e.code = code
	return e
}

func (e *Error) WithOp(op string) *Error {
	e.op = op
	return e
}

func (e *Error) Wrap(err error) *Error {
	e.err = err
	return e
}

func message(format string, args ...any) string {
	if len(args) == 0 {
		return format
	}
	return fmt.Sprintf(format, args...)
}

func Invalid(format string, args ...any) *Error {
	return &Error{kind: KindInvalid, message: message(format, args...)}
}

func Unauthorized(format string, args ...any) *Error {
	return &Error{kind: KindUnauthorized, message: message(format, args...)}
}

func Forbidden(format string, args ...any) *Error {
	return &Error{kind: KindForbidden, message: message(format, args...)}
}

func NotFound(format string, args ...any) *Error {
	return &Error{kind: KindNotFound, message: message(format, args...)}
}

func Conflict(format string, args ...any) *Error {
	return &Error{kind: KindConflict, message: message(format, args...)}
}

func AlreadyExists(format string, args ...any) *Error {
	return &Error{kind: KindConflict, code: ErrCodeAlreadyExists, message: message(format, args...)}
}

func TooManyRequests(format string, args ...any) *Error {
	return &Error{kind: KindTooManyRequests, message: message(format, args...)}
}

func HTTPStatus(err error) int {
	if e, ok := errors.AsType[*Error](err); ok {
		return e.HTTPStatus()
	}
	return http.StatusInternalServerError
}

func ErrorCode(err error) ErrCode {
	if e, ok := errors.AsType[*Error](err); ok {
		return e.ErrCode()
	}
	return ErrCodeInternal
}

func IsKind(err error, kind Kind) bool {
	if e, ok := errors.AsType[*Error](err); ok {
		return e.kind == kind
	}
	return false
}
