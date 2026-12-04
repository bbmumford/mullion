//go:build linux && !android

package app

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// fakeALSA stands in for libasound through alsaBind. Each snd_pcm_open gives a
// new handle; a write on a handle passes at a device's pace, or, once the
// handle is stalled, blocks until released, which is how a stream looks when
// its device stops pulling (after a suspend, or a sound server restart).
type fakeALSA struct {
	mu      sync.Mutex
	opens   int
	closed  map[uintptr]bool
	stalled map[uintptr]chan struct{}
}

func (f *fakeALSA) install() {
	sndPcmOpen = func(pcm *uintptr, name string, stream, mode int32) int32 {
		f.mu.Lock()
		f.opens++
		*pcm = uintptr(f.opens)
		f.mu.Unlock()
		return 0
	}
	sndPcmSetParams = func(pcm uintptr, format, access int32, channels, rate uint32, softResample int32, latencyUs uint32) int32 {
		return 0
	}
	sndPcmWritei = func(pcm uintptr, buf *float32, frames uint) int {
		f.mu.Lock()
		stall := f.stalled[pcm]
		f.mu.Unlock()
		if stall != nil {
			<-stall
		}
		time.Sleep(2 * time.Millisecond)
		return int(frames)
	}
	sndPcmRecover = func(pcm uintptr, err, silent int32) int32 { return 0 }
	sndPcmClose = func(pcm uintptr) int32 {
		f.mu.Lock()
		f.closed[pcm] = true
		f.mu.Unlock()
		return 0
	}
	sndStrerror = func(int32) string { return "fake ALSA error" }
}

func (f *fakeALSA) state(pcm uintptr) (opens int, closed bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.opens, f.closed[pcm]
}

// TestLinuxAudioRestartsAStalledStream checks the linux backend's self-healing:
// a stream that keeps pulling is left alone past the watchdog's death limit, a
// stream whose writes stop returning is rebuilt and pulls resume, and the
// stalled stream's feeder, once its write returns, closes its handle instead of
// feeding beside the new one. StartAudio runs once per process, so this is the
// package's only linux StartAudio test.
func TestLinuxAudioRestartsAStalledStream(t *testing.T) {
	f := &fakeALSA{closed: map[uintptr]bool{}, stalled: map[uintptr]chan struct{}{}}
	alsaBind = func() error { f.install(); return nil }
	var fills atomic.Int64
	if err := StartAudio(44100, func(out []float32) { fills.Add(1); clear(out) }); err != nil {
		t.Fatalf("StartAudio: %v", err)
	}

	// The watchdog checks every second and calls a stream dead after 2.5 s
	// without a pull.
	time.Sleep(4 * time.Second)
	if opens, _ := f.state(1); opens != 1 || fills.Load() == 0 {
		t.Fatalf("a stream that keeps pulling: %d opens and %d fills after 4s, want 1 open and fills", opens, fills.Load())
	}

	release := make(chan struct{})
	f.mu.Lock()
	f.stalled[1] = release
	f.mu.Unlock()
	time.Sleep(100 * time.Millisecond)
	base := fills.Load()
	deadline := time.Now().Add(8 * time.Second)
	for {
		opens, _ := f.state(1)
		if opens == 2 && fills.Load() > base+10 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("a stalled stream was not rebuilt within 8s: %d opens, %d fills since the stall", opens, fills.Load()-base)
		}
		time.Sleep(50 * time.Millisecond)
	}

	close(release)
	deadline = time.Now().Add(2 * time.Second)
	for {
		if _, closed := f.state(1); closed {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("the stalled stream's feeder did not close its handle once its write returned")
		}
		time.Sleep(20 * time.Millisecond)
	}
	if opens, _ := f.state(1); opens != 2 {
		t.Errorf("%d opens after the revival, want 2", opens)
	}
}
