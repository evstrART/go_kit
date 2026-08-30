package wires

import (
	"time"

	"github.com/google/wire"
	"github.com/urfave/cli/v2"

	"github.com/evstrART/go_kit/data"
	"github.com/evstrART/go_kit/mq"
	"github.com/evstrART/go_kit/outbox"
	"github.com/evstrART/go_kit/outbox/clean"
	"github.com/evstrART/go_kit/outbox/store"
)

const (
	DefaultOutboxTableName              = "outbox"
	DefaultOutboxWorkerScanInterval     = 200 * time.Millisecond
	DefaultOutboxWorkerBatchLimit       = 500
	DefaultOutboxPublishRetryDelay      = 5 * time.Second
	DefaultOutboxPublishConfirmWaitTime = 3 * time.Second
	DefaultOutboxWorkerCleanInterval    = 5 * time.Minute
	DefaultOutboxEventsExpirationTime   = 15 * 24 * time.Hour
)

var (
	OutboxTableNameFlag          = "outbox-table-name"
	OutboxScanIntervalFlag       = "outbox-worker-scan-interval"
	OutboxBatchLimitFlag         = "outbox-worker-scan-batch-limit"
	OutboxPublishRetryDelayFlag  = "outbox-publish-retry-delay"
	OutboxPublishConfirmWaitTime = "outbox-publish-confirm-wait-time"
	OutboxCleanIntervalFlag      = "outbox-worker-clean-interval"
	OutboxEventsExpirationTime   = "outbox-events-expiration-time"
)

var (
	OutboxWorkerSet = wire.NewSet(
		ProvideOutboxWorker,
		ProvideOutboxEventService,
		store.NewStore,
		data.NewSQLTransactionManager,
	)
	OutboxGatewaySet = wire.NewSet(
		ProvideOutboxGateway,
		store.NewStore,
	)
	OutboxCleanerSet = wire.NewSet(
		ProvideOutboxCleanerWorker,
		ProvideOutboxCleanerService,
		store.NewStore,
	)
)

func ProvideOutboxWorker(
	c *cli.Context,
	eventService outbox.EventService,
) *outbox.Worker {
	scanDelay := c.Duration(OutboxScanIntervalFlag)
	if scanDelay == 0 {
		scanDelay = DefaultOutboxWorkerScanInterval
	}

	return outbox.NewWorker(
		scanDelay,
		eventService,
	)
}

// ProvideOutboxEventService returns outbox service. Client channel must in confirm mode
func ProvideOutboxEventService(
	c *cli.Context,
	client *mq.Client,
	eventStore store.EventStore,
	txManager data.TransactionManager,
) outbox.EventService {
	tableName := c.String(OutboxTableNameFlag)
	if tableName == "" {
		tableName = DefaultOutboxTableName
	}

	batchLimit := c.Int(OutboxBatchLimitFlag)
	if batchLimit <= 0 {
		batchLimit = DefaultOutboxWorkerBatchLimit
	}
	delayRetry := c.Duration(OutboxPublishRetryDelayFlag)
	if delayRetry == 0 {
		delayRetry = DefaultOutboxPublishRetryDelay
	}
	confirmWaitTime := c.Duration(OutboxPublishConfirmWaitTime)
	if delayRetry == 0 {
		confirmWaitTime = DefaultOutboxPublishRetryDelay
	}

	return outbox.NewService(
		client,
		eventStore,
		txManager,
		tableName,
		batchLimit,
		delayRetry,
		confirmWaitTime,
	)
}

func ProvideOutboxGateway(
	c *cli.Context,
	eventStore store.EventStore,
) outbox.EventGateway {
	tableName := c.String(OutboxTableNameFlag)
	if tableName == "" {
		tableName = DefaultOutboxTableName
	}

	return outbox.NewGateway(eventStore, tableName)
}

func ProvideOutboxCleanerService(
	c *cli.Context,
	eventStore store.EventStore,
) clean.CleanerService {
	tableName := c.String(OutboxTableNameFlag)
	if tableName == "" {
		tableName = DefaultOutboxTableName
	}

	expirationTime := c.Duration(OutboxEventsExpirationTime)
	if expirationTime == 0 {
		expirationTime = DefaultOutboxEventsExpirationTime
	}

	return clean.NewService(
		eventStore,
		tableName,
		expirationTime,
	)
}

func ProvideOutboxCleanerWorker(
	c *cli.Context,
	cleanerService clean.CleanerService,
) *clean.Worker {
	cleanDelay := c.Duration(OutboxCleanIntervalFlag)
	if cleanDelay == 0 {
		cleanDelay = DefaultOutboxWorkerCleanInterval
	}

	return clean.NewWorker(
		cleanDelay,
		cleanerService,
	)
}
