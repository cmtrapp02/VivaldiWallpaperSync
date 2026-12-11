//go:build !windows

package display

// monitors isn't implemented outside Windows yet; callers then use
// a fixed resolution setting, or the original image size.
func monitors() []Size { return nil }
