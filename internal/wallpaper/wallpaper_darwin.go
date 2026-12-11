//go:build darwin

package wallpaper

import (
	"fmt"
	"os/exec"
	"strings"
)

// set uses System Events, which applies the picture to every desktop.
// macOS picks the fit itself, so style is ignored. Not yet tested on a Mac.
func set(path string, _ Style) error {
	esc := strings.ReplaceAll(strings.ReplaceAll(path, `\`, `\\`), `"`, `\"`)
	script := fmt.Sprintf(`tell application "System Events" to tell every desktop to set picture to POSIX file "%s"`, esc)
	if out, err := exec.Command("osascript", "-e", script).CombinedOutput(); err != nil {
		return fmt.Errorf("osascript: %v: %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}
