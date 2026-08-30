package wires

import (
	"github.com/google/wire"
	"github.com/urfave/cli/v2"

	"github.com/evstrART/go_kit/postgres"
)

var (
	PostgresUser        = "postgres-user"
	PostgresPassword    = "postgres-password"
	PostgresHost        = "postgres-host"
	PostgresDBName      = "postgres-db-name"
	PostgresMaxIdleConn = "postgres-max-idle-conn"
	PostgresMaxOpenConn = "postgres-max-open-conn"
)

var (
	PostgresUserFlag = &cli.StringFlag{
		Name:    PostgresUser,
		Usage:   "postgres user",
		EnvVars: []string{"POSTGRES_USER"},
	}

	PostgresPasswordFlag = &cli.StringFlag{
		Name:    PostgresPassword,
		Usage:   "postgres password",
		EnvVars: []string{"POSTGRES_PASSWORD"},
	}

	PostgresHostFlag = &cli.StringFlag{
		Name:    PostgresHost,
		Usage:   "postgres host",
		EnvVars: []string{"POSTGRES_HOST"},
	}

	PostgresDBNameFlag = &cli.StringFlag{
		Name:    PostgresDBName,
		Usage:   "postgres db name",
		EnvVars: []string{"POSTGRES_DB_NAME"},
	}

	PostgresMaxIdleConnFlag = &cli.IntFlag{
		Name:    PostgresMaxIdleConn,
		Usage:   "postgres max idle connection",
		EnvVars: []string{"POSTGRES_MAX_IDLE_CONN"},
	}

	PostgresMaxOpenConnFlag = &cli.IntFlag{
		Name:    PostgresMaxOpenConn,
		Usage:   "postgres max open connection",
		EnvVars: []string{"POSTGRES_MAX_OPEN_CONN"},
	}
)

var PostgresSet = wire.NewSet(
	ProvideDBConfig,
	postgres.NewClient,
)

func ProvideDBConfig(c *cli.Context) (postgres.Config, error) {
	maxIdle := c.Int(PostgresMaxIdleConn)
	if maxIdle <= 0 {
		maxIdle = 10
	}
	maxOpen := c.Int(PostgresMaxOpenConn)
	if maxOpen <= 0 {
		maxOpen = 10
	}

	cfg := postgres.Config{
		User:         c.String(PostgresUser),
		Password:     c.String(PostgresPassword),
		Host:         c.String(PostgresHost),
		DBName:       c.String(PostgresDBName),
		MaxIdleConns: maxIdle,
		MaxOpenConns: maxOpen,
		DisableTLS:   true,
	}

	if cfg.User == "" {
		return postgres.Config{}, ErrNotProvided(PostgresUser)
	}

	if cfg.Password == "" {
		return postgres.Config{}, ErrNotProvided(PostgresPassword)
	}

	if cfg.Host == "" {
		return postgres.Config{}, ErrNotProvided(PostgresHost)
	}

	if cfg.DBName == "" {
		return postgres.Config{}, ErrNotProvided(PostgresDBName)
	}

	return cfg, nil
}
