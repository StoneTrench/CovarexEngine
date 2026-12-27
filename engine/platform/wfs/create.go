// Package wfs extends the fs library with a writable file system interface.
//
// This package also contains an OS wrapper and a composite type for combining file systems.
package wfs

import (
	"errors"
	"fmt"
	"io/fs"
	"path"
)

type CreateFS interface {
	fs.FS
	Create(name string) (File, error)
}

// Create tries to call Create on the given fs, and returns ErrUnsupported if it cannot find the method.
func Create(fsys fs.FS, name string) (File, error) {
	msys, ok := fsys.(CreateFS)
	if !ok {
		return nil, &fs.PathError{Op: "create", Path: name, Err: errors.ErrUnsupported}
	}

	return msys.Create(name)
}

// CreateUnique tries to call Create on the given fs, and returns ErrUnsupported if it cannot find the method.
//
// If a file with that name already exists, this function appends an index to the end of the filename, and increments it until it can create the file.
func CreateUnique(fsys fs.FS, name string) (File, error) {
	msys, ok := fsys.(CreateFS)
	if !ok {
		return nil, &fs.PathError{Op: "createunique", Path: name, Err: errors.ErrUnsupported}
	}

	if Exists(fsys, name) {
		dir, file := path.Split(name)
		ext := path.Ext(file)
		if len(ext) > 0 {
			file = file[:(len(file) - len(ext))]
		}
		n := 0
		for {
			n++
			name = path.Join(dir, fmt.Sprintf("%s(%d)%s", file, n, ext))
			if !Exists(fsys, name) {
				break
			}
		}
	}
	return msys.Create(name)
}
