//go:build linux && !android

package app

import (
	"fmt"
	"os"
	"sync/atomic"

	"github.com/ebitengine/purego"
)

// ALSA output via purego — no cgo, so the CGO_ENABLED=0 cross-compile
// workflow keeps working (purego's dynamic imports make the binary
// dynamically linked, the same mechanism as the wayland backend's xkbcommon
// path). libasound is dlopen'd lazily inside audioStart, so apps that never
// start audio never touch it. The "default" PCM device routes through
// PipeWire/PulseAudio on modern desktops, which also does any resampling.
//
// The model is a push loop adapting the pull API: a feeder goroutine asks
// audioFill for one chunk at a time and hands it to the (blocking)
// snd_pcm_writei, which self-paces against the device buffer. A device that
// stops taking samples leaves that write blocked, so the pulls stop and the
// shared watchdog opens a new stream with a new feeder.

const (
	sndPcmStreamPlayback      = 0
	sndPcmFormatFloatLE       = 14
	sndPcmAccessRwInterleaved = 3

	alsaLatencyUs   = 30_000 // device buffer target: 30ms
	alsaChunkFrames = 256    // pull granularity: ~5.8ms at 44.1kHz
)

var (
	sndPcmOpen      func(pcm *uintptr, name string, stream int32, mode int32) int32
	sndPcmSetParams func(pcm uintptr, format, access int32, channels, rate uint32, softResample int32, latencyUs uint32) int32
	sndPcmWritei    func(pcm uintptr, buf *float32, frames uint) int
	sndPcmRecover   func(pcm uintptr, err int32, silent int32) int32
	sndPcmClose     func(pcm uintptr) int32
	sndStrerror     func(errnum int32) string
)

// alsaBind binds the ALSA functions above. It is a variable so a test can put
// fakes in their place and drive the backend without libasound or a device.
var alsaBind = bindALSA

func bindALSA() error {
	lib, err := purego.Dlopen("libasound.so.2", purego.RTLD_NOW|purego.RTLD_GLOBAL)
	if err != nil {
		return fmt.Errorf("libasound: %w", err)
	}
	purego.RegisterLibFunc(&sndPcmOpen, lib, "snd_pcm_open")
	purego.RegisterLibFunc(&sndPcmSetParams, lib, "snd_pcm_set_params")
	purego.RegisterLibFunc(&sndPcmWritei, lib, "snd_pcm_writei")
	purego.RegisterLibFunc(&sndPcmRecover, lib, "snd_pcm_recover")
	purego.RegisterLibFunc(&sndPcmClose, lib, "snd_pcm_close")
	purego.RegisterLibFunc(&sndStrerror, lib, "snd_strerror")
	return nil
}

func audioStart(sampleRate int) error {
	if err := alsaBind(); err != nil {
		return err
	}
	alsaRate = sampleRate
	if err := audioRestart(); err != nil {
		return err
	}
	audioNoteFill()
	go audioWatchdog(audioRestart)
	return nil
}

var (
	alsaRate int
	// alsaGen numbers the running stream. A restart moves it on, and a feeder
	// of an older stream stops at its next turn: one whose device stalled
	// inside snd_pcm_writei only gets that turn if the write ever returns.
	alsaGen atomic.Uint64
)

// audioRestart opens a new PCM and starts a feeder for it. The watchdog calls
// it when nothing has pulled samples for a while (the device path died); the
// old stream's feeder closes its own PCM when it next runs, since closing a
// PCM another thread is blocked writing to is not safe.
func audioRestart() error {
	var pcm uintptr
	if rc := sndPcmOpen(&pcm, "default", sndPcmStreamPlayback, 0); rc < 0 {
		return fmt.Errorf("snd_pcm_open: %s", sndStrerror(rc))
	}
	rc := sndPcmSetParams(pcm, sndPcmFormatFloatLE, sndPcmAccessRwInterleaved,
		1, uint32(alsaRate), 1, alsaLatencyUs)
	if rc < 0 {
		sndPcmClose(pcm)
		return fmt.Errorf("snd_pcm_set_params: %s", sndStrerror(rc))
	}
	go alsaFeed(pcm, alsaGen.Add(1), audioFill)
	return nil
}

func alsaFeed(pcm uintptr, gen uint64, fill AudioFillFn) {
	defer sndPcmClose(pcm)
	buf := make([]float32, alsaChunkFrames)
	for alsaGen.Load() == gen {
		fill(buf)
		audioNoteFill()
		pos := 0
		for pos < len(buf) && alsaGen.Load() == gen {
			n := sndPcmWritei(pcm, &buf[pos], uint(len(buf)-pos))
			if n < 0 {
				// underrun (or suspend): recover and rewrite the chunk
				if rec := sndPcmRecover(pcm, int32(n), 1); rec < 0 {
					// The pulls stop, so the watchdog opens a new stream.
					fmt.Fprintf(os.Stderr, "audio: unrecoverable ALSA error: %s\n", sndStrerror(rec))
					return
				}
				continue
			}
			pos += n // mono: one frame per sample
		}
	}
}
