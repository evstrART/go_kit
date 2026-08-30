package store

import (
	"context"
	"database/sql"
	"errors"

	"github.com/evstrART/go_kit/data"
	"github.com/evstrART/go_kit/postgres"
)

type store[T any] struct {
	postgresClient *postgres.Client
	errorConfig    ErrorConfig
}

func NewPostgresStore[T any](
	postgresClient *postgres.Client,
	errorConfig ErrorConfig,
) Store[T] {
	return &store[T]{
		postgresClient: postgresClient,
		errorConfig:    errorConfig,
	}
}

func (s *store[T]) AddOrUpdateBySpec(
	ctx context.Context,
	spec data.Specification,
) error {
	result, err := s.postgresClient.ExecContext(ctx,
		spec.Query(),
		spec.Args()...,
	)
	if err != nil {
		return err
	}

	affectedCount, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if affectedCount == 0 {
		return s.errorConfig.ErrEntityNotFound
	}

	return nil
}

func (s *store[T]) AddBySpec(
	ctx context.Context,
	spec data.Specification,
) (T, error) {
	var entity T

	err := s.postgresClient.GetContext(ctx, &entity,
		spec.Query(),
		spec.Args()...,
	)
	if err != nil {
		return entity, err
	}

	return entity, nil
}

func (s *store[T]) DeleteBySpec(
	ctx context.Context,
	spec data.Specification,
) error {
	result, err := s.postgresClient.ExecContext(ctx,
		spec.Query(),
		spec.Args()...,
	)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return s.errorConfig.ErrEntityNotFound
	}

	return nil
}

func (s *store[T]) DeleteWithReturningBySpec(ctx context.Context, spec data.Specification) (T, error) {
	var entity T

	err := s.postgresClient.GetContext(ctx, &entity, spec.Query(), spec.Args()...)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return entity, s.errorConfig.ErrEntityNotFound
		}

		return entity, err
	}

	return entity, nil
}

func (s *store[T]) GetAllBySpec(
	ctx context.Context,
	spec data.Specification,
) ([]T, error) {
	var entities []T

	err := s.postgresClient.SelectContext(ctx, &entities,
		spec.Query(),
		spec.Args()...,
	)
	if err != nil {
		return nil, err
	}

	return entities, nil
}

func (s *store[T]) GetBySpec(
	ctx context.Context,
	spec data.Specification,
) (T, error) {
	var entity T

	err := s.postgresClient.GetContext(ctx, &entity,
		spec.Query(),
		spec.Args()...,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return entity, s.errorConfig.ErrEntityNotFound
		}

		return entity, err
	}

	return entity, nil
}

func (s *store[T]) GetCountBySpec(
	ctx context.Context,
	spec data.Specification,
) (int, error) {
	var count int

	err := s.postgresClient.GetContext(ctx, &count,
		spec.Query(),
		spec.Args()...,
	)
	if err != nil {
		return 0, err
	}

	return count, nil
}

func (s *store[T]) UpdateBySpec(
	ctx context.Context,
	spec data.Specification,
) (T, error) {
	var entity T

	err := s.postgresClient.GetContext(ctx, &entity,
		spec.Query(),
		spec.Args()...,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return entity, s.errorConfig.ErrEntityNotFound
		}

		return entity, err
	}

	return entity, nil
}

func (s *store[T]) AddOrUpdateWithTxBySpec(
	ctx context.Context,
	tx data.Transaction,
	spec data.Specification,
) error {
	sqlTx := data.GetSQLTx(tx)

	_, err := sqlTx.ExecContext(ctx,
		spec.Query(),
		spec.Args()...,
	)
	if err != nil {
		return err
	}

	return nil
}

func (s *store[T]) AddWithTxBySpec(
	ctx context.Context,
	tx data.Transaction,
	spec data.Specification,
) (T, error) {
	sqlTx := data.GetSQLTx(tx)

	var entity T

	err := sqlTx.GetContext(ctx, &entity,
		spec.Query(),
		spec.Args()...,
	)
	if err != nil {
		return entity, err
	}

	return entity, nil
}

func (s *store[T]) DeleteWithTxBySpec(
	ctx context.Context,
	tx data.Transaction,
	spec data.Specification,
) error {
	sqlTx := data.GetSQLTx(tx)

	result, err := sqlTx.ExecContext(ctx,
		spec.Query(),
		spec.Args()...,
	)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return s.errorConfig.ErrEntityNotFound
	}

	return nil
}

func (s *store[T]) GetAllWithTxBySpec(
	ctx context.Context,
	tx data.Transaction,
	spec data.Specification,
) ([]T, error) {
	sqlTx := data.GetSQLTx(tx)

	var entities []T

	err := sqlTx.SelectContext(ctx, &entities,
		spec.Query(),
		spec.Args()...,
	)
	if err != nil {
		return nil, err
	}

	return entities, nil
}

func (s *store[T]) GetWithTxBySpec(
	ctx context.Context,
	tx data.Transaction,
	spec data.Specification,
) (T, error) {
	sqlTx := data.GetSQLTx(tx)

	var entity T

	err := sqlTx.GetContext(ctx, &entity,
		spec.Query(),
		spec.Args()...,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return entity, s.errorConfig.ErrEntityNotFound
		}

		return entity, err
	}

	return entity, nil
}

func (s *store[T]) GetCountWithTxBySpec(
	ctx context.Context,
	tx data.Transaction,
	spec data.Specification,
) (int, error) {
	sqlTx := data.GetSQLTx(tx)

	var count int

	err := sqlTx.GetContext(ctx, &count,
		spec.Query(),
		spec.Args()...,
	)
	if err != nil {
		return 0, err
	}

	return count, nil
}

func (s *store[T]) UpdateWithTxBySpec(
	ctx context.Context,
	tx data.Transaction,
	spec data.Specification,
) (T, error) {
	sqlTx := data.GetSQLTx(tx)

	var entity T

	err := sqlTx.GetContext(ctx, &entity,
		spec.Query(),
		spec.Args()...,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return entity, s.errorConfig.ErrEntityNotFound
		}

		return entity, err
	}

	return entity, nil
}
