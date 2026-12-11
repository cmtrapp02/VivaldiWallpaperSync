package app

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/cmtrapp02/VivaldiWallpaperSync/internal/display"
)

// Resolution is the size images should be downloaded at.
//
// The download is the smallest size that is at least this big in both
// directions. If the original photo is smaller than that, the original (the
// largest available) is used. Without an Unsplash key the only image there is
// Vivaldi's 1920-wide copy, so this setting has no effect.
type Resolution struct {
	Name     string       // normalized setting, e.g. "1440p", "auto", "3000x2000"
	Original bool         // always take the largest available
	Auto     bool         // cover every attached monitor
	Size     display.Size // fixed size, when neither Original nor Auto
}

var presets = map[string]display.Size{
	"720p":  {W: 1280, H: 720},
	"1080p": {W: 1920, H: 1080},
	"1440p": {W: 2560, H: 1440},
	"4k":    {W: 3840, H: 2160},
	"5k":    {W: 5120, H: 2880},
	"8k":    {W: 7680, H: 4320},
}

var aliases = map[string]string{"2160p": "4k", "uhd": "4k", "qhd": "1440p", "fhd": "1080p", "hd": "720p", "4320p": "8k", "max": "original", "largest": "original"}

var sizeRE = regexp.MustCompile(`^(\d{2,5})\s*[x×*]\s*(\d{2,5})$`)

// PresetNames lists the accepted named values, for help text.
const PresetNames = "auto, original, 720p, 1080p, 1440p, 4k, 5k, 8k, or WIDTHxHEIGHT (e.g. 3440x1440)"

// ParseResolution reads a resolution setting. Empty means "auto".
func ParseResolution(s string) (Resolution, error) {
	n := strings.ToLower(strings.TrimSpace(s))
	if a, ok := aliases[n]; ok {
		n = a
	}
	switch n {
	case "", "auto":
		return Resolution{Name: "auto", Auto: true}, nil
	case "original":
		return Resolution{Name: "original", Original: true}, nil
	}
	if sz, ok := presets[n]; ok {
		return Resolution{Name: n, Size: sz}, nil
	}
	if m := sizeRE.FindStringSubmatch(n); m != nil {
		w, _ := strconv.Atoi(m[1])
		h, _ := strconv.Atoi(m[2])
		if w >= 320 && h >= 200 {
			return Resolution{Name: fmt.Sprintf("%dx%d", w, h), Size: display.Size{W: w, H: h}}, nil
		}
	}
	return Resolution{}, fmt.Errorf("unknown resolution %q (use %s)", s, PresetNames)
}

// Screens returns the sizes the download must cover. nil means "original".
func (r Resolution) Screens() []display.Size {
	switch {
	case r.Original:
		return nil
	case r.Auto:
		return display.Monitors() // nil (so original) where monitors can't be read
	default:
		return []display.Size{r.Size}
	}
}

// Describe says in words what the setting means right now.
func (r Resolution) Describe() string {
	switch {
	case r.Original:
		return "original (largest available)"
	case r.Auto:
		var parts []string
		for _, s := range display.Monitors() {
			parts = append(parts, fmt.Sprintf("%dx%d", s.W, s.H))
		}
		if len(parts) == 0 {
			return "auto (monitors unknown, so largest available)"
		}
		return "auto (covers monitors " + strings.Join(parts, ", ") + ")"
	default:
		return fmt.Sprintf("%s (%dx%d or larger)", r.Name, r.Size.W, r.Size.H)
	}
}

// SetResolution validates s and saves it to config.json, keeping every other
// setting as it is.
func SetResolution(dir, s string) (Resolution, error) {
	r, err := ParseResolution(s)
	if err != nil {
		return r, err
	}
	if _, err := LoadConfig(dir); err != nil && !strings.Contains(err.Error(), "resolution") {
		return r, err
	}
	path := filepath.Join(dir, "config.json")
	m := map[string]any{}
	if data, err := os.ReadFile(path); err == nil {
		if err := json.Unmarshal(data, &m); err != nil {
			return r, fmt.Errorf("config.json: %w", err)
		}
	}
	m["resolution"] = r.Name
	out, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return r, err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, append(out, '\n'), 0o644); err != nil {
		return r, err
	}
	return r, os.Rename(tmp, path)
}
