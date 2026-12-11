// Package secrets keeps the Unsplash access key in the OS credential store
// (Windows Credential Manager, macOS Keychain, Linux Secret Service), so it is
// never written to config.json, the log, or the repo.
package secrets

import (
	"errors"
	"os"
	"strings"

	"github.com/zalando/go-keyring"
)

const (
	service = "VivaldiWallpaperSync"
	user    = "unsplash-access-key"
	// EnvVar overrides the stored key, for systems without a credential store.
	EnvVar = "VIVALDI_WALLPAPER_UNSPLASH_KEY"
)

// UnsplashKey returns the key and where it came from ("" if none is set).
func UnsplashKey() (key, source string) {
	if k := strings.TrimSpace(os.Getenv(EnvVar)); k != "" {
		return k, "environment variable " + EnvVar
	}
	k, err := keyring.Get(service, user)
	if err != nil || strings.TrimSpace(k) == "" {
		return "", ""
	}
	return strings.TrimSpace(k), "OS credential store"
}

// SetUnsplashKey stores the key in the OS credential store.
func SetUnsplashKey(key string) error {
	key = strings.TrimSpace(key)
	if key == "" {
		return errors.New("empty key")
	}
	return keyring.Set(service, user, key)
}

// ClearUnsplashKey removes the stored key. A missing key is not an error.
func ClearUnsplashKey() error {
	if err := keyring.Delete(service, user); err != nil && !errors.Is(err, keyring.ErrNotFound) {
		return err
	}
	return nil
}
