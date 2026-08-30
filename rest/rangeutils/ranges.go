package rangeutils

import (
	"errors"
	"net/textproto"
	"strconv"
	"strings"
)

var (
	ErrRangeMalformed     = errors.New("range: malformed range header string")
	ErrRangeUnsatisfiable = errors.New("range: unsatisfiable range")
)

// Range data
type Range struct {
	Type   string
	Ranges []RangeSet
}

// RangeSet represents a single content range from a request.
type RangeSet struct {
	Start  int64
	Length int64
}

// ParseRange parses a Range header string as per RFC 7233.
// ErrRangeMalformed is returned if range is broken,
// ErrRangeUnsatisfiable is returned if range does not overlap with data
func ParseRange(s string, size int64) (Range, error) {
	if s == "" {
		return Range{}, nil // header is not present
	}
	const b = "bytes="
	if !strings.HasPrefix(s, b) {
		return Range{}, ErrRangeMalformed
	}
	parts := strings.Split(s[len(b):], ",")
	ranges := make([]RangeSet, 0, len(parts))
	noOverlap := false
	for _, ra := range parts {
		ra = textproto.TrimString(ra)
		if ra == "" {
			continue
		}
		start, end, ok := strings.Cut(ra, "-")
		if !ok {
			return Range{}, ErrRangeMalformed
		}
		start, end = textproto.TrimString(start), textproto.TrimString(end)
		var r RangeSet
		if start == "" {
			// If no start is specified, the end specifies the
			// range start relative to the end of the file,
			// and we are dealing with <suffix-length>
			// which has to be a non-negative integer as per
			// RFC 7233 Section 2.1 "Byte-Ranges".
			if end == "" || end[0] == '-' {
				return Range{}, ErrRangeMalformed
			}
			i, err := strconv.ParseInt(end, 10, 64)
			if i < 0 || err != nil {
				return Range{}, ErrRangeMalformed
			}
			if i > size {
				i = size
			}
			r.Start = size - i
			r.Length = size - r.Start
		} else {
			i, err := strconv.ParseInt(start, 10, 64)
			if err != nil || i < 0 {
				return Range{}, ErrRangeMalformed
			}
			if i >= size {
				// If the range begins after the size of the content,
				// then it does not overlap.
				noOverlap = true

				continue
			}
			r.Start = i
			if end == "" {
				// If no end is specified, the range extends to the end of the file.
				r.Length = size - r.Start
			} else {
				i, err := strconv.ParseInt(end, 10, 64)
				if err != nil || r.Start > i {
					return Range{}, ErrRangeMalformed
				}
				if i >= size {
					i = size - 1
				}
				r.Length = i - r.Start + 1
			}
		}
		ranges = append(ranges, r)
	}
	if noOverlap && len(ranges) == 0 {
		// The specified ranges did not overlap with the content.
		return Range{}, ErrRangeUnsatisfiable
	}

	if len(ranges) == 0 {
		return Range{}, ErrRangeUnsatisfiable
	}

	return Range{
		Type:   "bytes",
		Ranges: ranges,
	}, nil
}
