package domain

import "fmt"

type ErrorKey string

const (
	ERR_INTERNAL       ErrorKey = "ERR_INTERNAL_ERROR"
	ERR_NOT_FOUND      ErrorKey = "ERR_NOT_FOUND"
	ERR_INVALID_PARAMS ErrorKey = "ERR_INVALID_PARAMS"
	ERR_FORBIDDEN      ErrorKey = "ERR_FORBIDDEN"
	ERR_UNAUTHORIZED   ErrorKey = "ERR_UNAUTHORIZED"
	ERR_CONFLICT       ErrorKey = "ERR_CONFLICT"
)

type AppError struct {
	Key    ErrorKey
	Msg    string
	Fields map[string]string
}

func (e *AppError) Error() string { return fmt.Sprintf("[%s] %s", e.Key, e.Msg) }

func InternalError(msg string) error {
	return &AppError{Key: ERR_INTERNAL, Msg: msg}
}

func InvalidParamsError(msg string, fields map[string]string) error {
	return &AppError{Key: ERR_INVALID_PARAMS, Msg: msg, Fields: fields}
}

func NotFoundError(msg string) error {
	return &AppError{Key: ERR_NOT_FOUND, Msg: msg}
}

func ForbiddenError(msg string) error {
	return &AppError{Key: ERR_FORBIDDEN, Msg: msg}
}

func UnauthorizedError(msg string) error {
	return &AppError{Key: ERR_UNAUTHORIZED, Msg: msg}
}

func ConflictError(msg string) error {
	return &AppError{Key: ERR_CONFLICT, Msg: msg}
}
