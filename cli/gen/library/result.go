// Package library contains the special types, used by the binding to represent sum types.
package library

import "fmt"

type Result[S, F any] struct {
	Value any
	Flag  bool
}

func Ok[S any, F any](value S) Result[S, F] {
	return Result[S, F]{
		Flag:  true,
		Value: value,
	}
}
func Err[S any, F any](value F) Result[S, F] {
	return Result[S, F]{
		Flag:  false,
		Value: value,
	}
}

func (r Result[S, F]) IsOk() bool {
	return r.Flag
}
func (r Result[S, F]) IsErr() bool {
	return !r.Flag
}

func (r Result[S, F]) Unpack() (S, error) {
	var NA S
	if r.IsErr() {
		return NA, fmt.Errorf("%v", r.Value)
	}
	return r.Value.(S), nil
}
func (r Result[S, F]) Unwrap() S {
	res, err := r.Unpack()
	if err != nil {
		panic(err)
	}
	return res
}
func (r Result[S, F]) UnwrapOr(fallback S) S {
	if r.IsErr() {
		return fallback
	}
	return r.Value.(S)
}
