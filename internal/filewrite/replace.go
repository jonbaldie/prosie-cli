// Package filewrite provides safe replacement of saved files.
package filewrite

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
)

// Replace preserves regular file modes and rejects symbolic link destinations.
func Replace(path string, data []byte, mode fs.FileMode) error {
	if path == "/dev/stdout" {
		return os.WriteFile(path, data, mode)
	}
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return replaceRegular(path, data, mode)
	}
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("export destination must be a regular file: %s", path)
	}
	return replaceRegular(path, data, info.Mode().Perm())
}

func replaceRegular(path string, data []byte, mode fs.FileMode) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+".tmp-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	writeErr := tmp.Chmod(mode)
	if writeErr == nil {
		writeErr = writeAndSync(tmp, data)
	}
	closeErr := tmp.Close()
	if err := errors.Join(writeErr, closeErr); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}

func writeAndSync(file *os.File, data []byte) error {
	n, err := file.Write(data)
	if err != nil {
		return err
	}
	if n != len(data) {
		return io.ErrShortWrite
	}
	return file.Sync()
}
