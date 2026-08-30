package sql

import (
	"strings"

	"github.com/jmoiron/sqlx"
)

type And struct {
	exprs []Expr
}

var _ = Expr(And{})

func (a And) AppendExpr(exprs ...Expr) And {
	a.exprs = append(a.exprs, exprs...)

	return a
}

func (a And) IsSimple() bool {
	return len(a.exprs) < 2
}

func (a And) ToSQL() string {
	return sqlx.Rebind(sqlx.DOLLAR, a.GetRaw())
}

func (a And) GetRaw() string {
	query := strings.Builder{}
	for i, value := range a.exprs {
		if value == nil {
			continue
		}

		if i != 0 {
			query.WriteString(" AND ")
		}

		if value.IsSimple() {
			query.WriteString(value.GetRaw())
		} else {
			query.WriteString("(" + value.GetRaw() + ")")
		}
	}

	return query.String()
}
