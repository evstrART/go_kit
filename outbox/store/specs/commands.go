package specs

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"

	sq "github.com/Masterminds/squirrel"

	"github.com/evstrART/go_kit/data"
	"github.com/evstrART/go_kit/logger"
	"github.com/evstrART/go_kit/outbox/models"
)

func getBuilder() sq.StatementBuilderType {
	return sq.StatementBuilder.PlaceholderFormat(sq.Dollar)
}

func Create(tableName string, event models.Event) data.Specification {
	return BatchCreate(tableName, []models.Event{event})
}

func BatchCreate(tableName string, events []models.Event) data.Specification {
	builder := getBuilder().
		Insert(tableName).
		Columns(
			"id",
			"data",
			"status",
			"created_at",
			"send_after",
		)

	for _, event := range events {
		builder = builder.Values(
			event.ID,
			event.Data,
			event.Status,
			event.CreatedAt.UTC(),
			event.SendAfter.UTC(),
		)
	}

	return data.NewSQLSpecFromBuilder(builder)
}

func UpdateStatus(
	tableName string,
	eventID uuid.UUID,
	status models.EventStatus,
) data.Specification {
	builder := getBuilder().
		Update(tableName).
		Set("status", status).
		Where(sq.Eq{"id": eventID})

	return data.NewSQLSpecFromBuilder(builder)
}

func BatchSetSendAfter(
	tableName string,
	eventIDs []uuid.UUID,
	sendAfter time.Time,
) data.Specification {
	builder := getBuilder().
		Update(tableName).
		Set("send_after", sendAfter.UTC())

	qIn, argsIn, err := sqlx.In("id IN(?)", eventIDs)
	if err != nil {
		logger.Fatalf(
			context.Background(),
			"ManyDelete sqlx.In error: %v ids: %v",
			err.Error(),
			eventIDs,
		)
	}

	builder = builder.Where(qIn, argsIn...)

	return data.NewSQLSpecFromBuilder(builder)
}

func DeleteExpired(
	tableName string,
	expirationTime time.Duration,
) data.Specification {
	builder := getBuilder().
		Delete(tableName).
		Where(sq.Eq{"status": models.EventStatusSent}).
		Where(sq.Expr("send_after < now() - ?::interval",
			expirationTime))

	return data.NewSQLSpecFromBuilder(builder)
}
