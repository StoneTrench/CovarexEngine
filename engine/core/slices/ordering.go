// Package slices contains utilities for manipulating slices that is missing from the standard library.
package slices

// ApplyOrdering is a sorting utility that reorders an array in place using the given ordering.
//  ordering := old index -> new index
func ApplyOrdering[T any](s []T, ordering []int) {
	result := make([]T, len(ordering))
	for old, idx := range ordering {
		result[old] = s[idx]
	}
	copy(s, result)
}
