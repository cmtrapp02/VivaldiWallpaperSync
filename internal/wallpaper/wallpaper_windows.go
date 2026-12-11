//go:build windows

package wallpaper

import (
	"fmt"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

const (
	spiSetDeskWallpaper  = 0x0014
	spifUpdateIniFile    = 0x01
	spifSendWinIniChange = 0x02
)

var procSystemParametersInfoW = windows.NewLazySystemDLL("user32.dll").NewProc("SystemParametersInfoW")

// Registry values under HKCU\Control Panel\Desktop for each style.
var styleValues = map[Style][2]string{ // WallpaperStyle, TileWallpaper
	Fill:    {"10", "0"},
	Fit:     {"6", "0"},
	Stretch: {"2", "0"},
	Center:  {"0", "0"},
	Tile:    {"0", "1"},
	Span:    {"22", "0"},
}

func set(path string, style Style) error {
	if v, ok := styleValues[style]; ok {
		k, _, err := registry.CreateKey(registry.CURRENT_USER, `Control Panel\Desktop`, registry.SET_VALUE)
		if err != nil {
			return fmt.Errorf("open Control Panel\\Desktop: %w", err)
		}
		_ = k.SetStringValue("WallpaperStyle", v[0])
		_ = k.SetStringValue("TileWallpaper", v[1])
		k.Close()
	}

	p, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return err
	}
	r, _, callErr := procSystemParametersInfoW.Call(
		spiSetDeskWallpaper, 0, uintptr(unsafe.Pointer(p)),
		spifUpdateIniFile|spifSendWinIniChange)
	if r == 0 {
		return fmt.Errorf("SystemParametersInfoW: %w", callErr)
	}
	return nil
}
