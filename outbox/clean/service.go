package clean

import (
	"context"
	"time"

	"go.opentelemetry.io/otel"

	"github.com/evstrART/go_kit/logger"
	"github.com/evstrART/go_kit/outbox/store"
	"github.com/evstrART/go_kit/outbox/store/specs"
)

type (
	CleanerService interface {
		DeleteEventsFromOutbox(ctx context.Context) error
	}

	service struct {
		eventStore store.EventStore

		tableName      string
		expirationTime time.Duration
	}
)

func NewService(
	eventStore store.EventStore,

	tableName string,
	expirationTime time.Duration,
) CleanerService {
	return &service{
		eventStore:     eventStore,
		tableName:      tableName,
		expirationTime: expirationTime,
	}
}

func (s *service) DeleteEventsFromOutbox(
	ctx context.Context,
) error {
	ctx, span := otel.Tracer("").Start(ctx, "outbox.service.DeleteEventsFromOutbox")
	defer span.End()

	deletedEvents, err := s.eventStore.ExecRowsAffected(
		ctx,
		specs.DeleteExpired(
			s.tableName,
			s.expirationTime,
		),
	)
	if err != nil {
		logger.Errorf(ctx, logger.P0, "failed clean outbox",
			"error", err)

		return err
	}

	logger.Infof(ctx, "deleted events: %d", deletedEvents)

	return nil
}
