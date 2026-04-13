package usecase

import (
	"github.com/redis/go-redis/v9"
	domain_auth "github.com/taskflow/backend/src/internal/domain/auth"
	domain_projects "github.com/taskflow/backend/src/internal/domain/projects"
	domain_tasks "github.com/taskflow/backend/src/internal/domain/tasks"
	"github.com/taskflow/backend/src/internal/repository"
	auth_uc "github.com/taskflow/backend/src/internal/usecase/auth"
	projects_uc "github.com/taskflow/backend/src/internal/usecase/projects"
	tasks_uc "github.com/taskflow/backend/src/internal/usecase/tasks"
	"github.com/taskflow/backend/src/utils"
)

type Usecases struct {
	Auth     domain_auth.Usecase
	Projects domain_projects.Usecase
	Tasks    domain_tasks.Usecase
}

func InitUsecases(cfg *utils.Config, repo repository.Repositories, redisClient *redis.Client) Usecases {
	tasks := tasks_uc.NewTasksUsecase(cfg, repo.Tasks)
	return Usecases{
		Auth:     auth_uc.NewAuthUsecase(cfg, repo.Auth),
		Tasks:    tasks,
		Projects: projects_uc.NewProjectsUsecase(cfg, repo.Projects, tasks, redisClient),
	}
}
