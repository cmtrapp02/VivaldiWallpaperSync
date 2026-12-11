# How Vivaldi stores the Start Page Daily Image

Findings from Phase 0 discovery, Vivaldi 8.3.4191.57 on Windows 11, profile `Default`.

## Summary

Mechanism **A**: the profile `Preferences` file holds a direct remote URL for the
current Daily Image. Nothing local needs to be resolved; the image is downloaded
from Vivaldi's CDN.

## Where it lives

File: `%LOCALAPPDATA%\Vivaldi\User Data\<profile>\Preferences` (single-line JSON).

### `vivaldi.themes.unsplash_cache` (the current Daily Image)

```json
"unsplash_cache": {
  "authorLink": "https://unsplash.com/@andsmall?utm_source=Vivaldi+Browser&...",
  "authorName": "Andrew Small",
  "originLink": "https://unsplash.com/?utm_source=Vivaldi+Browser&...",
  "originName": "Unsplash",
  "timestamp": 1796942514852,
  "url": "https://downloads.vivaldi.com/background/images/EfhCUc_fjrU-full"
}
```

- `url` is the image. It serves `image/jpeg` (about 160 KB on the day checked).
  The path segment looks like the Unsplash photo ID plus `-full`.
- `timestamp` is Unix milliseconds of when Vivaldi fetched that day's image.
- `authorName` / `authorLink` give the photo credit.

### `vivaldi.themes.system[]` (theme list)

Each theme has `backgroundSource` and `backgroundImage`. A theme using Daily Image has:

```json
"backgroundSource": "UNSPLASH_DAILY_IMAGE",
"backgroundImage": "https://downloads.vivaldi.com/background/images/EfhCUc_fjrU-full"
```

Other themes have `backgroundSource: ""` and a bundled path such as
`/resources/bg_zen-8.jpg`. The UI code (`resources\vivaldi\bundle.js`) uses the
constant `"UNSPLASH_DAILY_IMAGE"` for this source.

## Image sizes

Vivaldi's server has two sizes per photo: `<id>-full` (1920x1280 for a 3:2
photo) and `<id>-regular` (smaller). `-raw`, `-large`, `-hd` and a bare `<id>`
return 404. The `<id>` is the Unsplash photo ID, so the original can be fetched
through the Unsplash API (`GET /photos/<id>`, then `urls.raw` with `w=`). The
unsplash.com website's own download link sits behind a bot-check page, so the
app uses only the API.

## Not used

- `file_mapping.json`: not present in the profile.
- `chrome://vivaldi-data/local-image/...`: not used for Daily Image.
- No local copy of the image was found outside the HTTP cache.

## Open question

The active theme ID was not found in `Preferences`, `Secure Preferences` or
`Local State`. On this machine only one theme (`Vivaldi2` "Dark") uses Daily
Image, so the program treats "some theme has `backgroundSource ==
UNSPLASH_DAILY_IMAGE`" as "Daily Image is on", and takes the URL from
`unsplash_cache.url` (falling back to that theme's `backgroundImage`).

## If a Vivaldi update breaks this

1. Search `Preferences` for `UNSPLASH_DAILY_IMAGE` and `unsplash`.
2. Search `resources\vivaldi\bundle.js` in the install folder for `UNSPLASH_DAILY_IMAGE`.
