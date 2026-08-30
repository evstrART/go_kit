package clickhouse

import (
	"context"
	"crypto/tls"
	"fmt"
	"time"

	"github.com/jmoiron/sqlx"

	clickhouse "github.com/ClickHouse/clickhouse-go/v2"

	"github.com/evstrART/go_kit/logger"
)

const (
	DefaultMaxOpenConns                  = 10
	DefaultMaxIdleConns                  = 5
	DefaultDialTimeout                   = 30 * time.Second
	DefaultMaxExecTime                   = 60
	DefaultMaterializedViewsIgnoreErrors = true
)

var DefaultSettings = &Settings{
	MaxExecutionTime:              DefaultMaxExecTime,
	MaterializedViewsIgnoreErrors: DefaultMaterializedViewsIgnoreErrors,
}

type Client struct {
	*sqlx.DB
}

func NewClient(cfg Config) (*Client, error) {
	if cfg.Settings == nil {
		cfg.Settings = &Settings{
			MaxExecutionTime:              DefaultMaxExecTime,
			MaterializedViewsIgnoreErrors: DefaultMaterializedViewsIgnoreErrors,
		}
	}
	if cfg.MaxOpenConns == 0 {
		cfg.MaxOpenConns = DefaultMaxOpenConns
	}
	if cfg.MaxIdleConns == 0 {
		cfg.MaxIdleConns = DefaultMaxIdleConns
	}
	if cfg.DialTimeout == 0 {
		cfg.DialTimeout = DefaultDialTimeout
	}

	chOptions := &clickhouse.Options{
		Protocol: clickhouse.HTTP,
		Addr:     []string{cfg.Host},
		Auth: clickhouse.Auth{
			Database: cfg.Database,
			Username: cfg.Username,
			Password: cfg.Password,
		},
		Settings:        cfg.Settings.ToClickHouseSettings(),
		DialTimeout:     cfg.DialTimeout,
		Debug:           cfg.Debug,
		MaxOpenConns:    cfg.MaxOpenConns,
		MaxIdleConns:    cfg.MaxIdleConns,
		ConnMaxLifetime: cfg.ConnMaxLifetime,
	}

	if !cfg.DisableTLS {
		chOptions.TLS = &tls.Config{
			InsecureSkipVerify: cfg.DisableTLS, //nolint:gosec // TLS verification disabled intentionally
		}
	}

	conn := clickhouse.OpenDB(chOptions)
	if err := conn.Ping(); err != nil {
		return nil, fmt.Errorf("cannot ping ClickHouse: %w", err)
	}

	logger.Infof(
		context.Background(),
		"ClickHouse client successfully connected to %v, database: %v",
		cfg.Host, cfg.Database,
	)

	return &Client{
		DB: sqlx.NewDb(conn, "clickhouse"),
	}, nil
}
