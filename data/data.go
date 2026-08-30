package data

import "context"

type Specification interface {
	Query() string
	Args() []any
	Details() map[string]any
}

// CacheableSpecification represents a specification that includes
// caching information along with the query and its parameters.
type CacheableSpecification[T any] interface {
	Specification

	// KeysToSet returns a slice of cache keys that should be set
	// or updated after executing this specification.
	KeysToSet() []string

	// KeysToDel returns a slice of cache keys that should be
	// invalidated or deleted when executing this specification.
	KeysToDel() []string

	// Data returns the entity that was used to
	// construct this specification.
	Data() T
}

type Transaction interface {
	Rollback()
	RollbackWithErr() error
	Commit() error
}

type TransactionManager interface {
	BeginTx(ctx context.Context, options ...any) (Transaction, error)
}
