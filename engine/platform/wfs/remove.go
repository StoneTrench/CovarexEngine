package wfs

import (
	"errors"
	"io/fs"
)

type RemoveFS interface {
	fs.FS
	Remove(name string) error
}

func Remove(fsys fs.FS, name string) error {
	if fsys, ok := fsys.(RemoveFS); ok {
		return fsys.Remove(name)
	}

	return &fs.PathError{Op: "remove", Path: name, Err: errors.ErrUnsupported}
}
