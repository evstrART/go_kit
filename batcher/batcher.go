package batcher

import (
	"context"
	"errors"

	"github.com/doug-martin/goqu/v9"
	"github.com/jmoiron/sqlx"

	_ "github.com/doug-martin/goqu/v9/dialect/postgres"
)

type Service struct {
	goquDB *goqu.Database
}

func NewService(db *sqlx.DB, dialect string) *Service {
	return &Service{
		goquDB: goqu.New(dialect, db.DB),
	}
}

func (s *Service) InsertBatch(ctx context.Context, tableName string, rows []any) error {
	return s.insert(ctx, nil, tableName, rows, nil)
}

func (s *Service) InsertBatchWithTx(ctx context.Context, tx *sqlx.Tx, tableName string, rows []any) error {
	return s.insert(ctx, tx, tableName, rows, nil)
}

func (s *Service) DeleteBatchByValues(ctx context.Context, tableName, column string, values []any) error {
	return s.delete(ctx, nil, tableName, column, values)
}

func (s *Service) DeleteBatchByValuesWithTx(
	ctx context.Context,
	tx *sqlx.Tx,
	tableName, column string,
	values []any,
) error {
	return s.delete(ctx, tx, tableName, column, values)
}

func (s *Service) insert(
	ctx context.Context,
	tx *sqlx.Tx,
	tableName string,
	rows []any,
	modifySQL func(string) (string, error),
) error {
	if len(rows) == 0 {
		return nil
	}

	sqlQuery, args, err := s.buildInsert(tableName, rows, modifySQL)
	if err != nil {
		return err
	}

	return s.exec(ctx, tx, sqlQuery, args...)
}

func (s *Service) buildInsert(
	tableName string,
	rows []any,
	modifySQL func(string) (string, error),
) (string, []any, error) {
	ds := s.goquDB.Insert(tableName).Rows(rows).Prepared(true)

	sqlQuery, args, err := ds.ToSQL()
	if err != nil {
		return "", nil, err
	}

	if modifySQL != nil {
		sqlQuery, err = modifySQL(sqlQuery)
		if err != nil {
			return "", nil, err
		}
	}

	return sqlQuery, args, nil
}

func (s *Service) delete(
	ctx context.Context,
	tx *sqlx.Tx,
	tableName, column string,
	values []any,
) error {
	if len(values) == 0 {
		return nil
	}

	filter := func(ds *goqu.DeleteDataset) *goqu.DeleteDataset {
		return ds.Where(goqu.C(column).In(values))
	}

	sqlQuery, args, err := s.buildDelete(tableName, filter, nil)
	if err != nil {
		return err
	}

	return s.exec(ctx, tx, sqlQuery, args...)
}

func (s *Service) buildDelete(
	tableName string,
	filter func(ds *goqu.DeleteDataset) *goqu.DeleteDataset,
	modifySQL func(string) (string, error),
) (string, []any, error) {
	if filter == nil {
		return "", nil, errors.New("delete filter is required")
	}

	ds := filter(s.goquDB.Delete(tableName)).Prepared(true)

	sqlQuery, args, err := ds.ToSQL()
	if err != nil {
		return "", nil, err
	}

	if modifySQL != nil {
		sqlQuery, err = modifySQL(sqlQuery)
		if err != nil {
			return "", nil, err
		}
	}

	return sqlQuery, args, nil
}

func (s *Service) exec(
	ctx context.Context,
	tx *sqlx.Tx,
	sqlQuery string,
	args ...any,
) error {
	execer := sqlx.ExecerContext(s.goquDB.Db)
	if tx != nil {
		execer = tx
	}

	_, err := execer.ExecContext(ctx, sqlQuery, args...)

	return err
}
