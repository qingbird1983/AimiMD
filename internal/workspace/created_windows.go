//go:build windows

package workspace

import (
	"os"
	"syscall"
	"time"
)

// createdTime reads a file's creation time from Windows' own file data,
// falling back to its modification time when the filesystem has none.
func createdTime(info os.FileInfo) time.Time {
	if info == nil {
		return time.Time{}
	}
	if data, ok := info.Sys().(*syscall.Win32FileAttributeData); ok {
		return time.Unix(0, data.CreationTime.Nanoseconds())
	}
	return info.ModTime()
}
