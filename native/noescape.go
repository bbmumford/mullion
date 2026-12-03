package native

import "unsafe"

// noescape hides a pointer from the compiler's escape analysis. The returned
// pointer is p unchanged, but the compiler can no longer trace it back to the
// original variable, so passing it to an opaque callback does not force the
// pointee onto the heap. Same idiom as the runtime's internal/abi.NoEscape;
// //go:noescape is not an option because that directive only applies to
// functions without a Go body.
//
// The builders (Attrs, AttrsWith, TextStyleWith) use it so the struct under
// construction stays on the caller's stack while setter callbacks mutate it.
// CONTRACT: a setter (AttrsFn / TextStyleFn) must only read/write through its
// argument during the call — storing the pointer anywhere that outlives the
// call leaves a dangling stack pointer, with no compiler or race-detector
// diagnosis.
//
// The pointer goes through x, a uintptr: a value with no pointers in it carries
// no flow in escape analysis, which is what hides p. x's bits are read back as
// a pointer through x's own address rather than by converting the integer,
// because go vet's unsafeptr check refuses any uintptr-to-pointer conversion it
// cannot trace to arithmetic on a pointer in the same expression. The pointee
// is the caller's live variable, and //go:nosplit keeps its stack from moving
// between the two statements.
//
//go:nosplit
//go:nocheckptr
func noescape(p unsafe.Pointer) unsafe.Pointer {
	x := uintptr(p)
	return *(*unsafe.Pointer)(unsafe.Pointer(&x))
}
