// Package app is the platform-neutral core: config, state, download, sync loop.
package app

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/cmtrapp02/VivaldiWallpaperSync/internal/platform"
	"github.com/cmtrapp02/VivaldiWallpaperSync/internal/secrets"
	"github.com/cmtrapp02/VivaldiWallpaperSync/internal/unsplash"
	"github.com/cmtrapp02/VivaldiWallpaperSync/internal/vivaldi"
	"github.com/cmtrapp02/VivaldiWallpaperSync/internal/wallpaper"
)

const (
	maxLogBytes   = 1 << 20          // 1 MB
	checkInterval = 30 * time.Second // how often Preferences' modified time is checked
	debounce      = 10 * time.Second // wait for Vivaldi to finish writing
	upgradeRetry  = time.Hour        // min gap between Unsplash API retries for the same image

	sourceVivaldi  = "vivaldi"
	sourceUnsplash = "unsplash"
)

// App holds everything one sync needs.
type App struct {
	Dir   string
	Cfg   Config
	Log   *log.Logger
	style wallpaper.Style
	last  string // last logged status, to avoid repeating it every poll
}

// New opens the app folder, config and log. extraLog (may be nil) also gets every log line.
func New(extraLog io.Writer) (*App, error) {
	dir := platform.AppDir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	lf, err := openRotatingFile(filepath.Join(dir, "log.txt"), maxLogBytes)
	if err != nil {
		return nil, err
	}
	var w io.Writer = lf
	if extraLog != nil {
		w = io.MultiWriter(lf, extraLog)
	}
	a := &App{Dir: dir, Log: log.New(w, "", log.LstdFlags)}

	cfg, err := LoadConfig(dir)
	if err != nil {
		a.Log.Printf("config: %v (using defaults where needed)", err)
	}
	a.Cfg = cfg
	if a.style, err = wallpaper.ParseStyle(cfg.WallpaperStyle); err != nil {
		a.style = wallpaper.Fill
	}
	return a, nil
}

// PrefsPath is the Preferences file of the configured profile.
func (a *App) PrefsPath() string {
	ud := a.Cfg.UserDataDir
	if ud == "" {
		ud = platform.VivaldiUserDataDir()
	}
	return vivaldi.PreferencesPath(ud, a.Cfg.Profile)
}

// Sync applies the current Daily Image if it differs from the last one applied.
// force re-downloads and re-applies even if nothing changed.
// It returns a one-line description of what happened.
func (a *App) Sync(force bool) (string, error) {
	a.reloadConfig()
	res, _ := ParseResolution(a.Cfg.Resolution)
	img, err := vivaldi.ReadDailyImage(a.PrefsPath())
	switch {
	case errors.Is(err, os.ErrNotExist):
		return "", fmt.Errorf("Vivaldi profile not found at %s", a.PrefsPath())
	case errors.Is(err, vivaldi.ErrDailyImageOff):
		return "Daily Image is off in Vivaldi; leaving the wallpaper alone", nil
	case err != nil:
		return "", err
	}

	st := loadState(a.Dir)
	key, _ := secrets.UnsplashKey()
	if !force && st.URL == img.URL && fileExists(st.File) {
		// Same image. Fetch again only if the resolution setting changed, or a
		// key was added and the last Unsplash attempt was over an hour ago
		// (the API allows 50 calls an hour).
		upToDate := key == "" ||
			(st.Source == sourceUnsplash && st.Resolution == res.Name) ||
			time.Since(st.UnsplashTriedAt) < upgradeRetry
		if upToDate {
			return "wallpaper is already today's Daily Image (" + filepath.Base(st.File) + ")", nil
		}
	}

	dl, src, err := a.fetch(img, key, res)
	if key != "" && src != sourceUnsplash {
		st.UnsplashTriedAt = time.Now()
	}
	if err != nil {
		_ = saveState(a.Dir, st)
		return "", err
	}
	if !force && dl.sha == st.SHA256 && fileExists(st.File) {
		st.URL = img.URL
		_ = saveState(a.Dir, st)
		return "already showing this picture; nothing to do", nil
	}

	path, err := a.writeCurrent(dl)
	if err != nil {
		return "", err
	}
	if err := wallpaper.Set(path, a.style); err != nil {
		return "", fmt.Errorf("set wallpaper: %w", err)
	}
	old := st.File
	st = state{URL: img.URL, SHA256: dl.sha, File: path, Source: src, Resolution: res.Name, AppliedAt: time.Now(),
		UnsplashTriedAt: st.UnsplashTriedAt, AuthorName: img.AuthorName, AuthorLink: img.AuthorLink}
	if err := saveState(a.Dir, st); err != nil {
		a.Log.Printf("save state: %v", err)
	}
	if old != "" && old != path {
		_ = os.Remove(old)
	}
	a.saveHistory(dl)

	from := "Vivaldi's copy"
	if src == sourceUnsplash {
		from = "full resolution from the Unsplash API"
	}
	msg := fmt.Sprintf("wallpaper set to %s (%dx%d, %s)", filepath.Base(path), dl.width, dl.height, from)
	if img.AuthorName != "" {
		msg += ", photo by " + img.AuthorName + " on Unsplash"
	}
	return msg, nil
}

