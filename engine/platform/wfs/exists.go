package wfs

import "io/fs"

// Exists returns true if it can open name, and false if it can't. Automatically closes the file.
func Exists(fsys fs.FS, name string) bool {
	file, err := fsys.Open(name)
	if file != nil {
		file.Close()
	}
	return err == nil
}
