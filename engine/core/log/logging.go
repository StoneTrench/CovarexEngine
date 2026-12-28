// Package log contains simple utilities for initializing a slog logger with an output log file, and archiving previous logs.
package log

import (
	"compress/gzip"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"os"
	"path"

	"github.com/StoneTrench/CovarexEngine/engine/platform/wfs"
)

func compressAndRemove(fsys fs.FS, srcPath, dstPath string) error {
	srcFile, err := fsys.Open(srcPath)
	if err != nil {
		return fmt.Errorf("failed to open old file: %w", err)
	}
	defer srcFile.Close()

	dstFile, err := wfs.CreateUnique(fsys, dstPath)
	if err != nil {
		return fmt.Errorf("failed to create new file: %w", err)
	}
	defer dstFile.Close()

	gw := gzip.NewWriter(dstFile)
	if _, err := io.Copy(gw, srcFile); err != nil {
		return fmt.Errorf("failed to compress old file: %w", err)
	}
	defer gw.Close()
	srcFile.Close()

	if err := wfs.Remove(fsys, srcPath); err != nil {
		return fmt.Errorf("failed to remove old file: %w", err)
	}

	return nil
}

// ArchivePrevious archives the previous latest log file with gzip. The archive name contains a timestamp of when it was last modified.
//
// If there is no previous log file, returns nil.
func ArchivePrevious(fsys fs.FS, name string) error {
	dir := path.Dir(name)
	err := wfs.MkdirAll(fsys, dir)
	if err != nil {
		return err
	}

	// Check if latest exists
	stat, err := fs.Stat(fsys, name)
	if err != nil {
		return nil
	}

	archiveName := path.Join(dir, fmt.Sprintf("log-%s.log.gz", stat.ModTime().Format(wfs.StampFileTime)))
	if err := compressAndRemove(fsys, name, archiveName); err != nil {
		return fmt.Errorf("failed to archive old log: %w", err)
	}

	return nil
}

// NewWriter creates a new file with name, inside of the log directory, and wraps it in a MultiWriter along with Stdout.
func NewWriter(fsys fs.FS, name string) (file io.WriteCloser, err error) {
	dir := path.Dir(name)
	err = wfs.MkdirAll(fsys, dir)
	if err != nil {
		return nil, err
	}

	// No defer file.Close() because this stays open for the entire time the process is running
	file, err = wfs.Create(fsys, name)
	if err != nil {
		return nil, fmt.Errorf("failed to create log file: %w", err)
	}

	if file == nil {
		file = os.Stdout
	} else {
		file = &multiWriteCloser{writers: []io.Writer{os.Stdout, file}}
	}

	return file, nil
}

// NewLogger archives the previous log file, then it creates a new logger and a latest log file, and returns the logger.
func NewLogger(fsys fs.FS, name string) (*slog.Logger, error) {
	err := ArchivePrevious(fsys, name)
	if err != nil {
		return nil, err
	}
	stream, err := NewWriter(fsys, name)
	if err != nil {
		return nil, err
	}
	return slog.New(NewBracketHandler(stream)), nil
}

type multiWriteCloser struct {
	writers []io.Writer
}

var _ io.WriteCloser = (*multiWriteCloser)(nil)

func (m *multiWriteCloser) Write(b []byte) (int, error) {
	for _, w := range m.writers {
		n, err := w.Write(b)
		if err != nil {
			return n, err
		}
		if n != len(b) {
			return n, io.ErrShortWrite
		}
	}
	return len(b), nil
}
func (m *multiWriteCloser) Close() error {
	err_list := []error{}
	for _, w := range m.writers {
		if c, ok := w.(io.WriteCloser); ok {
			err := c.Close()
			if err != nil {
				err_list = append(err_list, err)
			}
		}
	}
	return errors.Join(err_list...)
}
