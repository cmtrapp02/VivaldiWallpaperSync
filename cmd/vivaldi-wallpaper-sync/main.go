// Command vivaldi-wallpaper-sync sets Vivaldi's Start Page Daily Image as the
// desktop wallpaper and keeps it in sync.
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"

	"github.com/cmtrapp02/VivaldiWallpaperSync/internal/app"
	"github.com/cmtrapp02/VivaldiWallpaperSync/internal/autostart"
	"github.com/cmtrapp02/VivaldiWallpaperSync/internal/platform"
	"github.com/cmtrapp02/VivaldiWallpaperSync/internal/secrets"
	"github.com/cmtrapp02/VivaldiWallpaperSync/internal/unsplash"
	"github.com/cmtrapp02/VivaldiWallpaperSync/internal/vivaldi"
)

const usage = `vivaldi-wallpaper-sync: set Vivaldi's Daily Image as the desktop wallpaper.

Usage:
  vivaldi-wallpaper-sync [run]       run in the background and keep the wallpaper in sync
  vivaldi-wallpaper-sync --once      sync once, print the result and exit (add --force to re-apply)
  vivaldi-wallpaper-sync status      show what the app sees
  vivaldi-wallpaper-sync install     copy the app to its folder and start it at every logon
  vivaldi-wallpaper-sync uninstall   remove the logon entry and stop the app

Full-resolution images (optional, needs a free Unsplash API access key):
  <key> | vivaldi-wallpaper-sync set-unsplash-key   store the key in the OS credential store
                                                    (on Windows use scripts\set-unsplash-key.ps1)
  vivaldi-wallpaper-sync clear-unsplash-key         remove the stored key
  vivaldi-wallpaper-sync set-resolution <value>     download at least this size, or the largest
                                                    available if the photo is smaller. Values:
                                                    auto (default: cover every monitor), original,
                                                    720p, 1080p, 1440p, 4k, 5k, 8k, or WIDTHxHEIGHT
`

