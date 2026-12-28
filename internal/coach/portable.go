//go:build js || ios || android

package coach

// A browser or mobile app cannot launch the desktop CLI. Keep the practice
// tools and the clipboard workflow available without a relay or an API key.
func LocalCodex() AskFunc { return nil }
