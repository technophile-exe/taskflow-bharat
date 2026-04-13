package tasks

import (
	"context"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/taskflow/backend/src/internal/domain"
	domain_tasks "github.com/taskflow/backend/src/internal/domain/tasks"
)

type pgxTasksRepo struct {
	pool *pgxpool.Pool
}

func NewPgxTasksRepository(pool *pgxpool.Pool) domain_tasks.Repository {
	return &pgxTasksRepo{pool: pool}
}

func (r *pgxTasksRepo) taskExists(ctx context.Context, id string) (bool, error) {
	var exists bool
	err := r.pool.QueryRow(ctx,
		`SELECT EXISTS(SELECT 1 FROM tasks WHERE id = $1)`, id,
	).Scan(&exists)
	return exists, err
}

func (r *pgxTasksRepo) Create(ctx context.Context, task *domain_tasks.Task) error {
	_, err := r.pool.Exec(ctx,
		`INSERT INTO tasks (id, title, description, status, priority, project_id, assignee_id, creator_id, due_date, created_at, updated_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)`,
		task.ID, task.Title, task.Description, task.Status, task.Priority,
		task.ProjectID, task.AssigneeID, task.CreatorID, task.DueDate, task.CreatedAt, task.UpdatedAt,
	)
	if err != nil {
		return domain.InternalError(err.Error())
	}
	return nil
}

func (r *pgxTasksRepo) GetByID(ctx context.Context, id string) (*domain_tasks.Task, error) {
	task := &domain_tasks.Task{}
	err := r.pool.QueryRow(ctx,
		`SELECT id, title, description, status, priority, project_id, assignee_id, creator_id, due_date, created_at, updated_at, version
		 FROM tasks WHERE id = $1`,
		id,
	).Scan(
		&task.ID, &task.Title, &task.Description, &task.Status, &task.Priority,
		&task.ProjectID, &task.AssigneeID, &task.CreatorID, &task.DueDate, &task.CreatedAt, &task.UpdatedAt, &task.Version,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, domain.NotFoundError("task not found")
		}
		return nil, domain.InternalError(err.Error())
	}
	return task, nil
}

func (r *pgxTasksRepo) ListByProject(ctx context.Context, projectID string, filters domain_tasks.TaskFilters) ([]*domain_tasks.Task, error) {
	conditions := []string{"project_id = $1"}
	args := []any{projectID}
	argIdx := 2

	if filters.Status != nil {
		conditions = append(conditions, fmt.Sprintf("status = $%d", argIdx))
		args = append(args, *filters.Status)
		argIdx++
	}
	if filters.AssigneeID != nil {
		conditions = append(conditions, fmt.Sprintf("assignee_id = $%d", argIdx))
		args = append(args, *filters.AssigneeID)
		argIdx++
	}
	_ = argIdx

	query := fmt.Sprintf(
		`SELECT id, title, description, status, priority, project_id, assignee_id, creator_id, due_date, created_at, updated_at, version
		 FROM tasks WHERE %s ORDER BY created_at DESC`,
		strings.Join(conditions, " AND "),
	)

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, domain.InternalError(err.Error())
	}
	defer rows.Close()

	var tasks []*domain_tasks.Task
	for rows.Next() {
		t := &domain_tasks.Task{}
		if err := rows.Scan(
			&t.ID, &t.Title, &t.Description, &t.Status, &t.Priority,
			&t.ProjectID, &t.AssigneeID, &t.CreatorID, &t.DueDate, &t.CreatedAt, &t.UpdatedAt, &t.Version,
		); err != nil {
			return nil, domain.InternalError(err.Error())
		}
		tasks = append(tasks, t)
	}
	if err := rows.Err(); err != nil {
		return nil, domain.InternalError(err.Error())
	}
	return tasks, nil
}

