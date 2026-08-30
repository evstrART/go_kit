package ptr

import (
	"time"

	"github.com/google/uuid"
)

func Of[T any](v T) *T {
	return &v
}

func UUID(v uuid.UUID) *uuid.UUID {
	return &v
}

func Int(v int) *int {
	return &v
}

func Int8(v int8) *int8 {
	return &v
}

func Int16(v int16) *int16 {
	return &v
}

func Int32(v int32) *int32 {
	return &v
}

func Int64(v int64) *int64 {
	return &v
}

func UInt(v uint) *uint {
	return &v
}

func UInt8(v uint8) *uint8 {
	return &v
}

func UInt16(v uint16) *uint16 {
	return &v
}

func UInt32(v uint32) *uint32 {
	return &v
}

func UInt64(v uint64) *uint64 {
	return &v
}

func Byte(v byte) *byte {
	return &v
}

func Rune(v rune) *rune {
	return &v
}

func Bool(v bool) *bool {
	return &v
}

func String(v string) *string {
	return &v
}

func Float32(v float32) *float32 {
	return &v
}

func Float64(v float64) *float64 {
	return &v
}

func Complex64(v complex64) *complex64 {
	return &v
}

func Complex128(v complex128) *complex128 {
	return &v
}

func Duration(v time.Duration) *time.Duration {
	return &v
}

func Time(v time.Time) *time.Time {
	return &v
}
