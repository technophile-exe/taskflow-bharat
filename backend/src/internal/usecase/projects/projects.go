package projects

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"github.com/taskflow/backend/src/internal/domain"
	domain_projects "github.com/taskflow/backend/src/internal/domain/projects"
	domain_tasks "github.com/taskflow/backend/src/internal/domain/tasks"
	"github.com/taskflow/backend/src/utils"
)

type projectsUsecase struct {
	cfg          *utils.Config
	projectsRepo domain_projects.Repository
	tasksUsecase domain_tasks.Usecase
	redis        *redis.Client
}

func NewProjectsUsecase(cfg *utils.Config, projectsRepo domain_projects.Repository, tasksUsecase domain_tasks.Usecase, redisClient *redis.Client) domain_projects.Usecase {
	return &projectsUsecase{
		cfg:          cfg,
		projectsRepo: projectsRepo,
		tasksUsecase: tasksUsecase,
		redis:        redisClient,
	}
}

func (u *projectsUsecase) Create(ctx context.Context, ownerID string, req domain_projects.CreateProjectRequest) (*domain_projects.Project, error) {
	project := &domain_projects.Project{
		ID:          uuid.New().String(),
		Name:        req.Name,
		Description: req.Description,
		OwnerID:     ownerID,
		CreatedAt:   time.Now().UTC(),
	}
	if err := u.projectsRepo.Create(ctx, project); err != nil {
		return nil, err
	}
	return project, nil
}

func (u *projectsUsecase) List(ctx context.Context, userID string) ([]*domain_projects.Project, error) {
	return u.projectsRepo.List(ctx, userID)
}

func (u *projectsUsecase) GetByID(ctx context.Context, id, userID string) (*domain_projects.ProjectWithTasks, error) {
	// TODO: wrap in REPEATABLE READ transaction to eliminate phantom read
	project, err := u.projectsRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if project.OwnerID != userID {
		assigneeID := userID
		assigned, err := u.tasksUsecase.ListByProject(ctx, id, domain_tasks.TaskFilters{AssigneeID: &assigneeID})
		if err != nil || len(assigned) == 0 {
			return nil, domain.ForbiddenError("access denied")
		}
	}

	tasks, err := u.tasksUsecase.ListByProject(ctx, id, domain_tasks.TaskFilters{})
	if err != nil {
		return nil, err
	}
	if tasks == nil {
		tasks = []*domain_tasks.Task{}
	}

	return &domain_projects.ProjectWithTasks{
		Project: *project,
		Tasks:   tasks,
	}, nil
}

func (u *projectsUsecase) Update(ctx context.Context, id, userID string, req domain_projects.UpdateProjectRequest) (*domain_projects.Project, error) {
	project, err := u.projectsRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if project.OwnerID != userID {
		return nil, domain.ForbiddenError("access denied")
	}
	return u.projectsRepo.Update(ctx, id, req)
}

func (u *projectsUsecase) Delete(ctx context.Context, id, userID string) error {
	project, err := u.projectsRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if project.OwnerID != userID {
		return domain.ForbiddenError("access denied")
	}
	return u.projectsRepo.Delete(ctx, id)
}

func (u *projectsUsecase) Stats(ctx context.Context, id, userID string) (*domain_projects.ProjectStats, error) {
	project, err := u.projectsRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if project.OwnerID != userID {
		assigneeID := userID
		assigned, err := u.tasksUsecase.ListByProject(ctx, id, domain_tasks.TaskFilters{AssigneeID: &assigneeID})
		if err != nil || len(assigned) == 0 {
			return nil, domain.ForbiddenError("access denied")
		}
	}

	byStatus, byAssignee, err := u.tasksUsecase.CountByProjectGrouped(ctx, id)
	if err != nil {
		return nil, err
	}
	if byAssignee == nil {
		byAssignee = []domain_tasks.AssigneeCount{}
	}

	return &domain_projects.ProjectStats{
		ByStatus:   byStatus,
		ByAssignee: byAssignee,
	}, nil
}

func (u *projectsUsecase) CreateTask(ctx context.Context, projectID, userID, idempotencyKey string, req domain_tasks.CreateTaskRequest) (*domain_tasks.Task, error) {
	// Short-circuit on idempotency key before touching the DB.
	// Omitting the header skips deduplication entirely — no guarantee.
	if idempotencyKey != "" {
		taskID, err := u.redis.Get(ctx, "idempotency:"+idempotencyKey).Result()
		switch {
		case err == nil:
			// Cache hit — return the previously created task.
			return u.tasksUsecase.GetByID(ctx, taskID)
		case errors.Is(err, redis.Nil):
			// Key not found — normal first-time path, fall through.
		default:
			// Redis is unreachable. Fail the request rather than silently
			// creating a duplicate. The client can retry once Redis recovers.
			return nil, domain.InternalError(fmt.Sprintf("idempotency store unavailable: %s", err.Error()))
		}
	}

	project, err := u.projectsRepo.GetByID(ctx, projectID)
	if err != nil {
		return nil, err
	}
	if project.OwnerID != userID {
		return nil, domain.ForbiddenError("access denied")
	}

	task, err := u.tasksUsecase.Create(ctx, projectID, userID, req)
	if err != nil {
		return nil, err
	}

	if idempotencyKey != "" {
		if err := u.redis.Set(ctx, "idempotency:"+idempotencyKey, task.ID, 24*time.Hour).Err(); err != nil {
			// Task was created but key couldn't be stored. A retry will create
			// a duplicate. Return an error so the client knows to investigate
			// rather than silently losing the deduplication guarantee.
			return nil, domain.InternalError(fmt.Sprintf("task created but idempotency key could not be stored: %s", err.Error()))
		}
	}
	return task, nil
}

func (u *projectsUsecase) ListTasks(ctx context.Context, projectID, userID string, filters domain_tasks.TaskFilters) ([]*domain_tasks.Task, error) {
	project, err := u.projectsRepo.GetByID(ctx, projectID)
	if err != nil {
		return nil, err
	}
	if project.OwnerID != userID {
		return nil, domain.ForbiddenError("access denied")
	}
	return u.tasksUsecase.ListByProject(ctx, projectID, filters)
}

func (u *projectsUsecase) UpdateTask(ctx context.Context, taskID, userID string, req domain_tasks.UpdateTaskRequest) (*domain_tasks.Task, error) {
	return u.tasksUsecase.Update(ctx, taskID, userID, req)
}

func (u *projectsUsecase) DeleteTask(ctx context.Context, taskID, userID string) error {
	return u.tasksUsecase.Delete(ctx, taskID, userID)
}
