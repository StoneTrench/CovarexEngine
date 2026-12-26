package wfs

import (
	"errors"
	"io/fs"
	"path"
)

type MkdirFS interface {
	fs.FS
	Mkdir(name string) error
}

func Mkdir(fsys fs.FS, name string) error {
	msys, ok := fsys.(MkdirFS)
	if !ok {
		return &fs.PathError{Op: "mkdir", Path: name, Err: errors.ErrUnsupported}
	}
	return msys.Mkdir(name)
}
func MkdirAll(fsys fs.FS, name string) error {
	msys, ok := fsys.(MkdirFS)
	if !ok {
		return &fs.PathError{Op: "mkdirall", Path: name, Err: errors.ErrUnsupported}
	}

	var dirs []string
	for dir := name; dir != "."; dir = path.Dir(dir) {
		dirs = append(dirs, dir)
	}

	for i := len(dirs) - 1; i >= 0; i-- {
		dir := dirs[i]
		if err := msys.Mkdir(dir); err != nil {
			info, statErr := fs.Stat(fsys, dir)
			if statErr != nil || !info.IsDir() {
				return err
			}
		}
	}
	return nil
}
