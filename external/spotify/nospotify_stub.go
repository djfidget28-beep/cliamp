//go:build !spotify && !windows

package spotify

import "errors"

// DefaultClientID is empty when Spotify support is disabled.
var DefaultClientID = ""

// SpotifyProvider is a no-op placeholder used when Spotify is excluded from builds.
type SpotifyProvider struct{}

// New returns nil when Spotify support is not included.
func New(_ interface{}, _ string, _ int) *SpotifyProvider { return nil }

// SetAuthURLObserver is a no-op when Spotify support is disabled.
func SetAuthURLObserver(_ func(string)) {}

// CredsPath reports no path when Spotify support is disabled.
func CredsPath() (string, error) { return "", errors.New("spotify support not enabled") }

// DeleteCreds is a no-op and reports nothing removed.
func DeleteCreds() (bool, error) { return false, nil }
