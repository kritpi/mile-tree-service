package config

import (
	"github.com/joho/godotenv"
	"github.com/kelseyhightower/envconfig"
)

var cfg Config

type PgConfig struct {
	Host          string `envconfig:"POSTGRES_HOST" required:"true"`
	Port          string `envconfig:"POSTGRES_PORT" required:"true"`
	Database      string `envconfig:"POSTGRES_DB" required:"true"`
	User          string `envconfig:"POSTGRES_USER" required:"true"`
	Password      string `envconfig:"POSTGRES_PASSWORD" required:"true"`
	MaxConnection int32  `envconfig:"POSTGRES_MAX_CONN" default:"10"`
	MinConnection int32  `envconfig:"POSTGRES_MIN_CONN" default:"1"`
}

type ServerConfig struct {
	ServerPort string `envconfig:"PORT" default:"8080"`
}

type Config struct {
	PostgresConfig PgConfig
	ServerConfig   ServerConfig
}

func Load() (*Config, error) {
	_ = godotenv.Load()

	var postgresConfig PgConfig
	err := envconfig.Process("", &postgresConfig)
	if err != nil {
		return nil, err
	}

	var serverConfig ServerConfig
	err = envconfig.Process("", &serverConfig)
	if err != nil {
		return nil, err
	}

	cfg := Config{
		PostgresConfig: postgresConfig,
		ServerConfig:   serverConfig,
	}

	return &cfg, nil
}
