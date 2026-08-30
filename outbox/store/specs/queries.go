package specs

import (
	"time"

	sq "github.com/Masterminds/squirrel"

	"github.com/evstrART/go_kit/data"
	"github.com/evstrART/go_kit/outbox/models"
)

func LockGetMany(tableName string, limit int) data.Specification {
	builder := getBuilder().
		Select(
			"id",
			"data",
			"status",
			"created_at",
		).
		From(tableName).
		Where(sq.Eq{"status": models.EventStatusCreated}).
		Where(sq.Lt{"send_after": time.Now().UTC()}).
		Limit(uint64(limit)). //nolint // no overflow
		OrderBy("created_at ASC").
		Suffix("FOR UPDATE SKIP LOCKED")

	return data.NewSQLSpecFromBuilder(builder)
}
