package store

import (
	"context"
	"fmt"

	"github.com/evstrART/go_kit/data"
	"github.com/evstrART/go_kit/logger"
)

func (s *store) Exec(
	ctx context.Context,
	spec data.Specification,
) error {
	_, err := s.client.ExecContext(ctx, spec.Query(), spec.Args()...)
	if err != nil {
		return fmt.Errorf(
			"event Exec %v %v %w",
			spec.Query(),
			spec.Args(),
			err,
		)
	}

	return nil
}

func (s *store) ExecWithTx(
	ctx context.Context,
	spec data.Specification,
	t data.Transaction,
) error {
	tx, ok := t.(*data.SQLTx)
	if !ok {
		logger.Fatal(ctx, "expected *sqlx.Tx on transaction")
	}

	_, err := tx.ExecContext(ctx, spec.Query(), spec.Args()...)
	if err != nil {
		return fmt.Errorf(
			"event ExecWithTx %v %v %w",
			spec.Query(),
			spec.Args(),
			err,
		)
	}

	return nil
}

func (s *store) ExecRowsAffected(
	ctx context.Context,
	spec data.Specification,
) (int64, error) {
	res, err := s.client.ExecContext(ctx, spec.Query(), spec.Args()...)
	if err != nil {
		return 0, fmt.Errorf(
			"event ExecRowsAffected %v %v %w",
			spec.Query(),
			spec.Args(),
			err,
		)
	}

	rows, err := res.RowsAffected()
	if err != nil {
		return 0, err
	}

	return rows, nil
}
