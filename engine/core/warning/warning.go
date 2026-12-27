// Package warning defines a specialized error type, for non-fatal problems.
package warning

import "errors"

// warn implements error.
type warn struct {
	Err error
}

func (w *warn) Error() string {
	return w.Err.Error()
}
func (w *warn) Unwrap() error {
	return w.Err
}

// New returns a new warning, with the given message.
func New(msg string) error {
	return Wrap(errors.New(msg))
}

// Wrap returns a warning wrapping the input error. If the error is nil, this function returns nil.
func Wrap(err error) error {
	if err == nil {
		return nil
	}
	return &warn{Err: err}
}

// Is returns true if the given error is a warning.
//
// It doesn't unwrap the error, just checks the given one.
func Is(err error) bool {
	_, ok := err.(*warn)
	return ok
}
