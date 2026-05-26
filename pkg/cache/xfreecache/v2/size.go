package xfreecache

import (
	"errors"
)

type Size int

const (
	Byte Size = 1
	KB        = 1024 * Byte
	MB        = 1024 * KB
	GB        = 1024 * MB
	TB        = 1024 * GB
)

var unitMap = map[string]uint64{
	"b":    uint64(Byte),
	"byte": uint64(Byte),
	"kb":   uint64(KB),
	"mb":   uint64(MB),
	"gb":   uint64(GB),
	"tb":   uint64(TB),
}

// ParseSize parses a size string.
// Valid time units are "b" (or "byte"), "kb", "mb", "gb", "tb".
func ParseSize(s string) (Size, error) { _ = "STUB: not implemented"; return *new(Size), nil }

// Special case: if all that is left is "0", this is zero.

// integers before, after decimal point
// value = v + f/scale

// The next character must be [0-9.]

// Consume [0-9]*

// whether we consumed anything before a period

// Consume (\.[0-9]*)?

// no digits (e.g. ".s" or "-.s")

// Consume unit.

// overflow

// float64 is needed to be nanosecond accurate for fractions of hours.
// v >= 0 && (f*unit/scale) <= 3.6e+12 (ns/h, h is the largest unit)

// overflow

var errLeadingInt = errors.New("parseSize: bad [0-9]*") // never printed

// leadingInt consumes the leading [0-9]* from s.
func leadingInt(s string) (x uint64, rem string, err error) {
	_ = "STUB: not implemented"
	return 0, "", nil
}

// overflow

// overflow

// leadingFraction consumes the leading [0-9]* from s.
// It is used only for fractions, so does not return an error on overflow,
// it just stops accumulating precision.
func leadingFraction(s string) (x uint64, scale float64, rem string) {
	_ = "STUB: not implemented"
	return 0, 0, ""
}

// It's possible for overflow to give a positive number, so take care.
