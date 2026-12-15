package wfs

import (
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

	return nil, &fs.PathError{Op: "create", Path: name, Err: ErrNotImplemented}
}
