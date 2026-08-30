package sql_test

import (
	"testing"

	"github.com/evstrART/go_kit/sql"
)

func TestSimpleSuffix(t *testing.T) {
	suffix := sql.NewSuffix("LIMIT")
	expectedResult := "LIMIT $1"

	result := suffix.ToSQL()

	if result != expectedResult {
		t.Fatalf("unexpected result: expected %v but got %v", expectedResult, result)
	}
}

func TestGetRawSuffix(t *testing.T) {
	suffix := sql.NewSuffix("LIMIT")
	expectedResult := "LIMIT ?"

	result := suffix.GetRaw()

	if result != expectedResult {
		t.Fatalf("unexpected result: expected %v but got %v", expectedResult, result)
	}
}

func TestIsSimpleSuffix(t *testing.T) {
	suffix := sql.NewSuffix("LIMIT")
	expectedResult := true

	result := suffix.IsSimple()

	if result != expectedResult {
		t.Fatalf("unexpected result: expected %v but got %v", expectedResult, result)
	}
}
