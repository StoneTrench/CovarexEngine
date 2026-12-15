package log

import (
	"compress/gzip"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"os"
	"path"
	"time"

	"github.com/StoneTrench/CovarexEngine/engine/platform/wfs"
)

// Helper function for log file management.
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

// ArchivePrevious compresses the old log file (name), deletes it, and creates an archived log file.
func ArchivePrevious(fsys fs.FS, logDir, name string) error {
	latestPath := path.Join(logDir, name)

	err := wfs.MkdirAll(fsys, logDir)
	if err != nil {
		return err
	}

	// Check if latest exists, if yes move it
	if _, err := fs.Stat(fsys, latestPath); err == nil {
		archiveName := path.Join(logDir, fmt.Sprintf("log-%s.log.gz", time.Now().Format("2006-01-02_15-04-05")))

		if err := compressAndRemove(fsys, latestPath, archiveName); err != nil {
			return fmt.Errorf("failed to archive old log: %w", err)
		}
	}

	return nil
}

// CreateWriter creates a new file with name, inside of logDir, and wraps it in a MultiWriter along with Stdout.
func CreateWriter(fsys fs.FS, logDir, name string) (file io.WriteCloser, err error) {
	latestPath := path.Join(logDir, name)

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

// InitDefault calls ArchivePrevious, then CreateWriter, after which it creates a new BracketHandler and sets it as the default slog logger.
func InitDefault(fsys fs.FS, logDir, name string) error {
	err := ArchivePrevious(fsys, logDir, name)
	if err != nil {
		return err
	}
	stream, err := CreateWriter(fsys, logDir, name)
	if err != nil {
		return err
	}
	h := NewBracketHandler(stream)
	slog.SetDefault(slog.New(h))

	return nil
}

type multiWriteCloser struct{ io.Writer }

var _ io.WriteCloser = (*multiWriteCloser)(nil)

func (multiWriteCloser) Close() error { return nil }
