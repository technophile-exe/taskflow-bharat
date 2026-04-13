package routers

import (
	"github.com/gofiber/fiber/v2"
	controllers_projects "github.com/taskflow/backend/src/delivery/rest/controllers/projects"
	"github.com/taskflow/backend/src/delivery/rest/middlewares"
)

func SetProjectRoutes(app *fiber.App, pc *controllers_projects.Controller, auth *middlewares.AuthMiddleware) {
	projects := app.Group("/projects", auth.VerifyToken)
	projects.Get("/", pc.List)
	projects.Post("/", pc.Create)
	projects.Get("/:id", pc.GetByID)
	projects.Get("/:id/stats", pc.Stats)
	projects.Patch("/:id", pc.Update)
	projects.Delete("/:id", pc.Delete)
}
