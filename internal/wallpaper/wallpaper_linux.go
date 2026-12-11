//go:build linux

package wallpaper

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"strings"
)

// set picks a method from the running desktop environment. Not yet tested on Linux.
func set(path string, style Style) error {
	desktop := strings.ToLower(os.Getenv("XDG_CURRENT_DESKTOP") + ":" + os.Getenv("DESKTOP_SESSION"))
	fileURI := (&url.URL{Scheme: "file", Path: path}).String()

	switch {
	case strings.Contains(desktop, "kde"):
		return run("plasma-apply-wallpaperimage", path)
	case strings.Contains(desktop, "cinnamon"):
		return gsettings("org.cinnamon.desktop.background", fileURI, gnomeOption(style))
	case strings.Contains(desktop, "mate"):
		if err := run("gsettings", "set", "org.mate.background", "picture-filename", path); err != nil {
			return err
		}
		return run("gsettings", "set", "org.mate.background", "picture-options", gnomeOption(style))
	case strings.Contains(desktop, "xfce"):
		return xfce(path)
	case strings.Contains(desktop, "gnome"), strings.Contains(desktop, "unity"),
		strings.Contains(desktop, "budgie"), strings.Contains(desktop, "pantheon"):
		return gsettings("org.gnome.desktop.background", fileURI, gnomeOption(style))
	}
	if _, err := exec.LookPath("feh"); err == nil {
		return run("feh", fehOption(style), path)
	}
	return fmt.Errorf("don't know how to set the wallpaper on desktop %q", desktop)
}

func gsettings(schema, uri, option string) error {
	if err := run("gsettings", "set", schema, "picture-uri", uri); err != nil {
		return err
	}
	_ = run("gsettings", "set", schema, "picture-uri-dark", uri) // GNOME 42+ only
	return run("gsettings", "set", schema, "picture-options", option)
}

func xfce(path string) error {
	out, err := exec.Command("xfconf-query", "-c", "xfce4-desktop", "-l").Output()
	if err != nil {
		return fmt.Errorf("xfconf-query: %w", err)
	}
	var setAny bool
	for _, prop := range strings.Fields(string(out)) {
		if strings.HasSuffix(prop, "/last-image") {
			if run("xfconf-query", "-c", "xfce4-desktop", "-p", prop, "-s", path) == nil {
				setAny = true
			}
		}
	}
	if !setAny {
		return errors.New("no XFCE monitor wallpaper properties found")
	}
	return nil
}

func gnomeOption(s Style) string {
	switch s {
	case Fit:
		return "scaled"
	case Stretch:
		return "stretched"
	case Center:
		return "centered"
	case Tile:
		return "wallpaper"
	case Span:
		return "spanned"
	}
	return "zoom"
}

func fehOption(s Style) string {
	switch s {
	case Fit:
		return "--bg-max"
	case Stretch:
		return "--bg-scale"
	case Center:
		return "--bg-center"
	case Tile:
		return "--bg-tile"
	}
	return "--bg-fill"
}

func run(name string, args ...string) error {
	if out, err := exec.Command(name, args...).CombinedOutput(); err != nil {
		return fmt.Errorf("%s: %v: %s", name, err, strings.TrimSpace(string(out)))
	}
	return nil
}