func main() {
	cmd, force, value := "run", false, ""
	args := os.Args[1:]
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch strings.TrimLeft(strings.ToLower(a), "-") {
		case "set-resolution", "resolution":
			cmd = "set-resolution"
			if i+1 < len(args) {
				i++
				value = args[i]
			}
		case "once":
			cmd = "once"
		case "force":
			force = true
		case "run", "status", "install", "uninstall", "set-unsplash-key", "clear-unsplash-key":
			cmd = strings.TrimLeft(strings.ToLower(a), "-")
		case "h", "help":
			cmd = "help"
		default:
			attachConsole()
			fmt.Fprintf(os.Stderr, "unknown argument %q\n\n%s", a, usage)
			os.Exit(2)
		}
	}
	if cmd != "run" {
		attachConsole()
	}

	var err error
	switch cmd {
	case "help":
		fmt.Print(usage)
	case "run":
		err = run()
	case "once":
		err = once(force)
	case "status":
		err = status()
	case "install":
		err = install()
	case "uninstall":
		err = uninstall()
	case "set-resolution":
		err = setResolution(value)
	case "set-unsplash-key":
		err = setUnsplashKey()
	case "clear-unsplash-key":
		if err = secrets.ClearUnsplashKey(); err == nil {
			fmt.Println("Removed the Unsplash access key. The app will use Vivaldi's 1920-wide images.")
		}
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run() error {
	release, ok := singleInstance()
	if !ok {
		return nil // already running
	}
	defer release()
	a, err := app.New(nil)
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	a.Run(ctx)
	return nil
}

func once(force bool) error {
	a, err := app.New(io.Discard)
	if err != nil {
		return err
	}
	msg, err := a.Sync(force)
	if err != nil {
		a.Log.Printf("--once: error: %v", err)
		return err
	}
	a.Log.Printf("--once: %s", msg)
	fmt.Println(msg)
	return nil
}

func status() error {
	a, err := app.New(io.Discard)
	if err != nil {
		return err
	}
	fmt.Println("App folder:     ", a.Dir)
	fmt.Println("Preferences:    ", a.PrefsPath())
	img, err := vivaldi.ReadDailyImage(a.PrefsPath())
	switch {
	case errors.Is(err, vivaldi.ErrDailyImageOff):
		fmt.Println("Daily Image:     off")
	case err != nil:
		fmt.Println("Daily Image:     error:", err)
	default:
		fmt.Println("Daily Image:    ", img.URL)
		if img.AuthorName != "" {
			fmt.Println("Photo by:       ", img.AuthorName)
		}
		if !img.FetchedAt.IsZero() {
			fmt.Println("Fetched by Vivaldi:", img.FetchedAt.Format("2006-01-02 15:04"))
		}
	}
	if data, err := os.ReadFile(filepath.Join(a.Dir, "state.json")); err == nil {
		fmt.Printf("Last applied:    %s", data)
	}
	if _, src := secrets.UnsplashKey(); src != "" {
		fmt.Println("Unsplash key:    set, in the", src)
	} else {
		fmt.Println("Unsplash key:    not set (using Vivaldi's 1920-wide images)")
	}
	res, _ := app.ParseResolution(a.Cfg.Resolution)
	fmt.Println("Resolution:     ", res.Describe())
	fmt.Println("Starts at logon:", autostart.Installed(), "("+autostart.Describe()+")")
	return nil
}

// setResolution saves the resolution setting. The running app picks it up at
// its next check, and re-downloads today's image at the new size.
func setResolution(value string) error {
	if value == "" {
		return errors.New("give a resolution: " + app.PresetNames)
	}
	r, err := app.SetResolution(platform.AppDir(), value)
	if err != nil {
		return err
	}
	fmt.Println("Resolution set to", r.Describe()+".")
	if _, src := secrets.UnsplashKey(); src == "" {
		fmt.Println("Note: this only takes effect with an Unsplash key. Without one, Vivaldi's 1920-wide image is the only size there is.")
	} else {
		fmt.Println("Run with --once to apply it now; the background app will also pick it up within a few minutes.")
	}
	return nil
}

// setUnsplashKey reads the key from standard input, so it never appears on a
// command line or in shell history, stores it, and checks it with one API call.
func setUnsplashKey() error {
	data, err := io.ReadAll(io.LimitReader(os.Stdin, 4096))
	key := strings.TrimSpace(string(data))
	if err != nil || key == "" {
		return errors.New("no key on standard input; pipe it in, e.g. run scripts\\set-unsplash-key.ps1 on Windows")
	}
	if err := secrets.SetUnsplashKey(key); err != nil {
		return fmt.Errorf("store key: %w", err)
	}
	fmt.Println("Stored the Unsplash access key in the OS credential store.")

	a, err := app.New(io.Discard)
	if err != nil {
		return nil
	}
	img, err := vivaldi.ReadDailyImage(a.PrefsPath())
	if err != nil {
		return nil
	}
	if id, ok := unsplash.PhotoIDFromVivaldiURL(img.URL); ok {
		if p, err := unsplash.GetPhoto(key, id); err != nil {
			fmt.Println("Warning: test call failed:", err)
		} else {
			fmt.Printf("Key works. Today's photo is %dx%d at full resolution.\n", p.Width, p.Height)
			fmt.Println("Run with --once --force to apply it now.")
		}
	}
	return nil
}

func install() error {
	self, err := os.Executable()
	if err != nil {
		return err
	}
	if self, err = filepath.EvalSymlinks(self); err != nil {
		return err
	}
	dir := platform.AppDir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	name := "vivaldi-wallpaper-sync"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	dest := filepath.Join(dir, name)
	if !strings.EqualFold(filepath.Clean(self), filepath.Clean(dest)) {
		autostart.Stop()
		if err := copyFile(self, dest); err != nil {
			return fmt.Errorf("copy app to %s: %w", dest, err)
		}
	}
	if err := autostart.Install(dest); err != nil {
		return err
	}
	fmt.Println("Installed to", dest)
	fmt.Println("It starts at every logon via", autostart.Describe(), "and is running now.")
	fmt.Println("Config and log:", dir)
	return nil
}

func uninstall() error {
	if err := autostart.Uninstall(); err != nil {
		return err
	}
	fmt.Println("Removed the logon entry and stopped the app.")
	fmt.Println("Your config, log and saved images are still in", platform.AppDir(), "- delete that folder to remove them.")
	return nil
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	tmp := dst + ".tmp"
	out, err := os.OpenFile(tmp, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o755)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		os.Remove(tmp)
		return err
	}
	if err := out.Close(); err != nil {
		return err
	}
	return os.Rename(tmp, dst)
}
