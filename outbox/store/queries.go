package store

import (
	"context"
	"fmt"

	"github.com/evstrART/go_kit/data"
	"github.com/evstrART/go_kit/logger"
	"github.com/evstrART/go_kit/outbox/models"
)

func (s *store) GetManyWithTx(
	ctx context.Context, spec data.Specification, t data.Transaction,
) ([]models.Event, error) {
	tx, ok := t.(*data.SQLTx)
	if !ok {
		logger.Fatal(ctx, "expected *sqlx.Tx on transaction")
	}

	events := make([]models.Event, 0)

	if spec != nil {
		err := tx.SelectContext(ctx, &events, spec.Query(), spec.Args()...)
		if err != nil {
			return nil, fmt.Errorf(
				"events GetManyWithTx %v %v %w",
				spec.Query(),
				spec.Args(),
				err,
			)
		}
	}

	return events, nil
}
