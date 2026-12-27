package wfs

import (
	"errors"
	"io/fs"
	"path"
	"slices"
)

type MkdirFS interface {
	fs.FS
	Mkdir(name string) error
}

// Mkdir tries to call Mkdir on the given fs, and returns ErrUnsupported if it cannot find the method.
func Mkdir(fsys fs.FS, name string) error {
	msys, ok := fsys.(MkdirFS)
	if !ok {
		return &fs.PathError{Op: "mkdir", Path: name, Err: errors.ErrUnsupported}
	}
	return msys.Mkdir(name)
}

// MkdirAll incrementally creates the directories that do not exist inside name.
//
// If the directory already exists, returns nil. If mkdir fails to create a directory, returns an error.
func MkdirAll(fsys fs.FS, name string) error {
	msys, ok := fsys.(MkdirFS)
	if !ok {
		return &fs.PathError{Op: "mkdirall", Path: name, Err: errors.ErrUnsupported}
	}

	var dirs []string
	for dir := name; dir != "."; dir = path.Dir(dir) {
		dirs = append(dirs, dir)
	}

	for _, dir := range slices.Backward(dirs) {
		if err := msys.Mkdir(dir); err != nil {
			info, statErr := fs.Stat(fsys, dir)
			if statErr != nil || !info.IsDir() {
				return err
			}
		}
	}
	return nil
}
