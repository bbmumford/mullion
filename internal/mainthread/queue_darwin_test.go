//go:build darwin

package mainthread

// platformQueue reports whether Post has a platform queue here, decided
// without calling Post. libdispatch is part of libSystem, which every darwin
// process links, so its main queue always exists.
func platformQueue() (bool, string) {
	return true, "libdispatch's main queue is part of libSystem"
}
