// Package display lists monitor sizes. Each OS has its own file.
package display

// Size is a monitor's resolution in physical pixels.
type Size struct{ W, H int }

// Monitors returns the size of every monitor attached to the desktop, or nil
// if it can't tell.
func Monitors() []Size { return monitors() }
