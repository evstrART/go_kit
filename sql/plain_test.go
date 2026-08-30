package sql_test

import (
	"testing"

	"github.com/evstrART/go_kit/sql"
)

func TestSimplePlain(t *testing.T) {
	expectedResult := "GROUP BY c.code"
	plain := sql.NewPlain(expectedResult)

	result := plain.ToSQL()
	if result != expectedResult {
		t.Fatalf("unexpected result: expected %v but got %v", expectedResult, result)
	}
}
func TestGetRawPlain(t *testing.T) {
	expectedResult := "GROUP BY c.code"
	plain := sql.NewPlain(expectedResult)

	result := plain.GetRaw()
	if result != expectedResult {
		t.Fatalf("unexpected result: expected %v but got %v", expectedResult, result)
	}
}

func TestIsSimplePlain(t *testing.T) {
	expectedResult := true
	plain := sql.NewPlain("GROUP BY c.code")

	result := plain.IsSimple()
	if result != expectedResult {
		t.Fatalf("unexpected result: expected %v but got %v", expectedResult, result)
	}
}
