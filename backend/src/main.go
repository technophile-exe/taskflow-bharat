package main

import (
	"os"
	"os/signal"
	"syscall"

	"go.uber.org/zap"
	delivery_rest "github.com/taskflow/backend/src/delivery/rest"
	"github.com/taskflow/backend/src/internal/repository"
	"github.com/taskflow/backend/src/internal/usecase"
	common_utils "github.com/taskflow/backend/src/packages/common_utils"
	"github.com/taskflow/backend/src/packages/common_utils/database"
	"github.com/taskflow/backend/src/utils"
)

func main() {
	cfg := utils.NewConfig()
	logger := common_utils.InitLogger(cfg.Env)

	pool, err := database.NewPostgresPool(cfg)
	if err != nil {
		logger.Fatal("db connect failed", zap.Error(err))
	}
	defer pool.Close()

	if err := database.RunMigrations(cfg); err != nil {
		logger.Fatal("migrations failed", zap.Error(err))
	}

	repo := repository.InitRepositories(pool)
	uc := usecase.InitUsecases(cfg, repo)
	rest := delivery_rest.NewRestDelivery(cfg, uc)

	// Graceful shutdown on SIGINT/SIGTERM
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-quit
		logger.Info("shutting down server")
		if err := rest.Shutdown(); err != nil {
			logger.Errorw("server shutdown error", "error", err)
		}
	}()

	logger.Infow("starting server", "port", cfg.ServerPort)
	rest.Start(cfg.ServerPort)
}
