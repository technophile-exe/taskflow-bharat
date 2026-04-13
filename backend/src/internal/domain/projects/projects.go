package projects

import (
	"context"
	"time"

	domain_tasks "github.com/taskflow/backend/src/internal/domain/tasks"
)

type ProjectStats struct {
	ByStatus   map[string]int           `json:"byStatus"`
	ByAssignee []domain_tasks.AssigneeCount `json:"byAssignee"`
}

type Project struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description *string   `json:"description,omitempty"`
	OwnerID     string    `json:"ownerId"`
	CreatedAt   time.Time `json:"createdAt"`
}

// ProjectWithTasks is returned by GET /projects/:id.
type ProjectWithTasks struct {
	Project
	Tasks []*domain_tasks.Task `json:"tasks"`
}

type CreateProjectRequest struct {
	Name        string  `json:"name"        validate:"required,min=1,max=255"`
	Description *string `json:"description"`
}

type UpdateProjectRequest struct {
	Name        *string `json:"name"        validate:"omitempty,min=1,max=255"`
	Description *string `json:"description"`
}

type Usecase interface {
	Create(ctx context.Context, ownerID string, req CreateProjectRequest) (*Project, error)
	List(ctx context.Context, userID string) ([]*Project, error)
	GetByID(ctx context.Context, id, userID string) (*ProjectWithTasks, error)
	Update(ctx context.Context, id, userID string, req UpdateProjectRequest) (*Project, error)
	Delete(ctx context.Context, id, userID string) error
	Stats(ctx context.Context, id, userID string) (*ProjectStats, error)
	// task orchestration — authorization lives here
	CreateTask(ctx context.Context, projectID, userID, idempotencyKey string, req domain_tasks.CreateTaskRequest) (*domain_tasks.Task, error)
	ListTasks(ctx context.Context, projectID, userID string, filters domain_tasks.TaskFilters) ([]*domain_tasks.Task, error)
	UpdateTask(ctx context.Context, taskID, userID string, req domain_tasks.UpdateTaskRequest) (*domain_tasks.Task, error)
	DeleteTask(ctx context.Context, taskID, userID string) error
}

type Repository interface {
	Create(ctx context.Context, project *Project) error
	GetByID(ctx context.Context, id string) (*Project, error)
	List(ctx context.Context, userID string) ([]*Project, error)
	Update(ctx context.Context, id string, req UpdateProjectRequest) (*Project, error)
	Delete(ctx context.Context, id string) error
}
