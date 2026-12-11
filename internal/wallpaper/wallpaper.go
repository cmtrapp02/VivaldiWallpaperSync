// Package wallpaper sets the desktop wallpaper. Each OS has its own file.
package wallpaper

import (
	"fmt"
	"strings"
)

// Style is how the image is fitted to the screen.
type Style string

const (
	Fill    Style = "Fill"
	Fit     Style = "Fit"
	Stretch Style = "Stretch"
	Center  Style = "Center"
	Tile    Style = "Tile"
	Span    Style = "Span"
)

// ParseStyle accepts a style name in any case.
func ParseStyle(s string) (Style, error) {
	for _, st := range []Style{Fill, Fit, Stretch, Center, Tile, Span} {
		if strings.EqualFold(s, string(st)) {
			return st, nil
		}
	}
	return "", fmt.Errorf("unknown wallpaper style %q (use Fill, Fit, Stretch, Center, Tile or Span)", s)
}

// Set makes the image at path the desktop wallpaper. path must be absolute.
func Set(path string, style Style) error {
	return set(path, style)
}
