package audio

import (
	"encoding/binary"
	"errors"
	"fmt"
)

// SampleRate is how many samples a second of every clip has, and what the mixer plays at. A
// sound is not resampled, so a file of another rate is refused.
const SampleRate = 44100

// Clip is a sound, decoded: its samples from -1 to 1, one channel.
type Clip struct {
	samples []float32
}

// Len returns how many samples the clip has.
func (c *Clip) Len() int {
	return len(c.samples)
}

// DecodeWAV reads a WAV file of 16-bit PCM with one channel at SampleRate. A sound has one
// channel because the mixer places it between the speakers itself.
func DecodeWAV(data []byte) (*Clip, error) {
	if len(data) < 12 || string(data[0:4]) != "RIFF" || string(data[8:12]) != "WAVE" {
		return nil, errors.New("not a WAV file")
	}

	var (
		format  []byte
		samples []byte
	)

	// A file is a run of chunks, each with a name and a length, and a chunk is padded to an
	// even length.
	for rest := data[12:]; len(rest) >= 8; {
		name, size := string(rest[0:4]), int(binary.LittleEndian.Uint32(rest[4:8]))
		rest = rest[8:]
		if size > len(rest) {
			return nil, fmt.Errorf("the %q chunk is cut short", name)
		}

		switch name {
		case "fmt ":
			format = rest[:size]
		case "data":
			samples = rest[:size]
		}

		rest = rest[min(len(rest), size+size%2):]
	}

	if len(format) < 16 || samples == nil {
		return nil, errors.New("it has no format or no samples")
	}

	var (
		kind     = binary.LittleEndian.Uint16(format[0:2])
		channels = binary.LittleEndian.Uint16(format[2:4])
		rate     = binary.LittleEndian.Uint32(format[4:8])
		bits     = binary.LittleEndian.Uint16(format[14:16])
	)
	if kind != 1 || bits != 16 {
		return nil, fmt.Errorf("it is not 16-bit PCM (format %d, %d bits)", kind, bits)
	}
	if channels != 1 {
		return nil, fmt.Errorf("it has %d channels, and a sound has one", channels)
	}
	if rate != SampleRate {
		return nil, fmt.Errorf("it is at %d Hz, and a sound is at %d", rate, SampleRate)
	}

	clip := &Clip{samples: make([]float32, len(samples)/2)}
	for i := range clip.samples {
		clip.samples[i] = float32(int16(binary.LittleEndian.Uint16(samples[2*i:]))) / 32768
	}

	return clip, nil
}
