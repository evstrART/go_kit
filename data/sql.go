package data

import (
	"context"
	"database/sql"
	"errors"

	"github.com/jmoiron/sqlx"

	"github.com/evstrART/go_kit/logger"
	"github.com/evstrART/go_kit/postgres"
)

type (
	sqlTransactionManager struct {
		postgresClient *postgres.Client
	}

	SQLTx struct {
		*sqlx.Tx
	}

	sqlSpec struct {
		SQL       string
		Arguments []any
	}

	sqlCacheSpec[T any] struct {
		sqlSpec

		cacheData CacheInfo[T]
	}

	CacheInfo[T any] struct {
		KeysToSet    []string
		KeysToDelete []string
		Data         T
	}

	SQLBuilder interface {
		ToSql() (string, []any, error)
	}
)

var _ = TransactionManager(&sqlTransactionManager{})
var _ = Specification(&sqlSpec{})

func NewSQLTransactionManager(
	postgresClient *postgres.Client,
) TransactionManager {
	return &sqlTransactionManager{
		postgresClient: postgresClient,
	}
}

func (tm *sqlTransactionManager) BeginTx(
	ctx context.Context,
	options ...any,
) (Transaction, error) {
	var sqlOptions *sql.TxOptions
	if len(options) != 0 {
		var ok bool
		sqlOptions, ok = options[0].(*sql.TxOptions)
		if !ok {
			panic("incorrect usage of tx options. Expected *sql.TxOptions as first options")
		}
	}

	tx, err := tm.postgresClient.BeginTxx(ctx, sqlOptions)
	if err != nil {
		return nil, err
	}

	return &SQLTx{Tx: tx}, nil
}

func GetSQLTx(tx Transaction) *SQLTx {
	sqlTx, ok := tx.(*SQLTx)
	if !ok {
		logger.Fatal(context.Background(), "expected *data.SQLTx but got another")
	}

	return sqlTx
}

// RollbackWithErr is default method from sql/sqlx.
//
// If you just want to log error use Rollback()
func (tx *SQLTx) RollbackWithErr() error {
	return tx.Tx.Rollback()
}

// Rollback will log all errors as P0 except error with already done tx.
//
// For handling errors use RollbackWithErr() instead
func (tx *SQLTx) Rollback() {
	err := tx.RollbackWithErr()
	if err != nil && !errors.Is(err, sql.ErrTxDone) {
		logger.Error(context.Background(), logger.P0, "error with tx rollback: "+err.Error())
	}
}

func NewSQLSpec(query string, args ...any) Specification {
	return &sqlSpec{
		SQL:       query,
		Arguments: args,
	}
}

func (s *sqlSpec) Query() string {
	return s.SQL
}

func (s *sqlSpec) Args() []any {
	return s.Arguments
}

func (s *sqlSpec) Details() map[string]any {
	return nil
}

func NewSQLSpecFromBuilder(builder SQLBuilder) Specification {
	query, args, err := builder.ToSql()
	if err != nil {
		panic(err)
	}

	return &sqlSpec{
		SQL:       query,
		Arguments: args,
	}
}

func NewSQLCacheSpec[T any](
	cacheData CacheInfo[T],
	query string,
	args ...any,
) CacheableSpecification[T] {
	return &sqlCacheSpec[T]{
		sqlSpec: sqlSpec{
			SQL:       query,
			Arguments: args,
		},
		cacheData: cacheData,
	}
}

func (s *sqlCacheSpec[T]) KeysToSet() []string {
	return s.cacheData.KeysToSet
}

func (s *sqlCacheSpec[T]) KeysToDel() []string {
	return s.cacheData.KeysToDelete
}

func (s *sqlCacheSpec[T]) Data() T {
	return s.cacheData.Data
}
