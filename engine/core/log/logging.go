// Package log contains simple utilities for initializing a slog logger with an output log file, and archiving previous logs.
package log

import (
	"compress/gzip"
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

	dstFile, err := wfs.Create(fsys, dstPath)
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
func ArchivePrevious(fsys fs.FS, logDir, latest string) error {
	latestPath := path.Join(logDir, latest)

	err := wfs.MkdirAll(fsys, logDir)
	if err != nil {
		return err
	}

	// Check if latest exists
	stat, err := fs.Stat(fsys, latestPath)
	if err != nil {
		return nil
	}

	archiveName := path.Join(logDir, fmt.Sprintf("log-%s.log.gz", stat.ModTime().Format("2006-01-02_15-04-05")))
	if err := compressAndRemove(fsys, latestPath, archiveName); err != nil {
		return fmt.Errorf("failed to archive old log: %w", err)
	}

	return nil
}

// NewWriter creates a new file with name, inside of the log directory, and wraps it in a MultiWriter along with Stdout.
func NewWriter(fsys fs.FS, logDir, latest string) (file io.WriteCloser, err error) {
	latestPath := path.Join(logDir, latest)

	err = wfs.MkdirAll(fsys, logDir)
	if err != nil {
		return nil, err
	}

	// No defer file.Close() because this stays open for the entire time the process is running
	file, err = wfs.Create(fsys, latestPath)
	if err != nil {
		return nil, fmt.Errorf("failed to create log file: %w", err)
	}

	if file == nil {
		file = os.Stdout
	} else {
		file = multiWriteCloser{io.MultiWriter(os.Stdout, file)}
	}

	return file, nil
}

// NewLogger archives the previous log file, then it creates a new logger and a latest log file, and returns the logger.
func NewLogger(fsys fs.FS, logDir, latest string) (*slog.Logger, error) {
	err := ArchivePrevious(fsys, logDir, latest)
	if err != nil {
		return nil, err
	}
	stream, err := NewWriter(fsys, logDir, latest)
	if err != nil {
		return nil, err
	}
	return slog.New(slog.NewJSONHandler(stream, nil)), nil
}

type multiWriteCloser struct{ io.Writer }

var _ io.WriteCloser = (*multiWriteCloser)(nil)

func (multiWriteCloser) Close() error { return nil }
