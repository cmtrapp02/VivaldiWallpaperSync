package app

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"
)

// state records the last image applied, in state.json.
type state struct {
	URL        string    `json:"url"`
	SHA256     string    `json:"sha256"`
	File       string    `json:"file"`
	Source     string    `json:"source,omitempty"`     // "vivaldi" or "unsplash"
	Resolution string    `json:"resolution,omitempty"` // resolution setting used for an Unsplash download
	AppliedAt  time.Time `json:"appliedAt"`
	// UnsplashTriedAt is the last failed Unsplash API attempt for this image.
	UnsplashTriedAt time.Time `json:"unsplashTriedAt,omitempty"`
	AuthorName      string    `json:"authorName,omitempty"`
	AuthorLink      string    `json:"authorLink,omitempty"`
}

func loadState(dir string) state {
	var s state
	if data, err := os.ReadFile(filepath.Join(dir, "state.json")); err == nil {
		_ = json.Unmarshal(data, &s)
	}
	return s
}

func saveState(dir string, s state) error {
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	path := filepath.Join(dir, "state.json")
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, append(data, '\n'), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
