package rest

import (
	"fmt"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/compress"
	"github.com/gofiber/fiber/v2/middleware/cors"
	fiber_logger "github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	controllers_auth "github.com/taskflow/backend/src/delivery/rest/controllers/auth"
	controllers_projects "github.com/taskflow/backend/src/delivery/rest/controllers/projects"
	controllers_tasks "github.com/taskflow/backend/src/delivery/rest/controllers/tasks"
	"github.com/taskflow/backend/src/delivery/rest/middlewares"
	"github.com/taskflow/backend/src/delivery/rest/routers"
	rest_utils "github.com/taskflow/backend/src/delivery/rest/utils"
	"github.com/taskflow/backend/src/internal/usecase"
	"github.com/taskflow/backend/src/utils"
)

type RestDelivery struct {
	app *fiber.App
}

func NewRestDelivery(cfg *utils.Config, uc usecase.Usecases) *RestDelivery {
	app := fiber.New(fiber.Config{
		ErrorHandler: rest_utils.ErrorHandler,
	})

	app.Use(recover.New())
	app.Use(compress.New())
	app.Use(cors.New())
	app.Use(fiber_logger.New())

	authMiddleware := middlewares.NewAuthMiddleware(cfg)
	authController := controllers_auth.NewAuthController(uc.Auth)
	projectsController := controllers_projects.NewProjectsController(uc.Projects)
	tasksController := controllers_tasks.NewTasksController(uc.Projects)

	routers.SetAuthRoutes(app, authController)
	routers.SetProjectRoutes(app, projectsController, authMiddleware)
	routers.SetTaskRoutes(app, tasksController, authMiddleware)

	return &RestDelivery{app: app}
}

func (rd *RestDelivery) App() *fiber.App {
	return rd.app
}

func (rd *RestDelivery) Start(port int) {
	if err := rd.app.Listen(fmt.Sprintf(":%d", port)); err != nil {
		panic("server failed to start: " + err.Error())
	}
}

func (rd *RestDelivery) Shutdown() error {
	return rd.app.Shutdown()
}
