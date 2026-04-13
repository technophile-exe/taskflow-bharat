package repository

import (
	"github.com/jackc/pgx/v5/pgxpool"
	domain_auth "github.com/taskflow/backend/src/internal/domain/auth"
	domain_projects "github.com/taskflow/backend/src/internal/domain/projects"
	domain_tasks "github.com/taskflow/backend/src/internal/domain/tasks"
	auth_repo "github.com/taskflow/backend/src/internal/repository/auth"
	projects_repo "github.com/taskflow/backend/src/internal/repository/projects"
	tasks_repo "github.com/taskflow/backend/src/internal/repository/tasks"
)

type Repositories struct {
	Auth     domain_auth.Repository
	Projects domain_projects.Repository
	Tasks    domain_tasks.Repository
}

func InitRepositories(pool *pgxpool.Pool) Repositories {
	return Repositories{
		Auth:     auth_repo.NewPgxAuthRepository(pool),
		Projects: projects_repo.NewPgxProjectsRepository(pool),
		Tasks:    tasks_repo.NewPgxTasksRepository(pool),
	}
}
