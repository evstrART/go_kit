package sql_test

import (
	"testing"

	"github.com/evstrART/go_kit/sql"
)

func TestCheckSimpleEq(t *testing.T) {
	eq := sql.NewCustomEq("lol", "test")
	expectedResult := "test lol $1"

	query := eq.ToSQL()
	if query != expectedResult {
		t.Fatalf("unexpected result: expected %v but got %v", expectedResult, query)
	}
}

func TestCheckEq(t *testing.T) {
	for operator, value := range sql.Operators {
		eq := sql.NewEq(operator, "test")
		expectedResult := "test " + value + " $1"

		query := eq.ToSQL()
		if query != expectedResult {
			t.Fatalf("unexpected result: expected %v but got %v", expectedResult, query)
		}
	}
}

func TestCheckEqLike(t *testing.T) {
	eq := sql.NewEqLike("test")
	expectedResult := "test LIKE $1"

	query := eq.ToSQL()
	if query != expectedResult {
		t.Fatalf("unexpected result: expected %v but got %v", expectedResult, query)
	}
}

func TestCheckArrayEq(t *testing.T) {
	eq := sql.NewEqArray("test")
	expectedResult := "$1 = ANY (test)"

	query := eq.ToSQL()
	if query != expectedResult {
		t.Fatalf("unexpected result: expected %v but got %v", expectedResult, query)
	}
}

func TestEqSimple(t *testing.T) {
	eq := sql.NewEq(sql.EqOperator, "test")

	if !eq.IsSimple() {
		t.Fatalf("unexpected result: expected true but got %v", eq.IsSimple())
	}
}
