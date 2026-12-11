//go:build windows

package main

import (
	"os"

	"golang.org/x/sys/windows"
)

var procAttachConsole = windows.NewLazySystemDLL("kernel32.dll").NewProc("AttachConsole")

// attachConsole lets the GUI-subsystem exe (built so it never opens a window)
// print to the terminal it was started from.
func attachConsole() {
	const attachParentProcess = ^uintptr(0) // (DWORD)-1
	if r, _, _ := procAttachConsole.Call(attachParentProcess); r == 0 {
		return
	}
	if f, err := os.OpenFile("CONOUT$", os.O_WRONLY, 0); err == nil {
		os.Stdout, os.Stderr = f, f
	}
}

// singleInstance takes a per-user named mutex. ok is false if another copy holds it.
func singleInstance() (release func(), ok bool) {
	name, _ := windows.UTF16PtrFromString(`Local\VivaldiWallpaperSync`)
	h, err := windows.CreateMutex(nil, false, name)
	if err != nil {
		if h != 0 {
			windows.CloseHandle(h)
		}
		return nil, false
	}
	return func() { windows.CloseHandle(h) }, true
}
