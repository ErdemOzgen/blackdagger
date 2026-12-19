//go:build darwin || linux

package management

import (
	"os"
	"syscall"
)

func Lock(f *os.File) error   { return syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB) }
func Browser(url string) bool { return false }
