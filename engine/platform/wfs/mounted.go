package wfs

import (
	"errors"
	"io"
	"io/fs"
	"path"
	"sort"
	"strings"
	"time"
)

/*

  owner group others
0	000
1	001	             execute
2	010	      write
3	011	      write  execute
4	100	read
5	101	read         execute
6	110	read  write
7	111	read  write  execute


*/

var ErrMountName = errors.New("mount names must be single path elements")
var ErrIsADir = errors.New("is a directory")

type MountedFS struct {
	m map[string]fs.FS
}

var (
	_ fs.FS         = (*MountedFS)(nil)
	_ fs.ReadDirFS  = (*MountedFS)(nil)
	_ fs.ReadFileFS = (*MountedFS)(nil)
	_ fs.StatFS     = (*MountedFS)(nil)
	_ fs.SubFS      = (*MountedFS)(nil)

	_ CreateFS    = (*MountedFS)(nil)
	_ MkdirFS     = (*MountedFS)(nil)
	_ WriteFileFS = (*MountedFS)(nil)
	_ RemoveFS    = (*MountedFS)(nil)
)

func NewCompositeFS() *MountedFS {
	return &MountedFS{m: make(map[string]fs.FS)}
}

func (m *MountedFS) getStat() *dirFileInfo {
	return &dirFileInfo{
		name: ".",
		mode: fs.ModeDir | 0o555,
	}
}
func (m *MountedFS) getMountDirEntries() ([]fs.DirEntry, error) {
	names := make([]string, 0, len(m.m))
	for name := range m.m {
		names = append(names, name)
	}
	sort.Strings(names)

	entries := make([]fs.DirEntry, len(names))
	for i, name := range names {
		child := m.m[name]
		mode := fs.ModeDir | 0o555
		if _, ok := child.(CreateFS); ok {
			mode |= 0o222
		} else if _, ok := child.(MkdirFS); ok {
			mode |= 0o222
		} else if _, ok := child.(RemoveFS); ok {
			mode |= 0o222
		} else if _, ok := child.(WriteFileFS); ok {
			mode |= 0o222
		}
		entries[i] = &dirDirEntry{
			name: name,
			mode: mode,
		}
	}
	return entries, nil
}
func (m *MountedFS) Mount(name string, fsys fs.FS) error {
	if !fs.ValidPath(name) || strings.Contains(name, "/") || name == "." {
		return &fs.PathError{Op: "mount", Path: name, Err: ErrMountName}
	}
	m.m[name] = fsys
	return nil
}
func (m *MountedFS) FindMount(name string) (fs.FS, string, error) {
	if !fs.ValidPath(name) || name == "." {
		return nil, "", &fs.PathError{Op: "findmount", Path: name, Err: fs.ErrInvalid}
	}

	mount, rest, found := strings.Cut(name, "/")
	child, ok := m.m[mount]
	if !ok {
		return nil, "", &fs.PathError{Op: "findmount", Path: name, Err: fs.ErrNotExist}
	}
	if !found { // open child mount itself
		rest = "."
	} else {
		rest = path.Clean(rest)
	}
	return child, rest, nil
}
func (m *MountedFS) Open(name string) (fs.File, error) {
	if !fs.ValidPath(name) {
		return nil, &fs.PathError{Op: "open", Path: name, Err: fs.ErrInvalid}
	}

	if name == "." {
		entries, err := m.getMountDirEntries()
		if err != nil {
			return nil, err
		}
		return &dirFile{
			info:    m.getStat(),
			entries: entries,
			pos:     0,
		}, nil
	}

	child, rest, err := m.FindMount(name)
	if err != nil {
		return nil, err
	}
	return child.Open(rest)
}

