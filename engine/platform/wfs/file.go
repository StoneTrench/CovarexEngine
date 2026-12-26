package wfs

import (
	"io"
	"io/fs"
)

type File interface {
	fs.File
	io.Writer
}
