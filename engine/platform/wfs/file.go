package wfs

import (
	"errors"
	"io"
	"io/fs"
)

var ErrNotImplemented = errors.New("not implemented")

type File interface {
	fs.File
	io.Writer
}