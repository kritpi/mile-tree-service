package server

import (
	"context"
	"fmt"

	"github.com/gin-gonic/gin"
	"github.com/kritpi/mile-tree-service/api/config"
	"github.com/kritpi/mile-tree-service/api/internal/adapter"
	"github.com/kritpi/mile-tree-service/api/internal/core/service"
	"github.com/kritpi/mile-tree-service/api/internal/handler"
	"github.com/kritpi/mile-tree-service/api/internal/repository"
	"github.com/kritpi/mile-tree-service/api/internal/router"
)

func Run() error {
	ctx := context.Background()

	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	postgres, err := adapter.NewPostgres(ctx, cfg)
	if err != nil {
		return fmt.Errorf("init postgres: %w", err)
	}
	defer postgres.Close()

	repo := repository.New(postgres)
	svc := service.New(repo)
	h := handler.New(svc)

	r := gin.Default()
	router.SetUpRouter(r, h)

	if err := r.Run(fmt.Sprintf(":%s", cfg.ServerConfig.ServerPort)); err != nil {
		return fmt.Errorf("run http server: %w", err)
	}

	return nil
}