// Update applies a partial update atomically verifying project ownership and version.
// Returns ConflictError if version is stale, NotFoundError if task doesn't exist or userID is not the project owner.
func (r *pgxTasksRepo) Update(ctx context.Context, id, userID string, req domain_tasks.UpdateTaskRequest) (*domain_tasks.Task, error) {
	setClauses := []string{}
	args := []any{}
	argIdx := 1

	if req.Title != nil {
		setClauses = append(setClauses, fmt.Sprintf("t.title = $%d", argIdx))
		args = append(args, *req.Title)
		argIdx++
	}
	if req.Description != nil {
		setClauses = append(setClauses, fmt.Sprintf("t.description = $%d", argIdx))
		args = append(args, *req.Description)
		argIdx++
	}
	if req.Status != nil {
		setClauses = append(setClauses, fmt.Sprintf("t.status = $%d", argIdx))
		args = append(args, *req.Status)
		argIdx++
	}
	if req.Priority != nil {
		setClauses = append(setClauses, fmt.Sprintf("t.priority = $%d", argIdx))
		args = append(args, *req.Priority)
		argIdx++
	}
	if req.AssigneeID != nil {
		setClauses = append(setClauses, fmt.Sprintf("t.assignee_id = $%d", argIdx))
		args = append(args, *req.AssigneeID)
		argIdx++
	}
	if req.DueDate != nil {
		setClauses = append(setClauses, fmt.Sprintf("t.due_date = $%d", argIdx))
		args = append(args, *req.DueDate)
		argIdx++
	}

	// Always set updated_at; trigger will also bump version
	setClauses = append(setClauses, "t.updated_at = NOW()")

	// $argIdx = task id, $argIdx+1 = version, $argIdx+2 = userID
	args = append(args, id, req.Version, userID)
	idIdx := argIdx
	versionIdx := argIdx + 1
	userIdx := argIdx + 2

	query := fmt.Sprintf(`
		UPDATE tasks t
		SET    %s
		FROM   projects p
		WHERE  t.id         = $%d
		  AND  t.version    = $%d
		  AND  t.project_id = p.id
		  AND  p.owner_id   = $%d
		RETURNING t.id, t.title, t.description, t.status, t.priority,
		          t.project_id, t.assignee_id, t.creator_id,
		          t.due_date, t.created_at, t.updated_at, t.version`,
		strings.Join(setClauses, ", "), idIdx, versionIdx, userIdx,
	)

	task := &domain_tasks.Task{}
	err := r.pool.QueryRow(ctx, query, args...).Scan(
		&task.ID, &task.Title, &task.Description, &task.Status, &task.Priority,
		&task.ProjectID, &task.AssigneeID, &task.CreatorID,
		&task.DueDate, &task.CreatedAt, &task.UpdatedAt, &task.Version,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			exists, _ := r.taskExists(ctx, id)
			if !exists {
				return nil, domain.NotFoundError("task not found")
			}
			return nil, domain.ConflictError("task was modified by another request or access denied; re-fetch and retry")
		}
		return nil, domain.InternalError(err.Error())
	}
	return task, nil
}

// Delete removes a task if userID is the project owner OR the task creator.
func (r *pgxTasksRepo) Delete(ctx context.Context, id, userID string) error {
	tag, err := r.pool.Exec(ctx, `
		DELETE FROM tasks t
		USING  projects p
		WHERE  t.id         = $1
		  AND  t.project_id = p.id
		  AND  (p.owner_id = $2 OR t.creator_id = $2)`,
		id, userID,
	)
	if err != nil {
		return domain.InternalError(err.Error())
	}
	if tag.RowsAffected() == 0 {
		exists, _ := r.taskExists(ctx, id)
		if !exists {
			return domain.NotFoundError("task not found")
		}
		return domain.NotFoundError("task not found or access denied")
	}
	return nil
}

func (r *pgxTasksRepo) DeleteByProjectID(ctx context.Context, projectID string) error {
	_, err := r.pool.Exec(ctx, `DELETE FROM tasks WHERE project_id = $1`, projectID)
	if err != nil {
		return domain.InternalError(err.Error())
	}
	return nil
}

func (r *pgxTasksRepo) CountByProjectGrouped(ctx context.Context, projectID string) (map[string]int, []domain_tasks.AssigneeCount, error) {
	byStatus := make(map[string]int)
	rows, err := r.pool.Query(ctx,
		`SELECT status::text, COUNT(*) FROM tasks WHERE project_id = $1 GROUP BY status`,
		projectID,
	)
	if err != nil {
		return nil, nil, domain.InternalError(err.Error())
	}
	defer rows.Close()
	for rows.Next() {
		var status string
		var count int
		if err := rows.Scan(&status, &count); err != nil {
			return nil, nil, domain.InternalError(err.Error())
		}
		byStatus[status] = count
	}
	if err := rows.Err(); err != nil {
		return nil, nil, domain.InternalError(err.Error())
	}

	aRows, err := r.pool.Query(ctx,
		`SELECT assignee_id, COUNT(*) FROM tasks WHERE project_id = $1 GROUP BY assignee_id`,
		projectID,
	)
	if err != nil {
		return nil, nil, domain.InternalError(err.Error())
	}
	defer aRows.Close()
	var byAssignee []domain_tasks.AssigneeCount
	for aRows.Next() {
		var ac domain_tasks.AssigneeCount
		if err := aRows.Scan(&ac.AssigneeID, &ac.Count); err != nil {
			return nil, nil, domain.InternalError(err.Error())
		}
		byAssignee = append(byAssignee, ac)
	}
	if err := aRows.Err(); err != nil {
		return nil, nil, domain.InternalError(err.Error())
	}

	return byStatus, byAssignee, nil
}
