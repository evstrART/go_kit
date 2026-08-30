package sql

import (
	"fmt"

	"github.com/jmoiron/sqlx"
)

type Operator uint8

const (
	EqOperator = Operator(iota + 1)
	NeqOperator
	GreaterOperator
	LessOperator
	GreaterOrEqOperator
	LessOrEqOperator
	LikeOperator
)

var Operators = map[Operator]string{
	EqOperator:          "=",
	NeqOperator:         "<>",
	GreaterOperator:     ">",
	LessOperator:        "<",
	GreaterOrEqOperator: ">=",
	LessOrEqOperator:    "<=",
	LikeOperator:        "LIKE",
}

type Eq struct {
	value string
}

var _ = Expr(Eq{})

func NewCustomEq(
	operator string,
	column string,
) Eq {
	return Eq{
		value: fmt.Sprintf("%v "+operator+" ?", column),
	}
}

func NewEq(
	operator Operator,
	column string,
) Eq {
	return Eq{
		value: fmt.Sprintf("%v "+Operators[operator]+" ?", column),
	}
}

func NewEqLike(
	column string,
) Eq {
	return NewEq(LikeOperator, column)
}

func NewEqArray(
	column string,
) Eq {
	return Eq{
		value: fmt.Sprintf("? = ANY (%v)", column),
	}
}

func (e Eq) IsSimple() bool {
	return true
}

func (e Eq) ToSQL() string {
	return sqlx.Rebind(sqlx.DOLLAR, e.GetRaw())
}

func (e Eq) GetRaw() string {
	return e.value
}
