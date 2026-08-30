package sql_test

import (
	"testing"

	"github.com/evstrART/go_kit/sql"
)

func TestOrOneElement(t *testing.T) {
	or := sql.Or{}
	expectedResult := "test!"

	or = or.AppendExpr(testExpr{})

	query := or.ToSQL()

	if query != expectedResult {
		t.Fatalf("unexpected result: expected %v but got %v", expectedResult, query)
	}
}

func TestOrZeroElements(t *testing.T) {
	or := sql.Or{}
	expectedResult := ""

	query := or.ToSQL()

	if query != expectedResult {
		t.Fatalf("unexpected result: expected %v but got %v", expectedResult, query)
	}
}

func TestOrNestedElements(t *testing.T) {
	or := sql.Or{}
	expectedResult := "test! OR (test! OR test! OR (test! OR test!))"

	or = or.AppendExpr(testExpr{})

	or2 := sql.Or{}

	or2 = or2.AppendExpr(testExpr{})
	or2 = or2.AppendExpr(testExpr{})

	or3 := sql.Or{}

	or3 = or3.AppendExpr(testExpr{})
	or3 = or3.AppendExpr(testExpr{})

	or2 = or2.AppendExpr(or3)

	or = or.AppendExpr(or2)

	query := or.ToSQL()

	if query != expectedResult {
		t.Fatalf("unexpected result: expected %v but got %v", expectedResult, query)
	}
}

func TestMergingOr(t *testing.T) {
	or := sql.Or{}
	expectedResult := "test! OR (test! OR test! OR test!)"

	or = or.AppendExpr(testExpr{})

	or2 := sql.Or{}

	or2 = or2.AppendExpr(testExpr{})
	or2 = or2.AppendExpr(testExpr{})

	or3 := sql.Or{}

	or3 = or3.AppendExpr(testExpr{})

	or2 = or2.AppendExpr(or3)

	or = or.AppendExpr(or2)

	query := or.ToSQL()

	if query != expectedResult {
		t.Fatalf("unexpected result: expected %v but got %v", expectedResult, query)
	}
}

func TestNilOrExpr(t *testing.T) {
	or := sql.Or{}
	expectedResult := "language = $1 OR text LIKE $2"

	result := or.AppendExpr(sql.NewEq(sql.EqOperator, "language")).
		AppendExpr(nil).
		AppendExpr(nil, nil).
		AppendExpr(sql.NewEqLike("text")).
		ToSQL()

	if result != expectedResult {
		t.Fatalf("unexpected result! Expected %v but got %v",
			expectedResult, result,
		)
	}
}
