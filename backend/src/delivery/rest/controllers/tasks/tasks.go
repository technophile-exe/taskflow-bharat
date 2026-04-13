package tasks

import (
	"github.com/gofiber/fiber/v2"
	"github.com/taskflow/backend/src/internal/domain"
	domain_projects "github.com/taskflow/backend/src/internal/domain/projects"
	domain_tasks "github.com/taskflow/backend/src/internal/domain/tasks"
	common_utils "github.com/taskflow/backend/src/packages/common_utils"
	rest_utils "github.com/taskflow/backend/src/delivery/rest/utils"
)

type Controller struct {
	projectsUsecase domain_projects.Usecase
}

func NewTasksController(projectsUsecase domain_projects.Usecase) *Controller {
	return &Controller{projectsUsecase: projectsUsecase}
}

func (tc *Controller) ListByProject(c *fiber.Ctx) error {
	userID, err := rest_utils.GetUserID(c)
	if err != nil {
		return err
	}

	projectID := c.Params("id")
	filters := domain_tasks.TaskFilters{}
	if s := c.Query("status"); s != "" {
		status := domain_tasks.TaskStatus(s)
		filters.Status = &status
	}
	if a := c.Query("assignee"); a != "" {
		filters.AssigneeID = &a
	}

	taskList, err := tc.projectsUsecase.ListTasks(c.UserContext(), projectID, userID, filters)
	if err != nil {
		return err
	}
	return rest_utils.SendSuccess(c, taskList)
}

func (tc *Controller) Create(c *fiber.Ctx) error {
	userID, err := rest_utils.GetUserID(c)
	if err != nil {
		return err
	}

	projectID := c.Params("id")
	var req domain_tasks.CreateTaskRequest
	if err := c.BodyParser(&req); err != nil {
		return domain.InvalidParamsError("invalid request body", nil)
	}
	if fields, err := common_utils.ValidateStruct(req); err != nil {
		return domain.InvalidParamsError("validation failed", fields)
	}

	idempotencyKey := c.Get("Idempotency-Key")
	task, err := tc.projectsUsecase.CreateTask(c.UserContext(), projectID, userID, idempotencyKey, req)
	if err != nil {
		return err
	}
	return rest_utils.SendCreated(c, task)
}

func (tc *Controller) Update(c *fiber.Ctx) error {
	userID, err := rest_utils.GetUserID(c)
	if err != nil {
		return err
	}

	id := c.Params("id")
	var req domain_tasks.UpdateTaskRequest
	if err := c.BodyParser(&req); err != nil {
		return domain.InvalidParamsError("invalid request body", nil)
	}
	if fields, err := common_utils.ValidateStruct(req); err != nil {
		return domain.InvalidParamsError("validation failed", fields)
	}

	task, err := tc.projectsUsecase.UpdateTask(c.UserContext(), id, userID, req)
	if err != nil {
		return err
	}
	return rest_utils.SendSuccess(c, task)
}

func (tc *Controller) Delete(c *fiber.Ctx) error {
	userID, err := rest_utils.GetUserID(c)
	if err != nil {
		return err
	}

	id := c.Params("id")
	if err := tc.projectsUsecase.DeleteTask(c.UserContext(), id, userID); err != nil {
		return err
	}
	return rest_utils.SendSuccess(c, nil)
}
