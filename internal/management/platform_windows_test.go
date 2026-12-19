package management

import (
	"os"
	"path/filepath"
	"testing"
)

func TestWindowsW02(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "Données Démo")
	must(t, os.Mkdir(dir, 0700) == nil)
	_, e := Open(dir)
	must(t, e == nil)
	for _, name := range []string{"CON", "NUL.yaml", "COM1", "aux.txt", "C:\\outside.yaml"} {
		must(t, ValidateFile(dir, name).Code == "IMPORT")
	}
	files, e := os.ReadDir(dir)
	must(t, e == nil && len(files) == 1 && files[0].Name() == "workspace.json")
	file := filepath.Join(dir, "instance.lock")
	a, e := os.Create(file)
	must(t, e == nil)
	defer a.Close()
	b, e := os.OpenFile(file, os.O_RDWR, 0600)
	must(t, e == nil)
	defer b.Close()
	must(t, Lock(a) == nil && Lock(b) != nil)
}
