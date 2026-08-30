# Outbox documentation

## Description

The outbox module implements the Outbox pattern, which allows events to be stored in a separate database table before they are sent to the message queue (MQ). The gateway stores all event information in the table, and the worker periodically scans this table, retrieving suitable events for processing.

### Main сomponents

1. **Gateway**: Stores events in the table.
2. **Sender Worker**: Scans the table with events and processes them, sending them to the message queue. If sending an event fails, the worker retries.
3. **Cleaner Worker**: Deletes irrelevant events from the table.

### Configuration options

- **ScanDelay**: Interval between event table scans.
- **ScanBatchLimit**: The maximum number of events retrieved from the database in one request.
- **CleanDelay**: Interval between event table cleans.
- **ExpirationTime**: The time after which a successfully sent event will be deleted.
- **TableName**: Table name for events.

## SQL

### Creating an event table

```sql
create type outbox_status_enum as ENUM (
    'CREATED', 
    'SENT', 
    'FAILED_DESERIALIZING'
);

create table outbox (
    id uuid primary key,
    data bytea not null,
    status outbox_status_enum not null,
    created_at timestamp not null,
    send_after timestamp not null
);

create index 
    on outbox(send_after, created_at, id)
    where status = 'CREATED';

create index
	on outbox(send_after)
	where status = 'SENT';
```

You need to add a migration that will create the `outbox` table (or value from configuration options) and the `outbox_status_enum` type in your database.

## Integration with the application

### 1. Addition `OutboxGatewaySet`

**use mq client with enabled Confirm mode !!!**
From `wires/inject_outbox.go` file, use `OutboxGatewaySet` to get the Gateway

### 2. Method replacement `PublishWithContext`

Replace the use of the `PublishWithContext` method with the `Save` method of the gateway. Add the transaction to the parameters. 

Also you can use `BatchSave` method for batch save events in outbox.

### 3. Starting a sender worker

Use `OutboxWorkerSet` from `wires/inject_outbox.go` to get a worker that will process events from the table.

Example of starting a worker in the cmd/outboxworker/run.go file:

```go
package outboxworker

import (
	"context"
	"os"
	"os/signal"
	"syscall"
	"time"

	"b.yadro.com/kos/kc_yourservice_back/api/inject"

	"b.yadro.com/kos/kc_go_kit/logger"

	"github.com/urfave/cli/v2"
)

var Cmd = cli.Command{
	Name:   "outbox-worker",
	Usage:  "start outbox worker",
	Flags:  cmdFlags,
	Action: run,
}

func run(c *cli.Context) error {
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt)
	signal.Notify(sig, syscall.SIGTERM)

	ctx, cancel := context.WithCancel(c.Context)
	defer cancel()

	go func() {
		select {
		case <-ctx.Done():
			return
		case s := <-sig:
			logger.Infof(ctx, "signal %s received", s.String())
			cancel()
		}
	}()

	app, err := inject.InitializeOutboxWorker(c, ctx)
	if err != nil {
		logger.Fatalf(ctx, "main: cannot initialize outbox worker: %s", err)
	}
	defer app.PostgresClient.Close()
	defer app.RabbitMQ.Close()

	go func() {
		err := app.Worker.Run(ctx)
		if err != nil {
			logger.Fatalf(ctx, err.Error())
		}
	}()

	logger.Info(ctx, "outbox worker started")
	<-ctx.Done()
	logger.Debug(ctx, "ctx end received")

	closeCtx, closeCancel := context.WithTimeout(ctx, time.Second*30)

	if err := app.TracerShutdown(closeCtx); err != nil {
		logger.Error(closeCtx, logger.P0, "failed to properly flush tracer", "error", err)
	}

	closeCancel()
	logger.Debug(ctx, "shutdown")
	return nil
}
```

```go
type ContainerOutboxWorker struct {
	Worker *outbox.Worker

	PostgresClient *postgres.Client
	RabbitMQ       *mq.Client
	TracerShutdown wires.TracingShutdown
}

func NewContainerOutboxWorker(
	postgresClient *postgres.Client,
	worker *outbox.Worker,
	rabbitMQ *mq.Client,
	tsh wires.TracingShutdown,
) ContainerOutboxWorker {
	return ContainerOutboxWorker{
		Worker:         worker,
		PostgresClient: postgresClient,
		RabbitMQ:       rabbitMQ,
		TracerShutdown: tsh,
	}
}

```

Flags:

