package store

import (
	"context"

	"github.com/evstrART/go_kit/data"
	"github.com/evstrART/go_kit/outbox/models"
	"github.com/evstrART/go_kit/postgres"
)

type (
	EventStore interface {
		Exec(ctx context.Context, spec data.Specification) error
		ExecWithTx(ctx context.Context, spec data.Specification, t data.Transaction) error
		ExecRowsAffected(ctx context.Context, spec data.Specification) (int64, error)
		GetManyWithTx(ctx context.Context, spec data.Specification, t data.Transaction) ([]models.Event, error)
	}

	store struct {
		client *postgres.Client
	}
)

func NewStore(postgresClient *postgres.Client) EventStore {
	return &store{
		client: postgresClient,
	}
}
