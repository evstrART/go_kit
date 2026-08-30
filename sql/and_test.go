package sql_test

import (
	"fmt"
	"testing"

	"github.com/evstrART/go_kit/sql"
)

type testExpr struct{}

var testValue = "test!"

func (t testExpr) IsSimple() bool {
	return true
}

func (t testExpr) ToSQL() string {
	return testValue
}

func (t testExpr) GetRaw() string {
	return testValue
}

func TestAndOneElement(t *testing.T) {
	and := sql.And{}
	expectedResult := testValue

	and = and.AppendExpr(testExpr{})

	query := and.ToSQL()

	if query != expectedResult {
		t.Fatalf("unexpected result: expected %v but got %v", expectedResult, query)
	}
}

func TestAndZeroElements(t *testing.T) {
	and := sql.And{}
	expectedResult := ""

	query := and.ToSQL()

	if query != expectedResult {
		t.Fatalf("unexpected result: expected %v but got %v", expectedResult, query)
	}
}

func TestAndNestedElements(t *testing.T) {
	and := sql.And{}
	expectedResult := fmt.Sprintf(
		"%v AND (%v AND %v AND (%v AND %v))",
		testValue, testValue, testValue, testValue, testValue,
	)

	and = and.AppendExpr(testExpr{})

	and2 := sql.And{}

	and2 = and2.AppendExpr(testExpr{})
	and2 = and2.AppendExpr(testExpr{})

	and3 := sql.And{}

	and3 = and3.AppendExpr(testExpr{})
	and3 = and3.AppendExpr(testExpr{})

	and2 = and2.AppendExpr(and3)

	and = and.AppendExpr(and2)

	query := and.ToSQL()

	if query != expectedResult {
		t.Fatalf("unexpected result: expected %v but got %v", expectedResult, query)
	}
}

func TestMergingAnd(t *testing.T) {
	and := sql.And{}
	expectedResult := fmt.Sprintf(
		"%v AND (%v AND %v AND %v)",
		testValue, testValue, testValue, testValue,
	)

	and = and.AppendExpr(testExpr{})

	and2 := sql.And{}

	and2 = and2.AppendExpr(testExpr{})
	and2 = and2.AppendExpr(testExpr{})

	and3 := sql.And{}

	and3 = and3.AppendExpr(testExpr{})

	and2 = and2.AppendExpr(and3)

	and = and.AppendExpr(and2)

	query := and.ToSQL()

	if query != expectedResult {
		t.Fatalf("unexpected result: expected %v but got %v", expectedResult, query)
	}
}

func TestKolya(t *testing.T) {
	and := sql.And{}
	expectedResult := "language = $1 AND text LIKE $2"

	langCond := sql.NewEq(sql.EqOperator, "language")
	qCond := sql.NewEqLike("text")

	query := and.AppendExpr(langCond).AppendExpr(qCond).ToSQL()

	if query != expectedResult {
		t.Fatalf("unexpected result! Expected %v but got %v",
			expectedResult, query,
		)
	}
}

func TestKolya2(t *testing.T) {
	and := sql.And{}
	expectedResult := "language = $1 AND text LIKE $2 AND (language = $3 AND text LIKE $4)"

	langCond := sql.NewEq(sql.EqOperator, "language")

	and = and.AppendExpr(&langCond)

	qCond := sql.NewEqLike("text")

	and = and.AppendExpr(qCond)
	and = and.AppendExpr(and)

	query := and.ToSQL()

	if query != expectedResult {
		t.Fatalf("unexpected result! Expected %v but got %v",
			expectedResult, query,
		)
	}
}

func TestNilExpr(t *testing.T) {
	and := sql.And{}
	expectedResult := "language = $1 AND text LIKE $2"

	result := and.AppendExpr(sql.NewEq(sql.EqOperator, "language")).
		AppendExpr(nil, nil, nil).
		AppendExpr(nil).
		AppendExpr(sql.NewEqLike("text")).
		ToSQL()

	if result != expectedResult {
		t.Fatalf("unexpected result! Expected %v but got %v",
			expectedResult, result,
		)
	}
}
