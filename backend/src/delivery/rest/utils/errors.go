package utils

import (
	"github.com/gofiber/fiber/v2"
	"github.com/taskflow/backend/src/internal/domain"
)

func ErrorHandler(c *fiber.Ctx, err error) error {
	if ae, ok := err.(*domain.AppError); ok {
		switch ae.Key {
		case domain.ERR_UNAUTHORIZED:
			return SendError(c, fiber.StatusUnauthorized, string(domain.ERR_UNAUTHORIZED), ae.Msg)
		case domain.ERR_FORBIDDEN:
			return SendError(c, fiber.StatusForbidden, string(domain.ERR_FORBIDDEN), ae.Msg)
		case domain.ERR_CONFLICT:
			return SendError(c, fiber.StatusConflict, string(domain.ERR_CONFLICT), ae.Msg)
		case domain.ERR_NOT_FOUND:
			return SendError(c, fiber.StatusNotFound, string(domain.ERR_NOT_FOUND), ae.Msg)
		case domain.ERR_INVALID_PARAMS:
			return SendError(c, fiber.StatusBadRequest, string(domain.ERR_INVALID_PARAMS), ae.Msg, ae.Fields)
		default:
			return SendError(c, fiber.StatusInternalServerError, string(domain.ERR_INTERNAL), ae.Msg)
		}
	}

	// Fiber native errors (e.g. 404 from unmatched route)
	if fe, ok := err.(*fiber.Error); ok {
		return SendError(c, fe.Code, "ERR_HTTP", fe.Message)
	}

	return SendError(c, fiber.StatusInternalServerError, string(domain.ERR_INTERNAL), "an unexpected error occurred")
}
