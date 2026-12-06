package connection

import (
	"os"
	"path/filepath"

	"golang.org/x/sys/windows"

	"github.com/hondarer/agent-lounge-mcp/internal/ownerdir"
)

// defaultDir is %LOCALAPPDATA%\agent-lounge-mcp\connections.
func defaultDir() (string, error) {
	base := os.Getenv("LOCALAPPDATA")
	if base == "" {
		var err error
		if base, err = os.UserCacheDir(); err != nil {
			return "", err
		}
	}
	dir := filepath.Join(base, "agent-lounge-mcp", "connections")
	return dir, ownerdir.Ensure(dir)
}

// tryLock takes an exclusive lock of the first byte of f without waiting. Closing f releases it.
func tryLock(f *os.File) error {
	return windows.LockFileEx(windows.Handle(f.Fd()), windows.LOCKFILE_EXCLUSIVE_LOCK|windows.LOCKFILE_FAIL_IMMEDIATELY, 0, 1, 0, new(windows.Overlapped))
}
