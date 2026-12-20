// Package atomicfile stages replacements on the destination filesystem.
package atomicfile

import (
	"io"
	"os"
	"path/filepath"
)

func Replace(path string, data []byte) error {
	return replace(path, data, func(f *os.File) file { return f }, os.Rename)
}

type file interface {
	io.WriteCloser
	Sync() error
}

func replace(path string, data []byte, wrap func(*os.File) file, rename func(string, string) error) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".stage-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	f := wrap(tmp)
	n, err := f.Write(data)
	if err == nil && n != len(data) {
		err = io.ErrShortWrite
	}
	if err == nil {
		err = f.Sync()
	}
	if e := f.Close(); err == nil {
		err = e
	}
	if err != nil {
		return err
	}
	return rename(tmp.Name(), path)
}
