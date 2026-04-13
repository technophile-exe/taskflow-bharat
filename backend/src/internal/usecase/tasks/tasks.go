package tasks

import (
	"context"
	"time"

	"github.com/google/uuid"
	domain_tasks "github.com/taskflow/backend/src/internal/domain/tasks"
	"github.com/taskflow/backend/src/utils"
)

type tasksUsecase struct {
	cfg       *utils.Config
	tasksRepo domain_tasks.Repository
}

func NewTasksUsecase(cfg *utils.Config, tasksRepo domain_tasks.Repository) domain_tasks.Usecase {
	return &tasksUsecase{
		cfg:       cfg,
		tasksRepo: tasksRepo,
	}
}

func (u *tasksUsecase) Create(ctx context.Context, projectID, creatorID string, req domain_tasks.CreateTaskRequest) (*domain_tasks.Task, error) {
	status := req.Status
	if status == "" {
		status = domain_tasks.TaskTodo
	}
	priority := req.Priority
	if priority == "" {
		priority = domain_tasks.PriorityMedium
	}

	now := time.Now().UTC()
	task := &domain_tasks.Task{
		ID:          uuid.New().String(),
		Title:       req.Title,
		Description: req.Description,
		Status:      status,
		Priority:    priority,
		ProjectID:   projectID,
		AssigneeID:  req.AssigneeID,
		CreatorID:   creatorID,
		DueDate:     req.DueDate,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	if err := u.tasksRepo.Create(ctx, task); err != nil {
		return nil, err
	}
	// version is set by DB default (1); re-fetch to get accurate version
	task.Version = 1
	return task, nil
}

func (u *tasksUsecase) GetByID(ctx context.Context, id string) (*domain_tasks.Task, error) {
	return u.tasksRepo.GetByID(ctx, id)
}

func (u *tasksUsecase) ListByProject(ctx context.Context, projectID string, filters domain_tasks.TaskFilters) ([]*domain_tasks.Task, error) {
	return u.tasksRepo.ListByProject(ctx, projectID, filters)
}

func (u *tasksUsecase) Update(ctx context.Context, id, userID string, req domain_tasks.UpdateTaskRequest) (*domain_tasks.Task, error) {
	return u.tasksRepo.Update(ctx, id, userID, req)
}

func (u *tasksUsecase) Delete(ctx context.Context, id, userID string) error {
	return u.tasksRepo.Delete(ctx, id, userID)
}

func (u *tasksUsecase) CountByProjectGrouped(ctx context.Context, projectID string) (byStatus map[string]int, byAssignee []domain_tasks.AssigneeCount, err error) {
	return u.tasksRepo.CountByProjectGrouped(ctx, projectID)
}
