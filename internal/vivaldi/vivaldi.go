// Package vivaldi reads the Start Page Daily Image from a Vivaldi profile.
//
// It only ever reads Vivaldi's files. See docs/vivaldi-daily-image-storage.md
// for how Vivaldi stores the Daily Image.
package vivaldi

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// DailyImageSource is the backgroundSource value Vivaldi uses for Daily Image.
const DailyImageSource = "UNSPLASH_DAILY_IMAGE"

// ErrDailyImageOff means no theme in the profile uses Daily Image.
var ErrDailyImageOff = errors.New("no Vivaldi theme uses Daily Image")

// DailyImage describes the current Daily Image.
type DailyImage struct {
	URL        string
	AuthorName string
	AuthorLink string
	FetchedAt  time.Time // when Vivaldi fetched it; zero if unknown
	ThemeName  string
}

type theme struct {
	ID               string `json:"id"`
	Name             string `json:"name"`
	BackgroundSource string `json:"backgroundSource"`
	BackgroundImage  string `json:"backgroundImage"`
}

type unsplashCache struct {
	URL        string  `json:"url"`
	AuthorName string  `json:"authorName"`
	AuthorLink string  `json:"authorLink"`
	Timestamp  float64 `json:"timestamp"`
}

type prefs struct {
	Vivaldi struct {
		Themes struct {
			System        []theme        `json:"system"`
			User          []theme        `json:"user"`
			UnsplashCache *unsplashCache `json:"unsplash_cache"`
		} `json:"themes"`
	} `json:"vivaldi"`
}

// PreferencesPath returns the Preferences file of a profile.
func PreferencesPath(userDataDir, profile string) string {
	return filepath.Join(userDataDir, profile, "Preferences")
}

// ReadDailyImage reads the profile's Preferences and returns the current
// Daily Image. It retries a few times, since Vivaldi may be rewriting the file.
func ReadDailyImage(prefsPath string) (DailyImage, error) {
	var lastErr error
	for attempt := 0; attempt < 3; attempt++ {
		if attempt > 0 {
			time.Sleep(time.Duration(attempt) * 500 * time.Millisecond)
		}
		data, err := os.ReadFile(prefsPath) // Go opens with shared read/write access
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				return DailyImage{}, err
			}
			lastErr = err
			continue
		}
		img, err := parse(data)
		if err == nil || errors.Is(err, ErrDailyImageOff) {
			return img, err
		}
		lastErr = err
	}
	return DailyImage{}, lastErr
}

func parse(data []byte) (DailyImage, error) {
	var p prefs
	if err := json.Unmarshal(data, &p); err != nil {
		return DailyImage{}, fmt.Errorf("parse Preferences: %w", err)
	}
	t := p.Vivaldi.Themes

	var daily *theme
	for _, list := range [][]theme{t.System, t.User} {
		for i := range list {
			if list[i].BackgroundSource == DailyImageSource {
				daily = &list[i]
				break
			}
		}
		if daily != nil {
			break
		}
	}
	if daily == nil {
		return DailyImage{}, ErrDailyImageOff
	}

	img := DailyImage{ThemeName: daily.Name}
	if c := t.UnsplashCache; c != nil && isHTTP(c.URL) {
		img.URL = c.URL
		img.AuthorName = c.AuthorName
		img.AuthorLink = c.AuthorLink
		if c.Timestamp > 0 {
			img.FetchedAt = time.UnixMilli(int64(c.Timestamp))
		}
	} else if isHTTP(daily.BackgroundImage) {
		img.URL = daily.BackgroundImage
	} else {
		return DailyImage{}, errors.New("Daily Image is on, but no image URL was found in Preferences")
	}
	return img, nil
}

func isHTTP(s string) bool {
	return strings.HasPrefix(s, "https://") || strings.HasPrefix(s, "http://")
}
