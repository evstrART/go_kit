package sql

type Expr interface {
	ToSQL() string
	GetRaw() string
	IsSimple() bool
}
