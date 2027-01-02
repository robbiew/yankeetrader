package store

import (
	"errors"
	"os"
	"time"

	"golang.org/x/sys/windows"
)

func lock(f *os.File) error {
	return windows.LockFileEx(windows.Handle(f.Fd()), windows.LOCKFILE_EXCLUSIVE_LOCK, 0, 1, 0, &windows.Overlapped{})
}
func unlock(f *os.File) {
	_ = windows.UnlockFileEx(windows.Handle(f.Fd()), 0, 1, 0, &windows.Overlapped{})
}
func syncDir(string) error { return nil }

// A backup, indexer or virus scanner that has world.json open makes Windows
// refuse the replacement. Such readers are brief, so wait this long for them.
var replaceWait = 2 * time.Second

// Both names are in the same directory. Request write-through replacement
// without a delete window or a cross-volume copy fallback. The caller holds the
// store lock, so nothing else can save while this retries.
func replaceWorld(source, target string) error {
	from, err := windows.UTF16PtrFromString(source)
	if err != nil {
		return err
	}
	to, err := windows.UTF16PtrFromString(target)
	if err != nil {
		return err
	}
	deadline := time.Now().Add(replaceWait)
	for delay := 5 * time.Millisecond; ; delay = min(2*delay, 100*time.Millisecond) {
		err = windows.MoveFileEx(from, to, windows.MOVEFILE_REPLACE_EXISTING|windows.MOVEFILE_WRITE_THROUGH)
		if err == nil {
			return nil
		}
		busy := errors.Is(err, windows.ERROR_ACCESS_DENIED) || errors.Is(err, windows.ERROR_SHARING_VIOLATION)
		if !busy || !time.Now().Before(deadline) {
			return &os.LinkError{Op: "replace world", Old: source, New: target, Err: err}
		}
		time.Sleep(delay)
	}
}
