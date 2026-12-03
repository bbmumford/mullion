//go:build windows

package mainthread

// platformQueue reports whether Post has a platform queue here, decided
// without calling Post. A message-only window from user32, which every
// Windows process can load, carries posted calls.
func platformQueue() (bool, string) {
	return true, "user32's message-only window"
}
