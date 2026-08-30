package store

import (
	"context"

	"github.com/evstrART/go_kit/data"
)

type Store[T any] interface { //nolint // library realization
	AddOrUpdateBySpec(ctx context.Context, spec data.Specification) error
	AddBySpec(ctx context.Context, spec data.Specification) (T, error)
	GetBySpec(ctx context.Context, spec data.Specification) (T, error)
	GetAllBySpec(ctx context.Context, spec data.Specification) ([]T, error)
	GetCountBySpec(ctx context.Context, spec data.Specification) (count int, err error)
	UpdateBySpec(ctx context.Context, spec data.Specification) (T, error)
	DeleteBySpec(ctx context.Context, spec data.Specification) error
	DeleteWithReturningBySpec(ctx context.Context, spec data.Specification) (T, error)

	AddOrUpdateWithTxBySpec(ctx context.Context, tx data.Transaction, spec data.Specification) error
	AddWithTxBySpec(ctx context.Context, tx data.Transaction, spec data.Specification) (T, error)
	GetWithTxBySpec(ctx context.Context, tx data.Transaction, spec data.Specification) (T, error)
	GetAllWithTxBySpec(ctx context.Context, tx data.Transaction, spec data.Specification) ([]T, error)
	GetCountWithTxBySpec(ctx context.Context, tx data.Transaction, spec data.Specification) (count int, err error)
	UpdateWithTxBySpec(ctx context.Context, tx data.Transaction, spec data.Specification) (T, error)
	DeleteWithTxBySpec(ctx context.Context, tx data.Transaction, spec data.Specification) error
}
