//go:build darwin

// Package autostart registers the app to run at logon. Each OS has its own file.
package autostart

import (
	"fmt"
	"html"
	"os"
	"os/exec"
	"path/filepath"
)

const label = "com.vivaldiwallpapersync"

func plistPath() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, "Library", "LaunchAgents", label+".plist")
}

// Install writes a LaunchAgent that starts exe at login, and loads it now.
// Not yet tested on a Mac.
func Install(exe string) error {
	p := plistPath()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	plist := fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
  <key>Label</key><string>%s</string>
  <key>ProgramArguments</key><array><string>%s</string><string>run</string></array>
  <key>RunAtLoad</key><true/>
  <key>ProcessType</key><string>Background</string>
</dict>
</plist>
`, label, html.EscapeString(exe))
	if err := os.WriteFile(p, []byte(plist), 0o644); err != nil {
		return err
	}
	_ = exec.Command("launchctl", "unload", p).Run()
	return exec.Command("launchctl", "load", p).Run()
}

// Uninstall unloads and removes the LaunchAgent.
func Uninstall() error {
	p := plistPath()
	_ = exec.Command("launchctl", "unload", p).Run()
	if err := os.Remove(p); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

// Stop unloads the agent so its exe can be replaced.
func Stop() { _ = exec.Command("launchctl", "unload", plistPath()).Run() }

// Installed reports whether the LaunchAgent exists.
func Installed() bool { _, err := os.Stat(plistPath()); return err == nil }

// Describe says where the logon entry lives.
func Describe() string { return plistPath() }
