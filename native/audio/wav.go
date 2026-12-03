package audio

import (
	"encoding/binary"
	"os"
)

// WriteWAV writes mono float32 samples as a 16-bit PCM WAV file — the audio
// half of the headless-verification story: render through a Mixer without a
// device, write, inspect (or listen).
func WriteWAV(path string, rate int, samples []float32) error {
	le := binary.LittleEndian
	dataLen := uint32(len(samples) * 2)
	b := make([]byte, 0, 44+int(dataLen))
	b = append(b, "RIFF"...)
	b = le.AppendUint32(b, 36+dataLen)
	b = append(b, "WAVEfmt "...)
	b = le.AppendUint32(b, 16)             // fmt chunk size
	b = le.AppendUint16(b, 1)              // PCM
	b = le.AppendUint16(b, 1)              // mono
	b = le.AppendUint32(b, uint32(rate))   // sample rate
	b = le.AppendUint32(b, uint32(rate*2)) // byte rate
	b = le.AppendUint16(b, 2)              // block align
	b = le.AppendUint16(b, 16)             // bits per sample
	b = append(b, "data"...)
	b = le.AppendUint32(b, dataLen)
	for _, s := range samples {
		b = le.AppendUint16(b, uint16(int16(max(-1, min(1, s))*32767)))
	}
	return os.WriteFile(path, b, 0o666)
}
