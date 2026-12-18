//go:build (darwin && !ios) || windows

package mullion

import "github.com/bbmumford/mullion/internal/mainthread"

// hiddenWake reaches the loop through the platform's own queue: libdispatch's
// main queue under AppKit's loop, a message to mainthread's window under the
// Win32 one. Both run while the Go-drawn window is off screen.
func hiddenWake() { mainthread.Wake() }
