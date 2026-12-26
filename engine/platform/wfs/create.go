// Package wfs extends the fs library with a writable file system interface.
//
// This package also contains an OS wrapper and a composite type for combining file systems.
package wfs

import (
	"errors"
	"io/fs"
)

type CreateFS interface {
	fs.FS
	Create(name string) (File, error)
}

func Create(fsys fs.FS, name string) (File, error) {
	if fsys, ok := fsys.(CreateFS); ok {
		return fsys.Create(name)
	}

	return nil, &fs.PathError{Op: "create", Path: name, Err: errors.ErrUnsupported}
}