```go
&cli.DurationFlag{
	Name:    "outbox-publish-retry-delay",
	Usage:   "outbox publish retry delay",
	EnvVars: []string{"OUTBOX_PUBLISH_RETRY_DELAY"},
},
&cli.StringFlag{
	Name:    "outbox-publish-confirm-wait-time",
	Usage:   "outbox publish confirm wait time",
	EnvVars: []string{"OUTBOX_PUBLISH_CONFIRM_WAIT_TIME"},
},
&cli.DurationFlag{
	Name:    "outbox-worker-scan-interval",
	Usage:   "outbox worker scan interval",
	EnvVars: []string{"OUTBOX_WORKER_SCAN_INTERVAL"},
},
&cli.IntFlag{
	Name:    "outbox-worker-scan-batch-limit",
	Usage:   "outbox worker scan batch limit",
	EnvVars: []string{"OUTBOX_WORKER_SCAN_BATCH_LIMIT"},
},
&cli.StringFlag{
	Name:    "outbox-table-name",
	Usage:   "outbox table name",
	EnvVars: []string{"OUTBOX_TABLE_NAME"},
},
```
### 4. Starting a cleaner worker
Use `OutboxCleanerSet` from `wires/inject_outbox.go` to get a cleaner worker that will deletes irrelevant events from the table.

Example of starting a worker in the cmd/outbox-cleaner/run.go file:

```go
package outboxcleaner

import (
	"context"
	"os"
	"os/signal"
	"syscall"
	"time"

	"b.yadro.com/kos/kc_yourservice_back/api/inject"

	"b.yadro.com/kos/kc_go_kit/logger"

	"github.com/urfave/cli/v2"
)

var Cmd = cli.Command{
	Name:   "outbox-cleaner-worker",
	Usage:  "start outbox cleaner",
	Flags:  cmdFlags,
	Action: run,
}

func run(c *cli.Context) error {
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt)
	signal.Notify(sig, syscall.SIGTERM)

	ctx, cancel := context.WithCancel(c.Context)
	defer cancel()

	go func() {
		select {
		case <-ctx.Done():
			return
		case s := <-sig:
			logger.Infof(ctx, "signal %s received", s.String())
			cancel()
		}
	}()

	app, err := inject.InitializeOutboxCleaner(c, ctx)
	if err != nil {
		logger.Fatalf(ctx, "main: cannot initialize outbox cleaner worker: %s", err)
	}
	defer app.PostgresClient.Close()

	go func() {
		err := app.Worker.Run(ctx)
		if err != nil {
			logger.Fatalf(ctx, err.Error())
		}
	}()

	logger.Info(ctx, "outbox cleaner worker started")
	<-ctx.Done()
	logger.Debug(ctx, "ctx end received")

	closeCtx, closeCancel := context.WithTimeout(ctx, time.Second*30)

	if err := app.TracerShutdown(closeCtx); err != nil {
		logger.Error(closeCtx, logger.P0, "failed to properly flush tracer", "error", err)
	}

	closeCancel()
	logger.Debug(ctx, "shutdown")
	return nil
}
```

```go
type ContainerOutboxCleaner struct {
	Worker *clean.Cleaner

	PostgresClient *postgres.Client
	TracerShutdown wires.TracingShutdown
}

func NewContainerOutboxCleaner(
	postgresClient *postgres.Client,
	worker *clean.Worker,
	tsh wires.TracingShutdown,
) ContainerOutboxCleaner {
	return ContainerOutboxCleaner{
		Worker:         worker,
		PostgresClient: postgresClient,
		TracerShutdown: tsh,
	}
}

```

Flags:
```go
&cli.DurationFlag{
	Name:    "outbox-worker-clean-interval",
	Usage:   "outbox worker clean interval",
	EnvVars: []string{"OUTBOX_WORKER_CLEAN_INTERVAL"},
},
&cli.DurationFlag{
	Name:    "outbox-events-expiration-time",
	Usage:   "outbox events expiration time",
	EnvVars: []string{"OUTBOX_EVENTS_EXPIRATION_TIME"},
},
&cli.StringFlag{
	Name:    "outbox-table-name",
	Usage:   "outbox table name",
	EnvVars: []string{"OUTBOX_TABLE_NAME"},
},
```
Alternative approach:

Add Cleaner *clean.Worker to ContainerOutboxWorker and run it in a goroutine in cmd/outboxworker/run.go file:

```go
go func() {
	err := app.Worker.Run(ctx)
	if err != nil {
	logger.Fatalf(ctx, err.Error())
	}

	err = app.Cleaner.Run(ctx)
	if err != nil {
	logger.Fatalf(ctx, err.Error())
	}
}()
```