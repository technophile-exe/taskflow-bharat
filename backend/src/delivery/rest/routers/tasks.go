package routers

import (
	"github.com/gofiber/fiber/v2"
	controllers_tasks "github.com/taskflow/backend/src/delivery/rest/controllers/tasks"
	"github.com/taskflow/backend/src/delivery/rest/middlewares"
)

func SetTaskRoutes(app *fiber.App, tc *controllers_tasks.Controller, auth *middlewares.AuthMiddleware) {
	// Tasks nested under projects
	projects := app.Group("/projects", auth.VerifyToken)
	projects.Get("/:id/tasks", tc.ListByProject)
	projects.Post("/:id/tasks", tc.Create)

	// Standalone task operations
	tasks := app.Group("/tasks", auth.VerifyToken)
	tasks.Patch("/:id", tc.Update)
	tasks.Delete("/:id", tc.Delete)
}
