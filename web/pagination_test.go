package web_test

import (
	"testing"

	"github.com/evstrART/go_kit/web"
)

func TestPagination(t *testing.T) {
	for i, test := range []struct {
		Page  int
		Limit int
		Total int

		ExpectedPageCount int
		ExpectedOffset    int
		ExpectedLimit     int
		ExpectedPage      int
	}{
		{
			Page:  1,
			Limit: 29,
			Total: 29,

			ExpectedPageCount: 1,
			ExpectedOffset:    0,
			ExpectedLimit:     29,
			ExpectedPage:      1,
		},
		{
			Page:  1,
			Limit: 29,
			Total: 30,

			ExpectedPageCount: 2,
			ExpectedOffset:    0,
			ExpectedLimit:     29,
			ExpectedPage:      1,
		},
		{
			Page:  2,
			Limit: 20,
			Total: 30,

			ExpectedPageCount: 2,
			ExpectedOffset:    20,
			ExpectedLimit:     20,
			ExpectedPage:      2,
		},
		{
			Page:  2,
			Limit: 0,
			Total: 30,

			ExpectedPageCount: 2,
			ExpectedOffset:    20,
			ExpectedLimit:     20,
			ExpectedPage:      2,
		},
		{
			Page:  0,
			Limit: 10,
			Total: 30,

			ExpectedPageCount: 3,
			ExpectedOffset:    0,
			ExpectedLimit:     10,
			ExpectedPage:      1,
		},
	} {
		q := web.PaginationQuery{
			Page:  test.Page,
			Limit: test.Limit,
		}

		resultPageCount := q.GetPageCount(test.Total)
		resultPage := q.GetPage()
		resultOffset := q.GetOffset()
		resultLimit := q.GetLimit()

		if test.ExpectedPageCount != resultPageCount {
			t.Errorf("unexpected page count (%d): expected %v but got %v",
				i, test.ExpectedPageCount, resultPageCount,
			)
		}

		if test.ExpectedPage != resultPage {
			t.Errorf("unexpected page (%d): expected %v but got %v",
				i, test.ExpectedPage, resultPage,
			)
		}

		if test.ExpectedOffset != resultOffset {
			t.Errorf("unexpected offset (%d): expected %v but got %v",
				i, test.ExpectedOffset, resultOffset,
			)
		}

		if test.ExpectedLimit != resultLimit {
			t.Errorf("unexpected limit (%d): expected %v but got %v",
				i, test.ExpectedLimit, resultLimit,
			)
		}
	}
}
