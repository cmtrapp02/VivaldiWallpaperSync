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
	"github.com/cmtrapp02/VivaldiWallpaperSync/internal/vivaldi"
)

const usage = `vivaldi-wallpaper-sync: set Vivaldi's Daily Image as the desktop wallpaper.

Usage:
  vivaldi-wallpaper-sync [run]       run in the background and keep the wallpaper in sync
  vivaldi-wallpaper-sync --once      sync once, print the result and exit (add --force to re-apply)
  vivaldi-wallpaper-sync status      show what the app sees
  vivaldi-wallpaper-sync install     copy the app to its folder and start it at every logon
  vivaldi-wallpaper-sync uninstall   remove the logon entry and stop the app
`

func main() {
	cmd, force := "run", false
	for _, a := range os.Args[1:] {
		switch strings.TrimLeft(strings.ToLower(a), "-") {
		case "once":
			cmd = "once"
		case "force":
			force = true
		case "run", "status", "install", "uninstall":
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
	fmt.Println("Starts at logon:", autostart.Installed(), "("+autostart.Describe()+")")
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
