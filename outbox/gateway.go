package outbox

import (
	"context"
	"fmt"
	"maps"
	"time"

	"github.com/google/uuid"
	"go.opentelemetry.io/otel"

	"github.com/evstrART/go_kit/data"
	"github.com/evstrART/go_kit/logger"
	"github.com/evstrART/go_kit/mq"
	"github.com/evstrART/go_kit/outbox/models"
	"github.com/evstrART/go_kit/outbox/store"
	"github.com/evstrART/go_kit/outbox/store/specs"
)

type (
	EventGateway interface {
		Save(ctx context.Context, eventData EventData, t data.Transaction) error
		BatchSave(ctx context.Context, eventsData []EventData, t data.Transaction) error
	}

	gateway struct {
		eventStore store.EventStore
		tableName  string

		eventSerializer EventDataSerializer
	}
)

func NewGateway(
	eventStore store.EventStore,
	tableName string,
) EventGateway {
	return &gateway{
		eventStore:      eventStore,
		tableName:       tableName,
		eventSerializer: NewEventDataSerializer(),
	}
}

func injectHeaders(ctx context.Context, eventData EventData) EventData {
	if eventData.Msg.Headers != nil {
		maps.Insert(eventData.Msg.Headers, maps.All(mq.InjectAMQPHeaders(ctx)))
	} else {
		eventData.Msg.Headers = mq.InjectAMQPHeaders(ctx)
	}

	return eventData
}

func (g *gateway) Save(
	ctx context.Context,
	eventData EventData,
	t data.Transaction,
) error {
	ctx, span := otel.Tracer("").Start(ctx, "outbox.gateway.SaveEvent")
	defer span.End()

	eventData = injectHeaders(ctx, eventData)

	serializedData, err := g.eventSerializer.SerializeEventData(eventData)
	if err != nil {
		return fmt.Errorf("errors with serializing event data: %w", err)
	}
	now := time.Now().UTC()

	eventID := uuid.New()
	err = g.eventStore.ExecWithTx(ctx, specs.Create(g.tableName, models.Event{
		ID:        eventID,
		Data:      serializedData,
		Status:    models.EventStatusCreated,
		CreatedAt: now,
		SendAfter: now,
	}), t)
	if err != nil {
		return fmt.Errorf("errors with event saving: %w", err)
	}

	logger.Info(ctx, "success create event", "type", eventData.Msg.Type, "event-id", eventID)

	return nil
}

func (g *gateway) BatchSave(
	ctx context.Context,
	eventsData []EventData,
	t data.Transaction,
) error {
	ctx, span := otel.Tracer("").Start(ctx, "outbox.gateway.SaveEvents")
	defer span.End()

	now := time.Now().UTC()
	events := make([]models.Event, 0, len(eventsData))

	for i := range eventsData {
		eventData := injectHeaders(ctx, eventsData[i])

		eventPayload, err := g.eventSerializer.SerializeEventData(eventData)
		if err != nil {
			return fmt.Errorf("errors with serializing event data: %w", err)
		}

		events = append(events, models.Event{
			ID:        uuid.New(),
			Data:      eventPayload,
			Status:    models.EventStatusCreated,
			CreatedAt: now,
			SendAfter: now,
		})
	}

	err := g.eventStore.ExecWithTx(
		ctx,
		specs.BatchCreate(g.tableName, events),
		t,
	)
	if err != nil {
		return fmt.Errorf("errors with event saving: %w", err)
	}

	logger.Info(ctx, "success create events")

	return nil
}
