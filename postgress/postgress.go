package postgress

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Config struct {
	Host     string `yaml:"POSTGRES_HOST" env:"POSTGRES_HOST" env-default:"localhost"`
	Port     uint16 `yaml:"POSTGRES_PORT" env:"POSTGRES_PORT" env-default:"5432"`
	Username string `yaml:"POSTGRES_USER" env:"POSTGRES_USER" env-default:"postgres"`
	Password string `yaml:"POSTGRES_PASS" env:"POSTGRES_PASS" env-default:"1234"`
	DBName   string `yaml:"POSTGRES_DB" env:"POSTGRES_DB" env-default:"postgres"`	
}

var Pool *pgxpool.Pool

func InitDB(config Config) error {
	connString := fmt.Sprintf("postgres://%s:%s@%s:%d/%s",
		config.Username,
		config.Password,
		config.Host,
		config.Port,
		config.DBName,
	)
	conn, err := pgxpool.New(context.Background(),connString)
	if err != nil {
		return fmt.Errorf("unable to connect to database: %w", err)
	}

	Pool = conn
	return nil
}
