package adapter

import (
	"context"
	"fmt"
	"net/url"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/kritpi/mile-tree-service/api/config"
)

func NewPostgres(ctx context.Context, cfg *config.Config) (*pgxpool.Pool, error) {
	poolConfig, err := pgxpool.ParseConfig(buildPostgresDSN(cfg.PostgresConfig))
	if err != nil {
		return nil, err
	}

	poolConfig.MaxConns = cfg.PostgresConfig.MaxConnection
	poolConfig.MinConns = cfg.PostgresConfig.MinConnection
	poolConfig.MaxConnLifetime = time.Hour
	poolConfig.MaxConnIdleTime = 15 * time.Minute
	poolConfig.HealthCheckPeriod = time.Minute

	pool, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		return nil, err
	}

	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	if err := pool.Ping(pingCtx); err != nil {
		pool.Close()
		return nil, err
	}
	return pool, nil
}

func buildPostgresDSN(cfg config.PgConfig) string {
	userInfo := url.UserPassword(cfg.User, cfg.Password)
	database := url.PathEscape(cfg.Database)

	return fmt.Sprintf(
		"postgres://%s@%s:%s/%s?sslmode=disable",
		userInfo.String(),
		cfg.Host,
		cfg.Port,
		database,
	)
}
