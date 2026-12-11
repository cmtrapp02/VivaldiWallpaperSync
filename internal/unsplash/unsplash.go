// Package unsplash gets a full-resolution copy of a photo through the official
// Unsplash API (https://unsplash.com/documentation), which needs an access key.
package unsplash

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path"
	"strconv"
	"strings"
	"time"

	"github.com/cmtrapp02/VivaldiWallpaperSync/internal/display"
)

var client = &http.Client{Timeout: 30 * time.Second}

// Photo is the part of the API's photo object we use.
type Photo struct {
	ID     string `json:"id"`
	Width  int    `json:"width"`
	Height int    `json:"height"`
	URLs   struct {
		Raw string `json:"raw"`
	} `json:"urls"`
	Links struct {
		DownloadLocation string `json:"download_location"`
	} `json:"links"`
}

// PhotoIDFromVivaldiURL turns
// https://downloads.vivaldi.com/background/images/EfhCUc_fjrU-full into EfhCUc_fjrU.
func PhotoIDFromVivaldiURL(u string) (string, bool) {
	pu, err := url.Parse(u)
	if err != nil || !strings.HasSuffix(pu.Host, "vivaldi.com") {
		return "", false
	}
	id := path.Base(pu.Path)
	for _, suffix := range []string{"-full", "-regular", "-small", "-thumb", "-raw"} {
		id = strings.TrimSuffix(id, suffix)
	}
	if id == "" || id == "." || id == "/" {
		return "", false
	}
	return id, true
}

// GetPhoto looks up a photo by ID.
func GetPhoto(key, id string) (Photo, error) {
	var p Photo
	body, err := get(key, "https://api.unsplash.com/photos/"+url.PathEscape(id))
	if err != nil {
		return p, err
	}
	if err := json.Unmarshal(body, &p); err != nil {
		return p, fmt.Errorf("unsplash: bad response: %w", err)
	}
	if p.URLs.Raw == "" {
		return p, fmt.Errorf("unsplash: photo %s has no raw URL", id)
	}
	return p, nil
}

// ImageURL returns a JPEG URL for the photo sized so it covers every screen
// in screens without upscaling (never larger than the original).
// No screens means "the original size".
func (p Photo) ImageURL(screens ...display.Size) string {
	w := p.Width
	if len(screens) > 0 && p.Width > 0 && p.Height > 0 {
		// Fill crops to cover each screen, so match whichever side is the limit.
		need := 0
		for _, s := range screens {
			n := s.W
			if byHeight := (s.H*p.Width + p.Height - 1) / p.Height; byHeight > n {
				n = byHeight
			}
			if n > need {
				need = n
			}
		}
		if need > 0 && need < w {
			w = need
		}
	}
	sep := "?"
	if strings.Contains(p.URLs.Raw, "?") {
		sep = "&"
	}
	q := "fm=jpg&q=90&fit=max"
	if w > 0 {
		q += "&w=" + strconv.Itoa(w)
	}
	return p.URLs.Raw + sep + q
}

// TrackDownload tells Unsplash the photo was downloaded, as the API
// guidelines require. It is best-effort.
func TrackDownload(key string, p Photo) error {
	if p.Links.DownloadLocation == "" {
		return nil
	}
	_, err := get(key, p.Links.DownloadLocation)
	return err
}

func get(key, u string) ([]byte, error) {
	req, err := http.NewRequest(http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Client-ID "+key)
	req.Header.Set("Accept-Version", "v1")
	req.Header.Set("User-Agent", "VivaldiWallpaperSync")
	resp, err := client.Do(req)
	if err != nil {
		// Drop the URL from the error to keep log lines short. (It never holds the key.)
		var ue *url.Error
		if errors.As(err, &ue) {
			err = ue.Err
		}
		return nil, fmt.Errorf("unsplash: %w", err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, fmt.Errorf("unsplash: %v", err)
	}
	switch resp.StatusCode {
	case http.StatusOK:
		return body, nil
	case http.StatusUnauthorized:
		return nil, fmt.Errorf("unsplash: access key was rejected (HTTP 401)")
	case http.StatusForbidden:
		return nil, fmt.Errorf("unsplash: rate limit reached or access denied (HTTP 403)")
	default:
		return nil, fmt.Errorf("unsplash: HTTP %s", resp.Status)
	}
}
