package app

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/cmtrapp02/VivaldiWallpaperSync/internal/wallpaper"
)

// Config is read from config.json in the app folder.
type Config struct {
	Profile        string `json:"profile"`
	PollMinutes    int    `json:"pollMinutes"`
	WallpaperStyle string `json:"wallpaperStyle"`
	KeepHistory    int    `json:"keepHistory"`
	// UserDataDir overrides Vivaldi's user data folder. Empty means the OS default.
	UserDataDir string `json:"userDataDir,omitempty"`
	// Resolution is the smallest size to download full-resolution Unsplash
	// images at: "auto" (cover every monitor), "original", a preset such as
	// "1440p" or "4k", or "WIDTHxHEIGHT". See resolution.go.
	Resolution string `json:"resolution"`
	// The Unsplash access key is deliberately not a config field: it lives in
	// the OS credential store (see internal/secrets).
}

func defaultConfig() Config {
	return Config{Profile: "Default", PollMinutes: 10, WallpaperStyle: "Fill", KeepHistory: 7, Resolution: "auto"}
}

// LoadConfig reads config.json, writing the defaults first if it is missing.
func LoadConfig(dir string) (Config, error) {
	path := filepath.Join(dir, "config.json")
	cfg := defaultConfig()
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		out, _ := json.MarshalIndent(cfg, "", "  ")
		return cfg, os.WriteFile(path, append(out, '\n'), 0o644)
	}
	if err != nil {
		return cfg, err
	}
	if err := json.Unmarshal(data, &cfg); err != nil {
		return defaultConfig(), fmt.Errorf("config.json: %w", err)
	}
	if cfg.Profile == "" {
		cfg.Profile = "Default"
	}
	if cfg.PollMinutes < 1 {
		cfg.PollMinutes = 10
	}
	if cfg.KeepHistory < 0 {
		cfg.KeepHistory = 0
	}
	if _, err := ParseResolution(cfg.Resolution); err != nil {
		cfg.Resolution = "auto"
		return cfg, fmt.Errorf("config.json: %w", err)
	}
	if _, err := wallpaper.ParseStyle(cfg.WallpaperStyle); err != nil {
		return cfg, fmt.Errorf("config.json: %w", err)
	}
	return cfg, nil
}
