package validation

import (
	"regexp"
)

const (
	Replacement = "//$0"
)

var (
	EnumErrorRE    = regexp.MustCompile(`(?m)^[\s]*err = goa.MergeErrors\(err, goa.InvalidEnumValueError.*$`)
	LengthErrorRE  = regexp.MustCompile(`(?m)^[\s]*err = goa.MergeErrors\(err, goa.InvalidLengthError.*$`)
	FormatErrorRE  = regexp.MustCompile(`(?m)^[\s]*err = goa.MergeErrors\(err, goa.ValidateFormat.*$`)
	PatternErrorRE = regexp.MustCompile(`(?m)^[\s]*err = goa.MergeErrors\(err, goa.ValidatePattern.*$`)
	RangeErrorRE   = regexp.MustCompile(`(?m)^[\s]*err = goa.MergeErrors\(err, goa.InvalidRangeError.*$`)
)

func replaceValidation(str string) string {
	res := EnumErrorRE.ReplaceAllString(str, Replacement)

	res = LengthErrorRE.ReplaceAllString(res, Replacement)

	res = FormatErrorRE.ReplaceAllString(res, Replacement)

	res = PatternErrorRE.ReplaceAllString(res, Replacement)

	res = RangeErrorRE.ReplaceAllString(res, Replacement)

	return res
}
