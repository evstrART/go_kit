package outbox

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"go.opentelemetry.io/otel"

	amqp "github.com/rabbitmq/amqp091-go"

	"github.com/evstrART/go_kit/data"
	"github.com/evstrART/go_kit/logger"
	"github.com/evstrART/go_kit/mq"
	"github.com/evstrART/go_kit/outbox/models"
	"github.com/evstrART/go_kit/outbox/store"
	"github.com/evstrART/go_kit/outbox/store/specs"
)

type (
	EventService interface {
		SendEventsFromOutbox(ctx context.Context) error
	}

	service struct {
		eventStore store.EventStore
		txManager  data.TransactionManager
		client     *mq.Client

		tableName       string
		batchLimit      int
		delayRetry      time.Duration
		confirmWaitTime time.Duration

		eventSerializer EventDataSerializer
	}
)

func NewService(
	client *mq.Client,
	eventStore store.EventStore,
	txManager data.TransactionManager,
	tableName string,
	batchLimit int,
	delayRetry time.Duration,
	confirmWaitTime time.Duration,
) EventService {
	return &service{
		client:          client,
		eventStore:      eventStore,
		txManager:       txManager,
		tableName:       tableName,
		batchLimit:      batchLimit,
		delayRetry:      delayRetry,
		confirmWaitTime: confirmWaitTime,
		eventSerializer: NewEventDataSerializer(),
	}
}

func (s *service) SendEventsFromOutbox(
	ctx context.Context,
) error {
	ctx, span := otel.Tracer("").Start(ctx, "outbox.service.SendEventsFromOutbox")
	defer span.End()

	for {
		isLatestBatch, err := s.sendBatchFromOutbox(ctx)
		if err != nil {
			return err
		}
		if isLatestBatch {
			logger.Info(ctx, "outbox empty")

			break
		}
	}

	return nil
}

// try send batch events from outbox
//
// on error deserialize: mark event FAILED_DESERIALIZING
//
// on error publish: add delay to event
//
// on error in db: trow, all batch retry
//
// on success sent:
// delay event for resending (for case of silent falling mq)
// run gorutine waited publish confirm for mark event sent
func (s *service) sendBatchFromOutbox(
	ctx context.Context,
) (isLatestBatch bool, err error) {
	ctx, span := otel.Tracer("").Start(
		ctx, "outbox.service.sendBatchFromOutbox",
	)
	defer span.End()

	logger.Info(ctx, "start process batch")

	tx, err := s.txManager.BeginTx(ctx)
	if err != nil {
		return false, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback()

	events, err := s.eventStore.GetManyWithTx(
		ctx,
		specs.LockGetMany(s.tableName, s.batchLimit),
		tx,
	)
	if err != nil {
		return false, fmt.Errorf("events get: %w", err)
	}
	if len(events) == 0 {
		return true, nil
	}

	idsWaitConfirm := make([]uuid.UUID, 0, len(events))
	deferConfirms := make([]*amqp.DeferredConfirmation, 0, len(events))
	idsDelay := make([]uuid.UUID, 0, len(events))

	for _, event := range events {
		eventData, err := s.eventSerializer.DeserializeEventData(event.Data)
		if err != nil {
			err = s.markEventFailedDeserialized(ctx, tx, event.ID)
			if err != nil {
				return false, err
			}

			continue
		}

		logger.Info(
			ctx, "start send message",
			"event-id", event.ID,
		)

		deferConfirm, err := s.client.PublishWithDeferredConfirm(
			ctx,
			eventData.Exchange,
			eventData.Key,
			eventData.Mandatory,
			eventData.Immediate,
			eventData.Msg,
		)
		if err != nil {
			logger.Error(
				ctx, logger.P0,
				"publish event",
				"event-id", event.ID,
				logger.ErrorLabel, err,
			)
			idsDelay = append(idsDelay, event.ID)

			continue
		}

		logger.Info(
			ctx, "success send message, wait confirm",
			"event-id", event.ID,
		)
		idsWaitConfirm = append(idsWaitConfirm, event.ID)
		deferConfirms = append(deferConfirms, deferConfirm)
	}

	err = s.delayEvents(ctx, tx, idsDelay, s.delayRetry)
	if err != nil {
		return false, err
	}

	err = s.delayEvents(ctx, tx, idsWaitConfirm, s.confirmWaitTime)
	if err != nil {
		return false, err
	}

	logger.Info(ctx, "end process batch")

	err = tx.Commit()
	if err != nil {
		return false, err
	}

	for i := range len(idsWaitConfirm) {
		go s.waitConfirmPublish(ctx, idsWaitConfirm[i], deferConfirms[i])
	}

	return len(events) != s.batchLimit, nil
}

func (s *service) delayEvents(
	ctx context.Context,
	tx data.Transaction,
	ids []uuid.UUID,
	d time.Duration,
) error {
	if len(ids) == 0 {
		return nil
	}

	err := s.eventStore.ExecWithTx(
		ctx,
		specs.BatchSetSendAfter(
			s.tableName,
			ids,
			time.Now().Add(d),
		),
		tx,
	)
	if err != nil {
		return fmt.Errorf("delay events: %w", err)
	}

	return nil
}

func (s *service) markEventFailedDeserialized(
	ctx context.Context,
	tx data.Transaction,
	eventID uuid.UUID,
) error {
	err := s.eventStore.ExecWithTx(
		ctx,
		specs.UpdateStatus(
			s.tableName,
			eventID,
			models.EventStatusFailedDeserializing,
		),
		tx,
	)
	if err != nil {
		return fmt.Errorf("mark failed deserialize: %w", err)
	}

	return nil
}

func (s *service) waitConfirmPublish(
	ctx context.Context,
	eventID uuid.UUID,
	deferConfirm *amqp.DeferredConfirmation,
) {
	ctx, span := otel.Tracer("").Start(ctx, "outbox.service.waitConfirmPublish")
	defer span.End()

	logger.Info(
		ctx, "waitConfirmPublish",
		"event-id", eventID,
		"defer-confirm", deferConfirm,
	)

	if deferConfirm == nil {
		return
	}

	waitContext, cancelFunc := context.WithTimeout(ctx, s.confirmWaitTime)
	defer cancelFunc()

	ack, err := deferConfirm.WaitContext(waitContext)
	if err != nil {
		logger.Warn(
			ctx, "publish confirm wait time exited",
			"event-id", eventID,
			"err", err,
		)

		return
	}
	if !ack {
		logger.Error(
			ctx, logger.P0,
			"nacked publish confirm",
			"event-id", eventID,
		)

		return
	}

	logger.Info(
		ctx, "start mark event sent",
		"event-id", eventID,
	)

	err = s.eventStore.Exec(
		ctx,
		specs.UpdateStatus(
			s.tableName,
			eventID,
			models.EventStatusSent,
		),
	)
	if err != nil {
		logger.Error(
			ctx, logger.P0,
			"mark msg sent",
			"event-id", eventID,
		)

		return
	}

	logger.Info(
		ctx, "success mark event sent",
		"event-id", eventID,
	)
}
