//go:build windows

// Package autostart registers the app to run at logon. Each OS has its own file.
package autostart

import (
	"encoding/binary"
	"fmt"
	"html"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"strings"
	"syscall"
	"unicode/utf16"
)

const taskName = "VivaldiWallpaperSync"

// Install creates a per-user Task Scheduler task that starts exe at logon
// and starts it now. No admin rights are needed.
func Install(exe string) error {
	u, err := user.Current()
	if err != nil {
		return err
	}
	xml := fmt.Sprintf(taskXML, html.EscapeString(u.Username), html.EscapeString(u.Username),
		html.EscapeString(exe), html.EscapeString(filepath.Dir(exe)))

	f, err := os.CreateTemp("", "vws-task-*.xml")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	// schtasks wants UTF-16 with a byte order mark.
	u16 := utf16.Encode([]rune("\ufeff" + xml))
	if err := binary.Write(f, binary.LittleEndian, u16); err != nil {
		f.Close()
		return err
	}
	f.Close()

	if err := schtasks("/Create", "/TN", taskName, "/XML", f.Name(), "/F"); err != nil {
		return err
	}
	return schtasks("/Run", "/TN", taskName)
}

// Uninstall stops and deletes the task. A missing task is not an error.
func Uninstall() error {
	if !Installed() {
		return nil
	}
	_ = schtasks("/End", "/TN", taskName)
	return schtasks("/Delete", "/TN", taskName, "/F")
}

// Stop ends the running task, if any, so its exe can be replaced.
func Stop() { _ = schtasks("/End", "/TN", taskName) }

// Installed reports whether the task exists.
func Installed() bool { return schtasks("/Query", "/TN", taskName) == nil }

// Describe says where the logon entry lives.
func Describe() string { return `Task Scheduler task "` + taskName + `"` }

func schtasks(args ...string) error {
	cmd := exec.Command("schtasks.exe", args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000} // CREATE_NO_WINDOW
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("schtasks %s: %v: %s", args[0], err, strings.TrimSpace(string(out)))
	}
	return nil
}

const taskXML = `<?xml version="1.0" encoding="UTF-16"?>
<Task version="1.2" xmlns="http://schemas.microsoft.com/windows/2004/02/mit/task">
  <RegistrationInfo>
    <Description>Sets the Vivaldi Start Page Daily Image as the desktop wallpaper.</Description>
  </RegistrationInfo>
  <Triggers>
    <LogonTrigger>
      <Enabled>true</Enabled>
      <UserId>%s</UserId>
    </LogonTrigger>
  </Triggers>
  <Principals>
    <Principal id="Author">
      <UserId>%s</UserId>
      <LogonType>InteractiveToken</LogonType>
      <RunLevel>LeastPrivilege</RunLevel>
    </Principal>
  </Principals>
  <Settings>
    <MultipleInstancesPolicy>IgnoreNew</MultipleInstancesPolicy>
    <DisallowStartIfOnBatteries>false</DisallowStartIfOnBatteries>
    <StopIfGoingOnBatteries>false</StopIfGoingOnBatteries>
    <AllowHardTerminate>true</AllowHardTerminate>
    <StartWhenAvailable>true</StartWhenAvailable>
    <RunOnlyIfNetworkAvailable>false</RunOnlyIfNetworkAvailable>
    <IdleSettings>
      <StopOnIdleEnd>false</StopOnIdleEnd>
      <RestartOnIdle>false</RestartOnIdle>
    </IdleSettings>
    <AllowStartOnDemand>true</AllowStartOnDemand>
    <Enabled>true</Enabled>
    <Hidden>true</Hidden>
    <RunOnlyIfIdle>false</RunOnlyIfIdle>
    <WakeToRun>false</WakeToRun>
    <ExecutionTimeLimit>PT0S</ExecutionTimeLimit>
    <Priority>7</Priority>
    <RestartOnFailure>
      <Interval>PT5M</Interval>
      <Count>3</Count>
    </RestartOnFailure>
  </Settings>
  <Actions Context="Author">
    <Exec>
      <Command>%s</Command>
      <Arguments>run</Arguments>
      <WorkingDirectory>%s</WorkingDirectory>
    </Exec>
  </Actions>
</Task>
`
