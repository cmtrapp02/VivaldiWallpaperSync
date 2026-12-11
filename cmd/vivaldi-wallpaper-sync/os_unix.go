//go:build !windows

package main

import (
	"os"
	"path/filepath"
	"syscall"

	"github.com/cmtrapp02/VivaldiWallpaperSync/internal/platform"
)

// attachConsole is only needed on Windows.
func attachConsole() {}

// singleInstance takes an exclusive lock on run.lock in the app folder.
func singleInstance() (release func(), ok bool) {
	dir := platform.AppDir()
	_ = os.MkdirAll(dir, 0o755)
	f, err := os.OpenFile(filepath.Join(dir, "run.lock"), os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return func() {}, true
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		f.Close()
		return nil, false
	}
	return func() { f.Close() }, true
}
