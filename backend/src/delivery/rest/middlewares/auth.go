package middlewares

import (
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
	"github.com/taskflow/backend/src/internal/domain"
	domain_auth "github.com/taskflow/backend/src/internal/domain/auth"
	"github.com/taskflow/backend/src/utils"
)

type AuthMiddleware struct {
	cfg *utils.Config
}

func NewAuthMiddleware(cfg *utils.Config) *AuthMiddleware {
	return &AuthMiddleware{cfg: cfg}
}

func (m *AuthMiddleware) VerifyToken(c *fiber.Ctx) error {
	authHeader := c.Get("Authorization")
	if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
		return domain.UnauthorizedError("missing or invalid authorization header")
	}

	tokenStr := strings.TrimPrefix(authHeader, "Bearer ")
	claims := &domain_auth.Claims{}

	token, err := jwt.ParseWithClaims(tokenStr, claims, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, domain.UnauthorizedError("unexpected signing method")
		}
		return []byte(m.cfg.JWTSecret), nil
	})
	if err != nil || !token.Valid {
		return domain.UnauthorizedError("invalid or expired token")
	}

	c.Locals("user", claims)
	return c.Next()
}
