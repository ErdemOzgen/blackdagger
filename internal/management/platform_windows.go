package management

import (
	"golang.org/x/sys/windows"
	"os"
)

func Lock(f *os.File) error {
	return windows.LockFileEx(windows.Handle(f.Fd()), windows.LOCKFILE_EXCLUSIVE_LOCK|windows.LOCKFILE_FAIL_IMMEDIATELY, 0, 1, 0, &windows.Overlapped{})
}
func Browser(url string) bool {
	u, e := windows.UTF16PtrFromString(url)
	if e != nil {
		return false
	}
	return windows.ShellExecute(0, nil, u, nil, nil, windows.SW_SHOWNORMAL) == nil
}
