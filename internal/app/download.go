package app

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"image"
	"image/jpeg"
	_ "image/png"
	"io"
	"net/http"
	"time"

	"golang.org/x/image/webp"
)

const (
	maxImageBytes = 50 << 20
	minWidth      = 640
	minHeight     = 360
)

var httpClient = &http.Client{Timeout: 60 * time.Second}

type downloaded struct {
	data          []byte
	ext           string
	sha           string
	width, height int
}

// download fetches the image, checks it decodes and is big enough, and
// converts WebP to JPEG so every OS can use it as a wallpaper.
func download(url string) (downloaded, error) {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return downloaded{}, err
	}
	req.Header.Set("User-Agent", "VivaldiWallpaperSync")
	resp, err := httpClient.Do(req)
	if err != nil {
		return downloaded{}, fmt.Errorf("download: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return downloaded{}, fmt.Errorf("download: HTTP %s", resp.Status)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxImageBytes+1))
	if err != nil {
		return downloaded{}, fmt.Errorf("download: %w", err)
	}
	if len(data) > maxImageBytes {
		return downloaded{}, fmt.Errorf("download: image is over %d MB", maxImageBytes>>20)
	}

	cfg, format, err := decodeConfig(data)
	if err != nil {
		return downloaded{}, fmt.Errorf("downloaded file is not a usable image: %w", err)
	}
	if cfg.Width < minWidth || cfg.Height < minHeight {
		return downloaded{}, fmt.Errorf("image is too small (%dx%d)", cfg.Width, cfg.Height)
	}

	ext := ".jpg"
	switch format {
	case "png":
		ext = ".png"
	case "webp":
		img, err := webp.Decode(bytes.NewReader(data))
		if err != nil {
			return downloaded{}, fmt.Errorf("decode WebP: %w", err)
		}
		var buf bytes.Buffer
		if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: 95}); err != nil {
			return downloaded{}, fmt.Errorf("convert WebP: %w", err)
		}
		data = buf.Bytes()
	}

	sum := sha256.Sum256(data)
	return downloaded{data: data, ext: ext, sha: hex.EncodeToString(sum[:]), width: cfg.Width, height: cfg.Height}, nil
}

func decodeConfig(data []byte) (image.Config, string, error) {
	if cfg, format, err := image.DecodeConfig(bytes.NewReader(data)); err == nil {
		return cfg, format, nil
	}
	cfg, err := webp.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return image.Config{}, "", err
	}
	return cfg, "webp", nil
}
