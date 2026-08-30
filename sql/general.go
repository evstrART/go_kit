package sql

import (
	"strings"

	"github.com/jmoiron/sqlx"
)

type GeneralExpr struct {
	value strings.Builder
}

func (g GeneralExpr) AppendExpr(exprs ...Expr) GeneralExpr {
	for _, expr := range exprs {
		if expr == nil {
			continue
		}

		g.value.WriteString(expr.GetRaw() + " ")
	}

	return g
}

func (g GeneralExpr) ToSQL() string {
	return sqlx.Rebind(sqlx.DOLLAR, strings.TrimSpace(g.value.String()))
}
