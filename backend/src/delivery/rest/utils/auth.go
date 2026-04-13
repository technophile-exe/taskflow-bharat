package utils

import (
	"github.com/gofiber/fiber/v2"
	"github.com/taskflow/backend/src/internal/domain"
	domain_auth "github.com/taskflow/backend/src/internal/domain/auth"
)

func GetUserID(c *fiber.Ctx) (string, error) {
	claims, ok := c.Locals("user").(*domain_auth.Claims)
	if !ok || claims == nil {
		return "", domain.UnauthorizedError("invalid user session")
	}
	return claims.UserID, nil
}
