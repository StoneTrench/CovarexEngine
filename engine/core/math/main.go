// Package math has very specific math functions that the standard library is missing.
package math

// Number is an interface combining every number primitive.
type Number interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~uintptr |
		~float32 | ~float64
}

// Abs returns the abolute value of the given number.
func Abs[T Number](x T) T {
	if x < 0 {
		return -x
	}
	return x
}

// NearestPowerOfTwo32 computes the next highest power of 2 for a 32-bit unsigned integer.
//
// [https://graphics.stanford.edu/~seander/bithacks.html#RoundUpPowerOf2]
func NearestPowerOfTwo32(x uint32) uint32 {
	x--
	x |= x >> 1
	x |= x >> 2
	x |= x >> 4
	x |= x >> 8
	x |= x >> 16
	x++
	return x
}
