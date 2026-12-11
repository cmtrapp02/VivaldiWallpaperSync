// Package platform holds the per-OS paths for Vivaldi and for this app.
package platform

import (
	"os"
	"path/filepath"
	"runtime"
)

// VivaldiUserDataDir returns Vivaldi's default user data folder for this OS.
func VivaldiUserDataDir() string {
	home, _ := os.UserHomeDir()
	switch runtime.GOOS {
	case "windows":
		return filepath.Join(localAppData(), "Vivaldi", "User Data")
	case "darwin":
		return filepath.Join(home, "Library", "Application Support", "Vivaldi")
	default:
		return filepath.Join(xdg("XDG_CONFIG_HOME", filepath.Join(home, ".config")), "vivaldi")
	}
}

// AppDir returns the folder that holds this app's config, state, log and images.
func AppDir() string {
	home, _ := os.UserHomeDir()
	switch runtime.GOOS {
	case "windows":
		return filepath.Join(localAppData(), "VivaldiWallpaperSync")
	case "darwin":
		return filepath.Join(home, "Library", "Application Support", "VivaldiWallpaperSync")
	default:
		return filepath.Join(xdg("XDG_DATA_HOME", filepath.Join(home, ".local", "share")), "vivaldi-wallpaper-sync")
	}
}

func localAppData() string {
	if d := os.Getenv("LOCALAPPDATA"); d != "" {
		return d
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, "AppData", "Local")
}

func xdg(env, fallback string) string {
	if d := os.Getenv(env); d != "" {
		return d
	}
	return fallback
}
