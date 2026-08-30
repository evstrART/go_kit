package validation_test

import (
	"regexp"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/evstrART/go_kit/goa/dsl/plugins/validation"
)

func TestRegexps(t *testing.T) {
	tt := []struct {
		source   string
		expected string
		re       *regexp.Regexp
	}{
		{
			source: ` 
		if !(*body.password == "123") {
			err = goa.MergeErrors(err, goa.InvalidEnumValueError("body.password", *body.Password, []any{"123"})) 
		}
`,
			expected: ` 
		if !(*body.password == "123") {
//			err = goa.MergeErrors(err, goa.InvalidEnumValueError("body.password", *body.Password, []any{"123"})) 
		}
`,
			re: validation.EnumErrorRE,
		},
		{
			//nolint:revive // special string literal
			source: ` 
	if body.Password != nil {
		if utf8.RuneCountInString(*body.Password) < 9 {
			err = goa.MergeErrors(err, goa.InvalidLengthError("body.password", *body.Password, utf8.RuneCountInString(*body.Password), 9, true))
		}
	}
`,
			//nolint:revive // special string literal
			expected: ` 
	if body.Password != nil {
		if utf8.RuneCountInString(*body.Password) < 9 {
//			err = goa.MergeErrors(err, goa.InvalidLengthError("body.password", *body.Password, utf8.RuneCountInString(*body.Password), 9, true))
		}
	}
`,
			re: validation.LengthErrorRE,
		},
		{
			source: ` 
	if body.IP != nil {
		err = goa.MergeErrors(err, goa.ValidateFormat("body.ip", *body.IP, goa.FormatIP))
	}
`,
			expected: ` 
	if body.IP != nil {
//		err = goa.MergeErrors(err, goa.ValidateFormat("body.ip", *body.IP, goa.FormatIP))
	}
`,
			re: validation.FormatErrorRE,
		},
		{
			source: ` 
	if body.IP != nil {
		err = goa.MergeErrors(err, goa.ValidatePattern("body.ip", *body.IP, "123+"))
	}
`,
			expected: ` 
	if body.IP != nil {
//		err = goa.MergeErrors(err, goa.ValidatePattern("body.ip", *body.IP, "123+"))
	}
`,
			re: validation.PatternErrorRE,
		},
		{
			source: ` 
	if body.Num3 != nil {
		if *body.Num3 < 11 {
			err = goa.MergeErrors(err, goa.InvalidRangeError("body.num3", *body.Num3, 11, true))
		}
	}
`,
			expected: ` 
	if body.Num3 != nil {
		if *body.Num3 < 11 {
//			err = goa.MergeErrors(err, goa.InvalidRangeError("body.num3", *body.Num3, 11, true))
		}
	}
`,
			re: validation.RangeErrorRE,
		},
	}

	for _, test := range tt {
		res := test.re.ReplaceAllString(test.source, validation.Replacement)
		require.Equal(t, test.expected, res)
	}
}
