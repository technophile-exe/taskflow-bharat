package routers

import (
	"github.com/gofiber/fiber/v2"
	controllers_auth "github.com/taskflow/backend/src/delivery/rest/controllers/auth"
)

func SetAuthRoutes(app *fiber.App, ac *controllers_auth.Controller) {
	auth := app.Group("/auth")
	auth.Post("/register", ac.Register)
	auth.Post("/login", ac.Login)
}
