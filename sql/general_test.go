package sql_test

import (
	"testing"

	"github.com/evstrART/go_kit/sql"
)

func TestGeneralExpr(t *testing.T) {
	general := sql.GeneralExpr{}
	expectedResult := "language = $1 AND text LIKE $2 LIMIT $3 OFFSET $4"

	and := sql.And{}

	and = and.AppendExpr(sql.NewEq(sql.EqOperator, "language")).
		AppendExpr(sql.NewEqLike("text"))

	result := general.AppendExpr(and).
		AppendExpr(sql.NewSuffix("LIMIT"), sql.NewSuffix("OFFSET"), nil, nil).
		AppendExpr(nil, nil).
		ToSQL()

	if result != expectedResult {
		t.Fatalf("unexpected result: expected %v but got %v", expectedResult, result)
	}
}
