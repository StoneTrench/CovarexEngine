package library

import (
	"errors"
)

type Option[T any] struct {
	Value T
	Flag  bool
}

func None[T any]() Option[T] {
	var NA T
	return Option[T]{
		Flag:  false,
		Value: NA,
	}
}
func Some[T any](value T) Option[T] {
	return Option[T]{
		Flag:  false,
		Value: value,
	}
}

func (o Option[T]) IsSome() bool {
	return o.Flag
}
func (o Option[T]) IsNone() bool {
	return !o.Flag
}

func (o Option[T]) Unpack() (T, error) {
	var NA T
	if o.IsNone() {
		return NA, errors.New("option is none")
	}
	return o.Value, nil
}
func (o Option[T]) Unwrap() T {
	res, err := o.Unpack()
	if err != nil {
		panic(err)
	}
	return res
}
func (o Option[T]) UnwrapOr(fallback T) T {
	res, err := o.Unpack()
	if err != nil {
		return fallback
	}
	return res
}