func (m *MountedFS) ReadDir(name string) ([]fs.DirEntry, error) {
	if !fs.ValidPath(name) {
		return nil, &fs.PathError{Op: "readdir", Path: name, Err: fs.ErrInvalid}
	}

	if name == "." {
		return m.getMountDirEntries()
	}

	child, rest, err := m.FindMount(name)
	if err != nil {
		return nil, err
	}
	return fs.ReadDir(child, rest)
}
func (m *MountedFS) ReadFile(name string) ([]byte, error) {
	if !fs.ValidPath(name) {
		return nil, &fs.PathError{Op: "readfile", Path: name, Err: fs.ErrInvalid}
	}

	if name == "." {
		return nil, &fs.PathError{Op: "readfile", Path: name, Err: ErrIsADir}
	}

	child, rest, err := m.FindMount(name)
	if err != nil {
		return nil, err
	}
	return fs.ReadFile(child, rest)
}
func (m *MountedFS) Stat(name string) (fs.FileInfo, error) {
	if !fs.ValidPath(name) {
		return nil, &fs.PathError{Op: "stat", Path: name, Err: fs.ErrInvalid}
	}

	if name == "." {
		return m.getStat(), nil
	}

	child, rest, err := m.FindMount(name)
	if err != nil {
		return nil, err
	}
	return fs.Stat(child, rest)
}
func (m *MountedFS) Sub(name string) (fs.FS, error) {
	if !fs.ValidPath(name) {
		return nil, &fs.PathError{Op: "sub", Path: name, Err: fs.ErrInvalid}
	}

	if name == "." {
		return m, nil
	}

	child, rest, err := m.FindMount(name)
	if err != nil {
		return nil, err
	}
	if len(rest) == 0 {
		return child, nil
	}
	return fs.Sub(child, rest)
}

func (m *MountedFS) Create(name string) (File, error) {
	if !fs.ValidPath(name) {
		return nil, &fs.PathError{Op: "create", Path: name, Err: fs.ErrInvalid}
	}

	child, rest, err := m.FindMount(name)
	if err != nil {
		return nil, err
	}
	return Create(child, rest)
}
func (m *MountedFS) Mkdir(name string) error {
	if !fs.ValidPath(name) {
		return &fs.PathError{Op: "mkdir", Path: name, Err: fs.ErrInvalid}
	}

	child, rest, err := m.FindMount(name)
	if err != nil {
		return err
	}
	return Mkdir(child, rest)
}
func (m *MountedFS) WriteFile(name string, b []byte) error {
	if !fs.ValidPath(name) {
		return &fs.PathError{Op: "writefile", Path: name, Err: fs.ErrInvalid}
	}

	child, rest, err := m.FindMount(name)
	if err != nil {
		return err
	}
	return WriteFile(child, rest, b)
}
func (m *MountedFS) Remove(name string) error {
	if !fs.ValidPath(name) {
		return &fs.PathError{Op: "remove", Path: name, Err: fs.ErrInvalid}
	}

	child, rest, err := m.FindMount(name)
	if err != nil {
		return err
	}
	return Remove(child, rest)
}

type dirFile struct {
	info    fs.FileInfo
	entries []fs.DirEntry
	pos     int
}

var _ fs.ReadDirFile = (*dirFile)(nil)

func (d *dirFile) Stat() (fs.FileInfo, error) { return d.info, nil }
func (d *dirFile) Close() error               { return nil }
func (d *dirFile) Read([]byte) (int, error)   { return 0, ErrIsADir }
func (d *dirFile) ReadDir(n int) ([]fs.DirEntry, error) {
	if d.pos >= len(d.entries) {
		if n > 0 {
			return nil, io.EOF
		}
		return []fs.DirEntry{}, nil
	}
	end := len(d.entries)
	if n > 0 && d.pos+n < end {
		end = d.pos + n
	}
	entries := d.entries[d.pos:end]
	d.pos = end
	return entries, nil
}

type dirFileInfo struct {
	name string
	mode fs.FileMode
}

var _ fs.FileInfo = (*dirFileInfo)(nil)

func (d *dirFileInfo) Name() string       { return d.name }
func (d *dirFileInfo) IsDir() bool        { return true }
func (d *dirFileInfo) ModTime() time.Time { return time.Time{} }
func (d *dirFileInfo) Mode() fs.FileMode  { return d.mode }
func (d *dirFileInfo) Size() int64        { return 0 }
func (d *dirFileInfo) Sys() any           { return nil }

type dirDirEntry struct {
	name string
	mode fs.FileMode
}

var _ fs.DirEntry = (*dirDirEntry)(nil)

func (d *dirDirEntry) Name() string { return d.name }
func (d *dirDirEntry) Info() (fs.FileInfo, error) {
	return &dirFileInfo{name: d.name, mode: d.mode}, nil
}
func (d *dirDirEntry) IsDir() bool       { return true }
func (d *dirDirEntry) Type() fs.FileMode { return d.mode.Type() }
