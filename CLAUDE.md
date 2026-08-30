# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## What is this repo

`kc_go_kit` is a personal Go toolkit library (`github.com/evstrART/go_kit`) for building backend microservices. It provides reusable infrastructure components: database clients, MQ, gRPC/HTTP servers, auth tokens, observability, and DI wire sets.

## Commands

```bash
make tests          # run all tests
make lint           # run golangci-lint (timeout 2m)
make fmt            # format code (gofmt + gci import ordering)
make lint-all       # fmt + lint
make lint-arch      # check architectural dependency rules (go-arch-lint)
make coverage       # tests with HTML coverage report
```

Single test:
```bash
go test -count=1 -run TestFuncName ./path/to/package/...
```

Integration tests use testcontainers (Docker required). If flaky, pass `-p 2` or `-p 1`:
```bash
go test -count=1 -p 2 ./...
```

## Code style rules (enforced by golangci-lint)

- Max line length: **120** characters
- Max file length: **500** lines (excluding comments)
- Import sections order (gci): `standard` → `external` → `github.com/evstrART` → `blank` → `dot` → `alias` → `localmodule`
- Constructor must come before struct methods (`funcorder`)
- Receiver name max length: 3 characters
- `golang.org/x/crypto/bcrypt` is **blocklisted**
- `//nolint` directives must have an explanation and be specific
- `TODO`/`FIXME`/`BUG` godox keywords cause lint failures — only `BUG` and `FIXME` are blocked
- Use `any` instead of `interface{}`

## Architecture (from `.go-arch-lint.yml`)

Dependency flow for consumer services (not enforced in this lib itself, but documented for context):

```
main → api, core, services, gateways, stores, metrics, pkg
services → core, stores, qobjects, gateways, metrics, pkg
stores/qobjects → core, metrics, pkg
gateways → core, metrics, internal, pkg
core → pkg
pkg → pkg (no upward deps)
```

## Key packages

### `data`
Core abstractions. `Specification` interface is the central pattern for all data access:
```go
type Specification interface {
    Query() string
    Args() []any
    Details() map[string]any
}
```
`Transaction` and `TransactionManager` for DB transactions. `CacheableSpecification[T]` extends `Specification` with cache key hints.

### `store`
Generic repository over PostgreSQL via the Specification pattern:
```go
store.NewPostgresStore[core.User](postgresClient, errorConfig)
```
Implements `store.Store[T]` — CRUD methods all accept a `data.Specification`. Tx variants accept `data.Transaction` as a second arg.

### `postgres`
`postgres.Client` wraps `sqlx.DB` (pgx driver). Default pool: 5 open / 2 idle conns, 45s lifetime. Also provides `data.SQLTransactionManager`.

### `mq`
RabbitMQ client (`amqp091-go`). For Outbox pattern, **MQ must be created with `Confirm: true`**.

### `outbox`
Transactional outbox pattern. Three components: `Gateway` (save events), `Worker` (send to MQ), `clean.Cleaner` (delete expired). Wire sets: `OutboxGatewaySet`, `OutboxWorkerSet`, `OutboxCleanerSet` from `wires/inject_outbox.go`.

### `logger`
Zap wrapper. Must initialize at startup:
```go
logger.SetProductionLogger() // or SetDebugLogger()
logger.SetServiceName("my-service")
```
Use `logger.P0`–`logger.P4` maturity levels for `Error`/`Fatal` calls. Context carries `RequestIDKey`, `TraceIDKey`, `PackageIDKey`.

### `rest`
`rest.Server` interface with two framework implementations:
- `rest/alko` — Gin-based
- `rest/nitki` — Fiber-based

`rest/fasthttp`, `rest/contextkeys` (shared context key constants).

### `grpc`
- `grpc/server` — wraps `grpc.Server` with OTel stats handler and interceptor chains
- `grpc/client` — gRPC client with dead-letter retry (`dl_retry.go`)

### `wires`
Predefined Google Wire provider sets for all infrastructure. Use these sets when building DI in consumer services:
- `PostgresSet`, `RedisSet`, `MQSet`, `GRPCSet`, `OTelSet`, `OutboxGatewaySet`, `OutboxWorkerSet`, `OutboxCleanerSet`

### `goa`
GOA v3 DSL helpers, error handler, formatter for GOA-based HTTP services.

### `jwt` / `paseto`
Token generation and validation utilities.

### `tests`
Testcontainers wrappers for Postgres, Redis, RabbitMQ — used in integration tests within the kit itself.
