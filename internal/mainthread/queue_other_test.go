//go:build android || js || (!darwin && !windows && !linux)

package mainthread

// platformQueue reports whether Post has a platform queue here: these targets
// have no main-queue primitive, so Post always hands its work to Do.
func platformQueue() (bool, string) {
	return false, "this target has no main-queue primitive"
}
