package config

import (
	"context"
	"errors"
	"net"
	"os"
	"strconv"

	"github.com/joho/godotenv"
	"github.com/sethvargo/go-envconfig"
)

type Config struct {
	App      AppConfig
	Postgres PostgresConfig
}

type AppConfig struct {
	Host string `env:"APP_HOST,required"`
	Port uint16 `env:"APP_PORT,required"`
}

func (a AppConfig) Addr() string {
	return net.JoinHostPort(a.Host, strconv.Itoa(int(a.Port)))
}

type PostgresConfig struct {
	Host     string `env:"DB_HOST,required"`
	Port     uint16 `env:"DB_PORT,required"`
	User     string `env:"DB_USER,required"`
	Password string `env:"DB_PASSWORD,required"`
	Name     string `env:"DB_NAME,required"`
	SSLMode  string `env:"DB_SSLMODE,required"`
}

func Load(ctx context.Context) (Config, error) {
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		return Config{}, errors.New("cannot load .env")
	}
	var cfg Config
	if err := envconfig.Process(ctx, &cfg); err != nil {
		return Config{}, err
	}
	if cfg.App.Port == 0 || cfg.Postgres.Port == 0 {
		return Config{}, errors.New("APP_PORT and DB_PORT must be between 1 and 65535")
	}
	if cfg.App.Host == "" || cfg.Postgres.Host == "" || cfg.Postgres.User == "" || cfg.Postgres.Password == "" || cfg.Postgres.Name == "" || cfg.Postgres.SSLMode == "" {
		return Config{}, errors.New("APP_HOST, DB_HOST, DB_USER, DB_PASSWORD, DB_NAME and DB_SSLMODE must not be empty")
	}
	return cfg, nil
}
