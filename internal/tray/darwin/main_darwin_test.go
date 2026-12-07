//go:build darwin

package darwin

import (
	"os"
	"runtime"
	"testing"
)

// AppKit takes some calls, nextEventMatchingMask among them, only on the
// process's main thread, and ends the process when another thread makes them.
// Go runs each test on its own goroutine on whatever thread is free, so the
// main goroutine is held on the main thread (init's LockOSThread keeps main,
// and so TestMain, there) and runs whatever a test hands to onMain, while the
// tests themselves run on another goroutine.
func init() { runtime.LockOSThread() }

var mainCalls = make(chan func())

func TestMain(m *testing.M) {
	done := make(chan int)
	go func() { done <- m.Run() }()
	for {
		select {
		case fn := <-mainCalls:
			fn()
		case code := <-done:
			os.Exit(code)
		}
	}
}

// onMain runs fn on the main thread and returns once it has.
func onMain(fn func()) {
	ran := make(chan struct{})
	mainCalls <- func() {
		defer close(ran)
		fn()
	}
	<-ran
}

// isMainThread asks Foundation whether the calling thread is the main one.
func isMainThread() bool {
	return uintptr(GetClass("NSThread").Send(RegisterSelector("isMainThread")))&0xff != 0
}
