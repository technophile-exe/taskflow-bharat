package projects

import (
	"github.com/gofiber/fiber/v2"
	"github.com/taskflow/backend/src/internal/domain"
	domain_projects "github.com/taskflow/backend/src/internal/domain/projects"
	common_utils "github.com/taskflow/backend/src/packages/common_utils"
	rest_utils "github.com/taskflow/backend/src/delivery/rest/utils"
)

type Controller struct {
	projectsUsecase domain_projects.Usecase
}

func NewProjectsController(projectsUsecase domain_projects.Usecase) *Controller {
	return &Controller{projectsUsecase: projectsUsecase}
}

func (pc *Controller) List(c *fiber.Ctx) error {
	userID, err := rest_utils.GetUserID(c)
	if err != nil {
		return err
	}

	projects, err := pc.projectsUsecase.List(c.UserContext(), userID)
	if err != nil {
		return err
	}
	return rest_utils.SendSuccess(c, projects)
}

func (pc *Controller) Create(c *fiber.Ctx) error {
	userID, err := rest_utils.GetUserID(c)
	if err != nil {
		return err
	}

	var req domain_projects.CreateProjectRequest
	if err := c.BodyParser(&req); err != nil {
		return domain.InvalidParamsError("invalid request body", nil)
	}
	if fields, err := common_utils.ValidateStruct(req); err != nil {
		return domain.InvalidParamsError("validation failed", fields)
	}

	project, err := pc.projectsUsecase.Create(c.UserContext(), userID, req)
	if err != nil {
		return err
	}
	return rest_utils.SendCreated(c, project)
}

func (pc *Controller) GetByID(c *fiber.Ctx) error {
	userID, err := rest_utils.GetUserID(c)
	if err != nil {
		return err
	}

	id := c.Params("id")
	project, err := pc.projectsUsecase.GetByID(c.UserContext(), id, userID)
	if err != nil {
		return err
	}
	return rest_utils.SendSuccess(c, project)
}

func (pc *Controller) Update(c *fiber.Ctx) error {
	userID, err := rest_utils.GetUserID(c)
	if err != nil {
		return err
	}

	id := c.Params("id")
	var req domain_projects.UpdateProjectRequest
	if err := c.BodyParser(&req); err != nil {
		return domain.InvalidParamsError("invalid request body", nil)
	}
	if fields, err := common_utils.ValidateStruct(req); err != nil {
		return domain.InvalidParamsError("validation failed", fields)
	}

	project, err := pc.projectsUsecase.Update(c.UserContext(), id, userID, req)
	if err != nil {
		return err
	}
	return rest_utils.SendSuccess(c, project)
}

func (pc *Controller) Delete(c *fiber.Ctx) error {
	userID, err := rest_utils.GetUserID(c)
	if err != nil {
		return err
	}

	id := c.Params("id")
	if err := pc.projectsUsecase.Delete(c.UserContext(), id, userID); err != nil {
		return err
	}
	return rest_utils.SendSuccess(c, nil)
}

func (pc *Controller) Stats(c *fiber.Ctx) error {
	userID, err := rest_utils.GetUserID(c)
	if err != nil {
		return err
	}

	id := c.Params("id")
	stats, err := pc.projectsUsecase.Stats(c.UserContext(), id, userID)
	if err != nil {
		return err
	}
	return rest_utils.SendSuccess(c, stats)
}
