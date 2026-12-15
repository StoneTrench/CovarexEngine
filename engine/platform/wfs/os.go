package wfs

import (
	"errors"
	"io/fs"
	"os"
	"path"
	"path/filepath"
)

var ErrNotRoot = errors.New("only the root can close the filesystem")

type OSFS struct {
	root   *os.Root
	prefix string
}

var (
	_ fs.FS         = (*OSFS)(nil)
	_ fs.ReadDirFS  = (*OSFS)(nil)
	_ fs.ReadFileFS = (*OSFS)(nil)
	_ fs.StatFS     = (*OSFS)(nil)
	_ fs.SubFS      = (*OSFS)(nil)

	_ CreateFS    = (*OSFS)(nil)
	_ MkdirFS     = (*OSFS)(nil)
	_ WriteFileFS = (*OSFS)(nil)
	_ RemoveFS    = (*OSFS)(nil)
)

func NewOSFS(root string) (*OSFS, error) {
	p, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	r, err := os.OpenRoot(p)
	if err != nil {
		return nil, err
	}

	return &OSFS{
		root: r,
	}, nil
}
func (o *OSFS) Close() error {
	if o.prefix != "" {
		return ErrNotRoot
	}
	return o.root.Close()
}

func (o *OSFS) path(name string) string {
	if o.prefix == "" {
		return name
	}
	if name == "." {
		return o.prefix
	}
	return path.Join(o.prefix, name)
}

func (o *OSFS) Open(name string) (fs.File, error) {
	if !fs.ValidPath(name) {
		return nil, &fs.PathError{Op: "open", Path: name, Err: fs.ErrInvalid}
	}
	return o.root.Open(o.path(name))
}

func (o *OSFS) ReadDir(name string) ([]fs.DirEntry, error) {
	if !fs.ValidPath(name) {
		return nil, &fs.PathError{Op: "readdir", Path: name, Err: fs.ErrInvalid}
	}
	return fs.ReadDir(o.root.FS(), o.path(name))
}
func (o *OSFS) ReadFile(name string) ([]byte, error) {
	if !fs.ValidPath(name) {
		return nil, &fs.PathError{Op: "readfile", Path: name, Err: fs.ErrInvalid}
	}
	return o.root.ReadFile(o.path(name))
}
func (o *OSFS) Stat(name string) (fs.FileInfo, error) {
	if !fs.ValidPath(name) {
		return nil, &fs.PathError{Op: "stat", Path: name, Err: fs.ErrInvalid}
	}
	return o.root.Stat(o.path(name))
}
func (o *OSFS) Sub(name string) (fs.FS, error) {
	return o.SubOS(name)
}
func (o *OSFS) SubOS(name string) (*OSFS, error) {
	if !fs.ValidPath(name) {
		return nil, &fs.PathError{Op: "sub", Path: name, Err: fs.ErrInvalid}
	}

	if name == "." {
		return o, nil
	}

	prefix := name
	if o.prefix != "" {
		prefix = path.Join(o.prefix, prefix)
	}

	return &OSFS{root: o.root, prefix: prefix}, nil
}

func (o *OSFS) Create(name string) (File, error) {
	if !fs.ValidPath(name) {
		return nil, &fs.PathError{Op: "create", Path: name, Err: fs.ErrInvalid}
	}
	return o.root.Create(o.path(name))
}
func (o *OSFS) Mkdir(name string) error {
	if !fs.ValidPath(name) {
		return &fs.PathError{Op: "mkdir", Path: name, Err: fs.ErrInvalid}
	}
	return o.root.Mkdir(o.path(name), 0755)
}
func (o *OSFS) WriteFile(name string, b []byte) error {
	if !fs.ValidPath(name) {
		return &fs.PathError{Op: "writefile", Path: name, Err: fs.ErrInvalid}
	}
	return o.root.WriteFile(o.path(name), b, 0o644)
}
func (o *OSFS) Remove(name string) error {
	if !fs.ValidPath(name) {
		return &fs.PathError{Op: "remove", Path: name, Err: fs.ErrInvalid}
	}
	return o.root.Remove(o.path(name))
}
