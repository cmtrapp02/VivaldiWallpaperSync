package app

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/cmtrapp02/VivaldiWallpaperSync/internal/display"
)

func TestParseResolution(t *testing.T) {
	cases := []struct {
		in   string
		name string
		size display.Size
	}{
		{"1440p", "1440p", display.Size{W: 2560, H: 1440}},
		{" QHD ", "1440p", display.Size{W: 2560, H: 1440}},
		{"4K", "4k", display.Size{W: 3840, H: 2160}},
		{"2160p", "4k", display.Size{W: 3840, H: 2160}},
		{"3440x1440", "3440x1440", display.Size{W: 3440, H: 1440}},
		{"3440 X 1440", "3440x1440", display.Size{W: 3440, H: 1440}},
	}
	for _, c := range cases {
		r, err := ParseResolution(c.in)
		if err != nil || r.Name != c.name || r.Size != c.size {
			t.Errorf("%q: got %+v, %v", c.in, r, err)
		}
	}
	if r, _ := ParseResolution(""); !r.Auto || r.Name != "auto" {
		t.Errorf("empty should be auto, got %+v", r)
	}
	if r, _ := ParseResolution("largest"); !r.Original || r.Screens() != nil {
		t.Errorf("largest should be original with no screens, got %+v", r)
	}
	for _, bad := range []string{"huge", "10x10", "1440", "x1440"} {
		if _, err := ParseResolution(bad); err == nil {
			t.Errorf("%q should be rejected", bad)
		}
	}
}

func TestSetResolutionKeepsOtherSettings(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	os.WriteFile(path, []byte(`{"profile":"Profile 1","pollMinutes":5,"wallpaperStyle":"Fit","keepHistory":3}`), 0o644)

	if _, err := SetResolution(dir, "4k"); err != nil {
		t.Fatal(err)
	}
	cfg, err := LoadConfig(dir)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Resolution != "4k" || cfg.Profile != "Profile 1" || cfg.PollMinutes != 5 || cfg.WallpaperStyle != "Fit" || cfg.KeepHistory != 3 {
		t.Errorf("got %+v", cfg)
	}
	var m map[string]any
	data, _ := os.ReadFile(path)
	json.Unmarshal(data, &m)
	if len(m) != 5 {
		t.Errorf("config.json has %d keys, want 5: %s", len(m), data)
	}

	if _, err := SetResolution(dir, "nonsense"); err == nil {
		t.Error("bad value should be rejected")
	}
	if cfg, _ := LoadConfig(dir); cfg.Resolution != "4k" {
		t.Errorf("bad value changed the config: %+v", cfg)
	}
}
