//go:build (!darwin && !windows && !linux) || android || ios

package app

// SetupHidden does nothing here: in a browser the window is the page's canvas,
// and on iOS and Android the application's view is the whole screen, so each
// is shown for as long as the application runs.
func SetupHidden() {}
