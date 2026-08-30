package clickhouse

import (
	"time"

	clickhouse "github.com/ClickHouse/clickhouse-go/v2"
)

type Config struct {
	Database        string
	Username        string
	Password        string
	Host            string
	Debug           bool
	Settings        *Settings
	DialTimeout     time.Duration
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
	DisableTLS      bool
}

type Settings struct {
	MaxExecutionTime              int
	MaterializedViewsIgnoreErrors bool
}

func (s *Settings) ToClickHouseSettings() clickhouse.Settings {
	return clickhouse.Settings{
		"max_execution_time":               s.MaxExecutionTime,
		"materialized_views_ignore_errors": boolToInt(s.MaterializedViewsIgnoreErrors),
	}
}

func boolToInt(b bool) int {
	if b {
		return 1
	}

	return 0
}
