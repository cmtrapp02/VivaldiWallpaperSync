//go:build !windows

package display

// monitors isn't implemented outside Windows yet; callers then use
// config.json's targetWidth/targetHeight, or the original image size.
func monitors() []Size { return nil }
