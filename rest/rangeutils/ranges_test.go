package rangeutils_test

import (
	"errors"
	"reflect"
	"testing"

	"github.com/evstrART/go_kit/rest/rangeutils"
)

func TestRanges(t *testing.T) {
	// test diff inputs
	for _, test := range []struct {
		Name           string
		InputString    string
		InputSize      int64
		Expected       rangeutils.Range
		ExpectedAmount int

		WantErr bool
		Err     error
	}{
		{
			Name:        "One range",
			InputString: "bytes=0-100",
			InputSize:   200,
			Expected: rangeutils.Range{
				Type: "bytes",
				Ranges: []rangeutils.RangeSet{
					{
						Start:  0,
						Length: 101,
					},
				},
			},
			ExpectedAmount: 1,
			WantErr:        false,
			Err:            nil,
		},
		{
			Name:           "Bad range type",
			InputString:    "fish=0-100",
			InputSize:      200,
			Expected:       rangeutils.Range{},
			ExpectedAmount: 0,
			WantErr:        true,
			Err:            rangeutils.ErrRangeMalformed,
		},
		{
			Name:        "Several ranges",
			InputString: "bytes=0-99, 100-199",
			InputSize:   400,
			Expected: rangeutils.Range{
				Type: "bytes",
				Ranges: []rangeutils.RangeSet{
					{
						Start:  0,
						Length: 100,
					},
					{
						Start:  100,
						Length: 100,
					},
				},
			},
			ExpectedAmount: 2,
			WantErr:        false,
			Err:            nil,
		},
		{
			Name:        "Several ranges no space between",
			InputString: "bytes=0-99,100-299",
			InputSize:   400,
			Expected: rangeutils.Range{
				Type: "bytes",
				Ranges: []rangeutils.RangeSet{
					{
						Start:  0,
						Length: 100,
					},
					{
						Start:  100,
						Length: 200,
					},
				},
			},
			ExpectedAmount: 2,
			WantErr:        false,
			Err:            nil,
		},
		{
			Name:        "Last 100 bytes",
			InputString: "bytes=-100",
			InputSize:   400,
			Expected: rangeutils.Range{
				Type: "bytes",
				Ranges: []rangeutils.RangeSet{
					{
						Start:  300,
						Length: 100,
					},
				},
			},
			ExpectedAmount: 1,
			WantErr:        false,
			Err:            nil,
		},
		{
			Name:        "Over the size",
			InputString: "bytes=0-999",
			InputSize:   400,
			Expected: rangeutils.Range{
				Type: "bytes",
				Ranges: []rangeutils.RangeSet{
					{
						Start:  0,
						Length: 400,
					},
				},
			},
			ExpectedAmount: 1,
			WantErr:        false,
			Err:            nil,
		},
		{
			Name:           "Empty range",
			InputString:    "",
			InputSize:      400,
			Expected:       rangeutils.Range{},
			ExpectedAmount: 0,
			WantErr:        true,
			Err:            rangeutils.ErrRangeMalformed,
		},
		{
			Name:           "Comma",
			InputString:    ",",
			InputSize:      400,
			Expected:       rangeutils.Range{},
			ExpectedAmount: 0,
			WantErr:        true,
			Err:            rangeutils.ErrRangeMalformed,
		},
		{
			Name:           "bytes + Comma",
			InputString:    "bytes=,",
			InputSize:      400,
			Expected:       rangeutils.Range{},
			ExpectedAmount: 0,
			WantErr:        true,
			Err:            rangeutils.ErrRangeUnsatisfiable,
		},
		{
			Name:           "bytes + space",
			InputString:    "bytes= ",
			InputSize:      400,
			Expected:       rangeutils.Range{},
			ExpectedAmount: 0,
			WantErr:        true,
			Err:            rangeutils.ErrRangeUnsatisfiable,
		},
		{
			Name:           "bytes + no range",
			InputString:    "bytes=",
			InputSize:      400,
			Expected:       rangeutils.Range{},
			ExpectedAmount: 0,
			WantErr:        true,
			Err:            rangeutils.ErrRangeUnsatisfiable,
		},
		{
			Name:           "bytes + string crap",
			InputString:    "bytes=some_crappy_text",
			InputSize:      400,
			Expected:       rangeutils.Range{},
			ExpectedAmount: 0,
			WantErr:        true,
			Err:            rangeutils.ErrRangeMalformed,
		},
	} {
		t.Run(test.Name, func(t *testing.T) {
			r, err := rangeutils.ParseRange(test.InputString, test.InputSize)
			if err != nil {
				if !test.WantErr {
					t.Errorf("Unexpected error: %s", err)
				}

				if !errors.Is(err, test.Err) {
					t.Errorf("Expected error: %v, got: %v", test.Err, err)
				}

				return
			}

			if len(r.Ranges) != test.ExpectedAmount {
				t.Errorf("got %d ranges, want %d", len(r.Ranges), test.ExpectedAmount)
			}

			if !reflect.DeepEqual(r, test.Expected) {
				t.Errorf("got %+v, want %+v", r, test.Expected)
			}
		})
	}
}
