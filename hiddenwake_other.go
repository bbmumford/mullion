//go:build !((darwin && !ios) || windows)

package mullion

// hiddenWake has nothing to add on Linux: x11backend's eventLoop runs a frame
// for every live window on a frame request whether or not it is mapped, and
// waylandbackend's loop draws a hidden main window on a frame request too, so
// the frame request already drains the queue, while mainthread's GLib wake
// would only pile up idle sources those loops never run. Elsewhere the window
// is never hidden.
func hiddenWake() {}