// fetch downloads the image. With an Unsplash access key it gets a copy sized
// for the largest monitor through the Unsplash API; otherwise, or if that
// fails, it uses Vivaldi's own copy (1920 pixels wide).
func (a *App) fetch(img vivaldi.DailyImage, key string, res Resolution) (downloaded, string, error) {
	if key != "" {
		dl, err := a.fetchUnsplash(key, img.URL, res)
		if err == nil {
			return dl, sourceUnsplash, nil
		}
		a.Log.Printf("Unsplash API: %v; using Vivaldi's copy instead", err)
	}
	dl, err := download(img.URL)
	return dl, sourceVivaldi, err
}

func (a *App) fetchUnsplash(key, vivaldiURL string, res Resolution) (downloaded, error) {
	id, ok := unsplash.PhotoIDFromVivaldiURL(vivaldiURL)
	if !ok {
		return downloaded{}, fmt.Errorf("can't find an Unsplash photo ID in %s", vivaldiURL)
	}
	photo, err := unsplash.GetPhoto(key, id)
	if err != nil {
		return downloaded{}, err
	}
	dl, err := download(photo.ImageURL(res.Screens()...))
	if err != nil {
		return downloaded{}, err
	}
	if err := unsplash.TrackDownload(key, photo); err != nil {
		a.Log.Printf("Unsplash download tracking: %v", err)
	}
	return dl, nil
}

// writeCurrent writes the image to current-<hash>.<ext> via a temp file and rename,
// so the OS never sees a half-written file. A new name each day also stops
// macOS from showing a cached copy of the old picture.
func (a *App) writeCurrent(dl downloaded) (string, error) {
	path := filepath.Join(a.Dir, "current-"+dl.sha[:12]+dl.ext)
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, dl.data, 0o644); err != nil {
		return "", err
	}
	if err := os.Rename(tmp, path); err != nil {
		os.Remove(tmp)
		return "", err
	}
	return path, nil
}

func (a *App) saveHistory(dl downloaded) {
	if a.Cfg.KeepHistory <= 0 {
		return
	}
	dir := filepath.Join(a.Dir, "history")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		a.Log.Printf("history: %v", err)
		return
	}
	name := time.Now().Format("2006-01-02") + "_" + dl.sha[:12] + dl.ext
	if err := os.WriteFile(filepath.Join(dir, name), dl.data, 0o644); err != nil {
		a.Log.Printf("history: %v", err)
		return
	}
	entries, _ := os.ReadDir(dir) // sorted by name, so oldest date first
	for i := 0; i < len(entries)-a.Cfg.KeepHistory; i++ {
		_ = os.Remove(filepath.Join(dir, entries[i].Name()))
	}
}

// Run syncs at start, when Preferences changes, and every PollMinutes, until ctx ends.
func (a *App) Run(ctx context.Context) {
	a.Log.Printf("started; watching %s, polling every %d min", a.PrefsPath(), a.Cfg.PollMinutes)
	a.syncAndLog()

	prefs := a.PrefsPath()
	lastMod := modTime(prefs)
	var pendingSince time.Time

	check := time.NewTicker(checkInterval)
	poll := time.NewTicker(time.Duration(a.Cfg.PollMinutes) * time.Minute)
	defer check.Stop()
	defer poll.Stop()

	for {
		select {
		case <-ctx.Done():
			a.Log.Printf("stopped")
			return
		case <-check.C:
			if m := modTime(prefs); !m.Equal(lastMod) {
				lastMod, pendingSince = m, time.Now()
			}
			if !pendingSince.IsZero() && time.Since(pendingSince) >= debounce {
				pendingSince = time.Time{}
				a.syncAndLog()
			}
		case <-poll.C:
			a.syncAndLog()
		}
	}
}

func (a *App) syncAndLog() {
	msg, err := a.Sync(false)
	if err != nil {
		msg = "error: " + err.Error()
	}
	if msg != a.last {
		a.Log.Print(msg)
		a.last = msg
	}
}

func modTime(path string) time.Time {
	st, err := os.Stat(path)
	if err != nil {
		return time.Time{}
	}
	return st.ModTime()
}

func fileExists(path string) bool {
	if path == "" {
		return false
	}
	_, err := os.Stat(path)
	return err == nil
}

// reloadConfig picks up config.json edits (such as set-resolution) without a
// restart. On a bad file it keeps the current settings.
func (a *App) reloadConfig() {
	cfg, err := LoadConfig(a.Dir)
	if err != nil {
		return
	}
	a.Cfg = cfg
	if st, err := wallpaper.ParseStyle(cfg.WallpaperStyle); err == nil {
		a.style = st
	}
}
