# Vivaldi Wallpaper Sync

A small background app that sets Vivaldi's Start Page **Daily Image** as your
desktop wallpaper, and updates it when Vivaldi gets a new one.

Windows 11 is the main target and is tested. macOS and Linux code is in place
behind per-OS files but has not been tested yet.

## How it works

Vivaldi keeps a direct link to the current Daily Image in its profile
`Preferences` file (`vivaldi.themes.unsplash_cache.url`). The app reads that
file (read-only), downloads the image to its own folder and sets it as the
wallpaper. See [docs/vivaldi-daily-image-storage.md](docs/vivaldi-daily-image-storage.md)
for the details, and for what to check if a Vivaldi update changes this.

- Runs once at start, checks whether `Preferences` changed every 30 seconds
  (waiting 10 seconds for Vivaldi to finish writing), and re-checks every
  `pollMinutes` anyway.
- Only downloads and sets the wallpaper when the image actually changes
  (compares the URL, then a SHA-256 of the image).
- If Daily Image is turned off in Vivaldi, the current wallpaper is left alone.
- Never writes to anything in Vivaldi's folders. No admin rights needed.

## Build

Needs [Go](https://go.dev/dl/) 1.27 or later (see `go.mod`).

```powershell
.\build.ps1
```

That builds `dist\vivaldi-wallpaper-sync.exe` with `-H=windowsgui`, so it never
opens a console window. To build by hand, or for other OSes:

```sh
go build -ldflags "-H=windowsgui -s -w" -o dist/vivaldi-wallpaper-sync.exe ./cmd/vivaldi-wallpaper-sync   # Windows
GOOS=darwin GOARCH=arm64 go build -o dist/vivaldi-wallpaper-sync-macos ./cmd/vivaldi-wallpaper-sync       # macOS (Apple silicon)
GOOS=linux  GOARCH=amd64 go build -o dist/vivaldi-wallpaper-sync-linux ./cmd/vivaldi-wallpaper-sync       # Linux
```

Run tests with `go test ./...`.

## Use

```powershell
.\dist\vivaldi-wallpaper-sync.exe --once      # sync once and print the result (add --force to re-apply)
.\dist\vivaldi-wallpaper-sync.exe status      # show what the app sees
.\dist\vivaldi-wallpaper-sync.exe install     # copy to the app folder, start at every logon, start now
.\dist\vivaldi-wallpaper-sync.exe uninstall   # remove the logon entry and stop it
```

On Windows the output of `--once` and `status` can appear just after the
PowerShell prompt returns, because the exe is built without a console.

`install` copies the exe into the app folder and creates a per-user Task
Scheduler task, `VivaldiWallpaperSync`, that runs it at logon with no window.
To update, build again and re-run `install`. `uninstall` leaves your config,
log and saved images; delete the app folder to remove them.

## Full-resolution images (optional)

Vivaldi only serves its Daily Image 1920 pixels wide. With a free Unsplash API
access key, the app instead downloads the original photo through the
[official Unsplash API](https://unsplash.com/documentation), at the
resolution you choose (see below).

1. Sign in at <https://unsplash.com/developers>, choose **New Application**,
   and copy its **Access Key**. The free "demo" tier (50 requests an hour) is
   plenty: the app makes two calls per new image, about once a day.
2. Store the key:
   ```powershell
   .\scripts\set-unsplash-key.ps1
   ```
   It prompts without echoing, stores the key in **Windows Credential Manager**
   (entry `VivaldiWallpaperSync:unsplash-access-key`), and checks it with one
   API call. On macOS/Linux, pipe the key in instead, so it stays out of
   shell history: `read -rs K && printf %s "$K" | vivaldi-wallpaper-sync set-unsplash-key; unset K`
   (it goes to the Keychain or Secret Service).
3. Apply it now with `--once --force`, or wait for the next image.

`clear-unsplash-key` removes the key. For systems without a credential store,
the `VIVALDI_WALLPAPER_UNSPLASH_KEY` environment variable also works.

How the key is kept safe:

- It is never in `config.json`, `state.json`, the log, the repo, a command line
  or shell history. `.gitignore` also blocks `.env`, `*.key`, `*.secret` and `secrets.json`.
- It is only sent to `api.unsplash.com`, in the `Authorization` header.
- If the API fails (bad key, rate limit, network), the app logs it, falls back
  to Vivaldi's copy, and tries the API again for that image at most once an hour.

### Choosing the resolution

```powershell
.\dist\vivaldi-wallpaper-sync.exe set-resolution 1440p
```

The app downloads the smallest copy that is at least that big in both
directions, so it fills the screen without upscaling. If the original photo is
smaller than what you chose, it downloads the original (the largest there is).

| Value | Meaning |
|-------|---------|
| `auto` (default) | Cover every attached monitor (Windows reads real pixel sizes; macOS/Linux can't yet, so they get the original) |
| `original` | Always the largest available |
| `720p`, `1080p`, `1440p`, `4k`, `5k`, `8k` | 1280x720 up to 7680x4320 (`2160p`, `qhd`, `fhd` also work) |
| `WIDTHxHEIGHT` | Any size, e.g. `3440x1440` |

This saves `resolution` in `config.json`. The running app picks it up within a
few minutes and re-downloads today's image at the new size; `--once` applies it
right away. Without an Unsplash key the setting has no effect, since Vivaldi's
1920-wide copy is the only one.

## Files

App folder: `%LOCALAPPDATA%\VivaldiWallpaperSync` on Windows,
`~/Library/Application Support/VivaldiWallpaperSync` on macOS,
`~/.local/share/vivaldi-wallpaper-sync` on Linux.

| File | What it is |
|------|------------|
| `config.json` | Settings (created with defaults on first run) |
| `state.json` | The last image applied |
| `current-<hash>.jpg` | The current wallpaper. The name changes with each image |
| `history/` | The last `keepHistory` images, by date |
| `log.txt` | Log, rotated to `log.txt.old` at 1 MB |

### config.json

```json
{
  "profile": "Default",
  "pollMinutes": 10,
  "wallpaperStyle": "Fill",
  "keepHistory": 7,
  "resolution": "auto"
}
```

- `profile`: Vivaldi profile folder (`Default`, `Profile 1`, ...).
- `wallpaperStyle`: `Fill`, `Fit`, `Stretch`, `Center`, `Tile` or `Span`.
- `keepHistory`: images to keep in `history/`. `0` turns history off.
- `userDataDir` (optional): Vivaldi's user data folder, if not the default.
- `resolution`: see [Choosing the resolution](#choosing-the-resolution).

The running app re-reads `config.json` at each check. Only `pollMinutes` and
`profile` need a restart (`install` again, or log off and on).

## Code layout

| Path | Contents |
|------|----------|
| `cmd/vivaldi-wallpaper-sync` | Command line, single-instance lock, Windows console attach |
| `internal/app` | Config, state, download, sync loop, log (same on every OS) |
| `internal/vivaldi` | Reads the Daily Image from `Preferences` |
| `internal/unsplash` | Optional full-resolution download via the Unsplash API |
| `internal/secrets` | Unsplash key in the OS credential store |
| `internal/display` | Monitor sizes (Windows; other OSes return none yet) |
| `internal/platform` | Per-OS paths for Vivaldi and the app folder |
| `internal/wallpaper` | Sets the wallpaper: `_windows.go`, `_darwin.go`, `_linux.go` |
| `internal/autostart` | Start at logon: Task Scheduler, LaunchAgent, XDG autostart |

Porting to a new OS means filling in the `_<os>.go` files in `wallpaper` and
`autostart`, and the paths in `platform`.
