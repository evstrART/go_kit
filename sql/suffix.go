package sql

import "github.com/jmoiron/sqlx"

type Suffix struct {
	value string
}

var _ = Expr(Suffix{})

func NewSuffix(value string) Suffix {
	return Suffix{value: value + " ?"}
}

func (s Suffix) GetRaw() string {
	return s.value
}

func (s Suffix) IsSimple() bool {
	return true
}

func (s Suffix) ToSQL() string {
	return sqlx.Rebind(sqlx.DOLLAR, s.value)
}
