package projects

import (
	"context"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/taskflow/backend/src/internal/domain"
	domain_projects "github.com/taskflow/backend/src/internal/domain/projects"
)

type pgxProjectsRepo struct {
	pool *pgxpool.Pool
}

func NewPgxProjectsRepository(pool *pgxpool.Pool) domain_projects.Repository {
	return &pgxProjectsRepo{pool: pool}
}

func (r *pgxProjectsRepo) Create(ctx context.Context, project *domain_projects.Project) error {
	_, err := r.pool.Exec(ctx,
		`INSERT INTO projects (id, name, description, owner_id, created_at)
		 VALUES ($1, $2, $3, $4, $5)`,
		project.ID, project.Name, project.Description, project.OwnerID, project.CreatedAt,
	)
	if err != nil {
		return domain.InternalError(err.Error())
	}
	return nil
}

func (r *pgxProjectsRepo) GetByID(ctx context.Context, id string) (*domain_projects.Project, error) {
	project := &domain_projects.Project{}
	err := r.pool.QueryRow(ctx,
		`SELECT id, name, description, owner_id, created_at FROM projects WHERE id = $1`,
		id,
	).Scan(&project.ID, &project.Name, &project.Description, &project.OwnerID, &project.CreatedAt)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, domain.NotFoundError("project not found")
		}
		return nil, domain.InternalError(err.Error())
	}
	return project, nil
}

func (r *pgxProjectsRepo) List(ctx context.Context, userID string) ([]*domain_projects.Project, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id, name, description, owner_id, created_at
		 FROM projects
		 WHERE owner_id = $1

		 UNION

		 SELECT id, name, description, owner_id, created_at
		 FROM projects
		 WHERE EXISTS (
		     SELECT 1 FROM tasks WHERE project_id = projects.id AND assignee_id = $1
		 )

		 ORDER BY created_at DESC`,
		userID,
	)
	if err != nil {
		return nil, domain.InternalError(err.Error())
	}
	defer rows.Close()

	var projects []*domain_projects.Project
	for rows.Next() {
		p := &domain_projects.Project{}
		if err := rows.Scan(&p.ID, &p.Name, &p.Description, &p.OwnerID, &p.CreatedAt); err != nil {
			return nil, domain.InternalError(err.Error())
		}
		projects = append(projects, p)
	}
	if err := rows.Err(); err != nil {
		return nil, domain.InternalError(err.Error())
	}
	return projects, nil
}

func (r *pgxProjectsRepo) Update(ctx context.Context, id string, req domain_projects.UpdateProjectRequest) (*domain_projects.Project, error) {
	if req.Name == nil && req.Description == nil {
		return r.GetByID(ctx, id)
	}

	setClauses := []string{}
	args := []any{}
	argIdx := 1

	if req.Name != nil {
		setClauses = append(setClauses, fmt.Sprintf("name = $%d", argIdx))
		args = append(args, *req.Name)
		argIdx++
	}
	if req.Description != nil {
		setClauses = append(setClauses, fmt.Sprintf("description = $%d", argIdx))
		args = append(args, *req.Description)
		argIdx++
	}

	args = append(args, id)
	query := fmt.Sprintf(
		`UPDATE projects SET %s WHERE id = $%d RETURNING id, name, description, owner_id, created_at`,
		strings.Join(setClauses, ", "), argIdx,
	)

	project := &domain_projects.Project{}
	err := r.pool.QueryRow(ctx, query, args...).Scan(
		&project.ID, &project.Name, &project.Description, &project.OwnerID, &project.CreatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, domain.NotFoundError("project not found")
		}
		return nil, domain.InternalError(err.Error())
	}
	return project, nil
}

func (r *pgxProjectsRepo) Delete(ctx context.Context, id string) error {
	_, err := r.pool.Exec(ctx, `DELETE FROM projects WHERE id = $1`, id)
	if err != nil {
		return domain.InternalError(err.Error())
	}
	return nil
}
