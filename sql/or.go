package sql

import (
	"strings"

	"github.com/jmoiron/sqlx"
)

type Or struct {
	exprs []Expr
}

var _ = Expr(Or{})

func (o Or) AppendExpr(exprs ...Expr) Or {
	o.exprs = append(o.exprs, exprs...)

	return o
}

func (o Or) IsSimple() bool {
	return len(o.exprs) < 2
}

func (o Or) ToSQL() string {
	return sqlx.Rebind(sqlx.DOLLAR, o.GetRaw())
}

func (o Or) GetRaw() string {
	query := strings.Builder{}
	for i, value := range o.exprs {
		if value == nil {
			continue
		}

		if i != 0 {
			query.WriteString(" OR ")
		}
		if value.IsSimple() {
			query.WriteString(value.GetRaw())
		} else {
			query.WriteString("(" + value.GetRaw() + ")")
		}
	}

	return query.String()
}
