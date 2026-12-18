//go:build linux

package window

import (
	"os"

	"github.com/bbmumford/mullion/native/waylandbackend"
	"github.com/bbmumford/mullion/native/x11backend"
)

// onWayland is the backend app.Run chose: Wayland when a compositor is
// present, X11 otherwise.
var onWayland = os.Getenv("WAYLAND_DISPLAY") != ""

func activatePlatformApp() {
	if onWayland {
		waylandbackend.Activate()
	} else {
		x11backend.Activate()
	}
}

func hidePlatformMain() {
	if onWayland {
		waylandbackend.HideMain()
	} else {
		x11backend.HideMain()
	}
}
