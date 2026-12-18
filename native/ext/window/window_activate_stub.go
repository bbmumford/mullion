//go:build (!darwin && !windows && !linux) || ios

package window

func activatePlatformApp() {}

// hidePlatformMain has nothing to hide: a browser canvas or a mobile app's
// view is the whole application and is always shown.
func hidePlatformMain() {}
