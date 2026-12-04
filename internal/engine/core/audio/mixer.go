package audio

import (
	"encoding/binary"
	"math"
	"sync"
)

// maxVoices is how many sounds are played at once. A game that asks for more has the
// further ones dropped, which is better than a mix too loud to tell apart.
const maxVoices = 32

// Mixer adds the sounds that are playing into one stream of stereo samples, for a device to
// read. It is what a device plays through: the game asks it for a sound from its own thread
// and the device reads it from another, so it holds a lock for as long as a read or an
// append takes and no longer.
//
// It never runs out. With nothing playing a read is silence, which keeps a device that
// treats the end of its source as the end of the sound from stopping.
type Mixer struct {
	mu     sync.Mutex
	voices []voice

	// sum is the stereo samples being added, kept between reads so that a read does not
	// allocate.
	sum []float32
}

// voice is a clip that is playing: where it has got to, and how loud it is in each speaker.
type voice struct {
	clip        *Clip
	position    int
	left, right float32
}

func NewMixer() *Mixer {
	return &Mixer{}
}

// Play starts a clip, which is mixed in from the next read.
func (m *Mixer) Play(clip *Clip, options Options) {
	// An equal-power pan keeps a sound as loud as it moves across: the two gains are the
	// cosine and sine of a quarter turn, so their squares always add up to one.
	pan := float64(max(-1, min(1, options.Pan)))
	angle := (pan + 1) * math.Pi / 4
	volume := max(0, options.Volume)

	m.mu.Lock()
	defer m.mu.Unlock()

	if len(m.voices) < maxVoices {
		m.voices = append(m.voices, voice{
			clip:  clip,
			left:  volume * float32(math.Cos(angle)),
			right: volume * float32(math.Sin(angle)),
		})
	}
}

// Playing returns how many sounds are playing.
func (m *Mixer) Playing() int {
	m.mu.Lock()
	defer m.mu.Unlock()

	return len(m.voices)
}

// Read fills a buffer with stereo samples of 16-bit signed integers, little-endian, at
// SampleRate, as a device wants them. It always fills the whole of the buffer it is given,
// less any part of a sample that does not fit.
func (m *Mixer) Read(buffer []byte) (int, error) {
	frames := len(buffer) / 4

	m.mu.Lock()
	defer m.mu.Unlock()

	if cap(m.sum) < 2*frames {
		m.sum = make([]float32, 2*frames)
	}
	sum := m.sum[:2*frames]
	clear(sum)

	live := m.voices[:0]
	for _, v := range m.voices {
		n := min(frames, len(v.clip.samples)-v.position)
		for i, sample := range v.clip.samples[v.position : v.position+n] {
			sum[2*i] += sample * v.left
			sum[2*i+1] += sample * v.right
		}

		v.position += n
		if v.position < len(v.clip.samples) {
			live = append(live, v)
		}
	}
	m.voices = live

	for i, s := range sum {
		binary.LittleEndian.PutUint16(buffer[2*i:], uint16(int16(softClip(s)*math.MaxInt16)))
	}

	return 4 * frames, nil
}

// softClip leaves a quiet sample nearly as it was, and bends a loud one toward one without ever
// passing it, so that sounds that pile up are squeezed and not cut off flat.
func softClip(s float32) float32 {
	return float32(math.Tanh(float64(s)))
}
