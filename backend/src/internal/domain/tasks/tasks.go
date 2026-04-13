package tasks

import (
	"context"
	"time"
)

type TaskStatus string

const (
	TaskTodo       TaskStatus = "todo"
	TaskInProgress TaskStatus = "in_progress"
	TaskDone       TaskStatus = "done"
)

type TaskPriority string

const (
	PriorityLow    TaskPriority = "low"
	PriorityMedium TaskPriority = "medium"
	PriorityHigh   TaskPriority = "high"
)

type Task struct {
	ID          string       `json:"id"`
	Title       string       `json:"title"`
	Description *string      `json:"description,omitempty"`
	Status      TaskStatus   `json:"status"`
	Priority    TaskPriority `json:"priority"`
	ProjectID   string       `json:"projectId"`
	AssigneeID  *string      `json:"assigneeId,omitempty"`
	CreatorID   string       `json:"creatorId"`
	DueDate     *time.Time   `json:"dueDate,omitempty"`
	CreatedAt   time.Time    `json:"createdAt"`
	UpdatedAt   time.Time    `json:"updatedAt"`
	Version     int          `json:"version"`
}

type TaskFilters struct {
	Status     *TaskStatus
	AssigneeID *string
}

type CreateTaskRequest struct {
	Title       string       `json:"title"       validate:"required,min=1,max=255"`
	Description *string      `json:"description"`
	Status      TaskStatus   `json:"status"      validate:"omitempty,oneof=todo in_progress done"`
	Priority    TaskPriority `json:"priority"    validate:"omitempty,oneof=low medium high"`
	AssigneeID  *string      `json:"assigneeId"`
	DueDate     *time.Time   `json:"dueDate"`
	CreatorID   string       `json:"-"`
}

type AssigneeCount struct {
	AssigneeID *string `json:"assigneeId"`
	Count      int     `json:"count"`
}

type UpdateTaskRequest struct {
	Title       *string       `json:"title"       validate:"omitempty,min=1,max=255"`
	Description *string       `json:"description"`
	Status      *TaskStatus   `json:"status"      validate:"omitempty,oneof=todo in_progress done"`
	Priority    *TaskPriority `json:"priority"    validate:"omitempty,oneof=low medium high"`
	AssigneeID  *string       `json:"assigneeId"`
	DueDate     *time.Time    `json:"dueDate"`
	Version     int           `json:"version"     validate:"required,min=1"`
}

type Usecase interface {
	Create(ctx context.Context, projectID, creatorID string, req CreateTaskRequest) (*Task, error)
	GetByID(ctx context.Context, id string) (*Task, error)
	ListByProject(ctx context.Context, projectID string, filters TaskFilters) ([]*Task, error)
	Update(ctx context.Context, id, userID string, req UpdateTaskRequest) (*Task, error)
	Delete(ctx context.Context, id, userID string) error
	CountByProjectGrouped(ctx context.Context, projectID string) (byStatus map[string]int, byAssignee []AssigneeCount, err error)
}

type Repository interface {
	Create(ctx context.Context, task *Task) error
	GetByID(ctx context.Context, id string) (*Task, error)
	ListByProject(ctx context.Context, projectID string, filters TaskFilters) ([]*Task, error)
	Update(ctx context.Context, id, userID string, req UpdateTaskRequest) (*Task, error)
	Delete(ctx context.Context, id, userID string) error
	DeleteByProjectID(ctx context.Context, projectID string) error
	CountByProjectGrouped(ctx context.Context, projectID string) (byStatus map[string]int, byAssignee []AssigneeCount, err error)
}
