package wfs

import (
	"errors"
	"io/fs"
)

type WriteFileFS interface {
	fs.FS
	WriteFile(name string, b []byte) error
}

func WriteFile(fsys fs.FS, name string, b []byte) error {
	if fsys, ok := fsys.(WriteFileFS); ok {
		return fsys.WriteFile(name, b)
	}

	return &fs.PathError{Op: "writefile", Path: name, Err: errors.ErrUnsupported}
}
