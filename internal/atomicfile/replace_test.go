package atomicfile

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

type faulty struct {
	*os.File
	op string
}

var fault = errors.New("injected")

func (f faulty) Write(p []byte) (int, error) {
	if f.op == "write" {
		return 0, fault
	}
	return f.File.Write(p)
}
func (f faulty) Sync() error {
	if f.op == "sync" {
		return fault
	}
	return f.File.Sync()
}
func (f faulty) Close() error {
	e := f.File.Close()
	if f.op == "close" {
		return fault
	}
	return e
}
func TestK03Replace(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "record")
	if e := Replace(p, []byte("original")); e != nil {
		t.Fatal(e)
	}
	for _, op := range []string{"write", "sync", "close", "rename", "success"} {
		t.Run(op, func(t *testing.T) {
			e := replace(p, []byte("new"), func(f *os.File) file { return faulty{f, op} }, func(a, b string) error {
				if op == "rename" {
					return fault
				}
				return os.Rename(a, b)
			})
			want := "original"
			if op == "success" {
				want = "new"
				if e != nil {
					t.Fatal(e)
				}
			} else if e != fault {
				t.Fatal(e)
			}
			data, _ := os.ReadFile(p)
			files, _ := os.ReadDir(dir)
			if len(files) != 1 || string(data) != want {
				t.Fatal("data loss")
			}
		})
	}
}
