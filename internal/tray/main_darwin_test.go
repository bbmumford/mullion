//go:build darwin

package tray

import (
	"os"
	"runtime"
	"testing"
)

// AppKit builds status items and reads their buttons only on the process's main
// thread. Go runs each test on its own goroutine, so the main goroutine stays
// on the main thread (init's LockOSThread keeps main, and so TestMain, there)
// and runs what a test hands to onMain, while the tests run on another
// goroutine.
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
