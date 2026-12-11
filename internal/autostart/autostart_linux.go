//go:build linux

// Package autostart registers the app to run at logon. Each OS has its own file.
package autostart

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func desktopPath() string {
	dir := os.Getenv("XDG_CONFIG_HOME")
	if dir == "" {
		home, _ := os.UserHomeDir()
		dir = filepath.Join(home, ".config")
	}
	return filepath.Join(dir, "autostart", "vivaldi-wallpaper-sync.desktop")
}

// Install writes an XDG autostart entry and starts exe now.
// Not yet tested on Linux.
func Install(exe string) error {
	p := desktopPath()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	quoted := `"` + strings.ReplaceAll(exe, `"`, `\"`) + `"`
	entry := fmt.Sprintf("[Desktop Entry]\nType=Application\nName=Vivaldi Wallpaper Sync\nExec=%s run\nNoDisplay=true\nX-GNOME-Autostart-enabled=true\n", quoted)
	if err := os.WriteFile(p, []byte(entry), 0o644); err != nil {
		return err
	}
	return exec.Command(exe, "run").Start()
}

// Uninstall removes the autostart entry and stops a running copy.
func Uninstall() error {
	Stop()
	if err := os.Remove(desktopPath()); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

// Stop ends a running copy so its exe can be replaced.
func Stop() { _ = exec.Command("pkill", "-f", "vivaldi-wallpaper-sync run").Run() }

// Installed reports whether the autostart entry exists.
func Installed() bool { _, err := os.Stat(desktopPath()); return err == nil }

// Describe says where the logon entry lives.
func Describe() string { return desktopPath() }
