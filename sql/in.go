package sql

import (
	"fmt"
	"strings"

	"github.com/jmoiron/sqlx"
)

type In struct {
	value string
}

var _ = Expr(In{})

func NewIn(
	column string,
	n int,
) In {
	if n <= 0 {
		panic("unexpected n below or equal 0 in NewIn")
	}
	values := "?" + strings.Repeat(", ?", n-1)

	return In{
		value: fmt.Sprintf("%v IN (%v)", column, values),
	}
}

func (i In) IsSimple() bool {
	return true
}

func (i In) ToSQL() string {
	return sqlx.Rebind(sqlx.DOLLAR, i.value)
}

func (i In) GetRaw() string {
	return i.value
}
