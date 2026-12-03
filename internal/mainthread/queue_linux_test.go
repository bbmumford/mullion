//go:build linux && !android

package mainthread

import "github.com/ebitengine/purego"

// platformQueue reports whether Post has a platform queue here, decided
// without calling Post: GLib's idle source exists exactly when the loader can
// open libglib-2.0.so.0, the library linuxIdle binds.
func platformQueue() (bool, string) {
	if _, err := purego.Dlopen("libglib-2.0.so.0", purego.RTLD_LAZY|purego.RTLD_GLOBAL); err != nil {
		return false, "the loader cannot open libglib-2.0.so.0: " + err.Error()
	}
	return true, "the loader opens libglib-2.0.so.0"
}
