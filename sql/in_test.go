package sql_test

import (
	"testing"

	"github.com/evstrART/go_kit/sql"
)

func TestBaseIn(t *testing.T) {
	in := sql.NewIn("test", 5)
	expectedResult := "test IN ($1, $2, $3, $4, $5)"

	result := in.ToSQL()

	if expectedResult != result {
		t.Fatalf("unexpected result: expected %v but got %v",
			expectedResult, result,
		)
	}
}

func TestZeroIn(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Fatal("expected panic but nothing got")
		}
	}()
	in := sql.NewIn("test", 0)

	in.ToSQL()
}

func TestOneIn(t *testing.T) {
	in := sql.NewIn("test", 1)
	expectedResult := "test IN ($1)"

	result := in.ToSQL()

	if expectedResult != result {
		t.Fatalf("unexpected result: expected %v but got %v",
			expectedResult, result,
		)
	}
}

func TestIsSimpleIn(t *testing.T) {
	in := sql.NewIn("test", 2)
	expectedResult := true

	result := in.IsSimple()

	if result != expectedResult {
		t.Fatalf("unexpected result: expected %v but got %v",
			expectedResult, result,
		)
	}
}

func TestGetRawIn(t *testing.T) {
	in := sql.NewIn("test", 2)
	expectedResult := "test IN (?, ?)"

	result := in.GetRaw()

	if result != expectedResult {
		t.Fatalf("unexpected result: expected %v but got %v",
			expectedResult, result,
		)
	}
}
