//go:build !windows

package workspace

import (
	"os"
	"time"
)

// createdTime falls back to the modification time where the platform's
// file info carries no portable creation time.
func createdTime(info os.FileInfo) time.Time {
	if info == nil {
		return time.Time{}
	}
	return info.ModTime()
}
