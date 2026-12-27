package wfs

import (
	"io"
	"io/fs"
)

// File is an extension of fs.File with an io.Writer interface.
type File interface {
	fs.File
	io.Writer
}