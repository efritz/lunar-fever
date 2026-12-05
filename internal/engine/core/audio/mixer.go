package audio

import (
	"encoding/binary"
	"math"
	"slices"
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
	voices []*voice

	// sum is the stereo samples being added, kept between reads so that a read does not
	// allocate.
	sum []float32
}

// voice is a clip that is playing: where it has got to, how fast, and how loud it is in each
// speaker. It is the Voice that Play returns, and what it changes is guarded by the lock of
// its mixer, which a read of the mixer holds too.
type voice struct {
	mixer *Mixer
	clip  *Clip
	loop  bool

	// position is where the voice has got to in the clip, in samples and in part of one, and
	// step how far it moves for each sample that is played: the pitch.
	position float64
	step     float64

	// left and right are the gains that the voice is going to, and fadedLeft and fadedRight
	// the gains it has got to, which a read moves toward them across the span it fills.
	left, right           float32
	fadedLeft, fadedRight float32
	ended                 bool
}

func NewMixer() *Mixer {
	return &Mixer{}
}

// gains returns the gain in each speaker for the options of a sound. An equal-power pan keeps
// a sound as loud as it moves across: the two gains are the cosine and sine of a quarter
// turn, so their squares always add up to one.
func gains(options Options) (left, right float32) {
	pan := float64(max(-1, min(1, options.Pan)))
	angle := (pan + 1) * math.Pi / 4
	volume := max(0, options.Volume)

	return volume * float32(math.Cos(angle)), volume * float32(math.Sin(angle))
}

// pitchStep returns how far a voice moves through its clip for each sample it plays.
func pitchStep(options Options) float64 {
	if options.Pitch == 0 {
		return 1
	}

	return float64(max(MinPitch, min(MaxPitch, options.Pitch)))
}

// Play starts a clip, which is mixed in from the next read. The voice it returns changes or
// stops it; it is one that does nothing if the mixer has too many sounds to take another.
func (m *Mixer) Play(clip *Clip, options Options) Voice {
	left, right := gains(options)

	m.mu.Lock()
	defer m.mu.Unlock()

	if len(m.voices) >= maxVoices || len(clip.samples) == 0 {
		return noVoice{}
	}

	v := &voice{
		mixer: m, clip: clip, loop: options.Loop, step: pitchStep(options),
		left: left, right: right, fadedLeft: left, fadedRight: right,
	}
	m.voices = append(m.voices, v)

	return v
}

func (v *voice) Update(options Options) {
	left, right := gains(options)

	v.mixer.mu.Lock()
	defer v.mixer.mu.Unlock()

	if !v.ended {
		v.left, v.right, v.step = left, right, pitchStep(options)
	}
}

func (v *voice) Stop() {
	v.mixer.mu.Lock()
	defer v.mixer.mu.Unlock()

	if !v.ended {
		v.ended = true
		v.mixer.voices = slices.DeleteFunc(v.mixer.voices, func(other *voice) bool { return other == v })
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
		if !v.ended {
			v.mixInto(sum)
		}
		if !v.ended {
			live = append(live, v)
		}
	}
	clear(m.voices[len(live):]) // let go of the voices that ended
	m.voices = live

	for i, s := range sum {
		binary.LittleEndian.PutUint16(buffer[2*i:], uint16(int16(softClip(s)*math.MaxInt16)))
	}

	return 4 * frames, nil
}

// mixInto adds the next frames of the voice to the stereo samples in sum, and marks the voice
// as ended if its clip ran out. Its gains are moved from where the last read left them to
// where they are now, in a straight line across the span, so that a change of volume or pan
// is a ramp and not a step. Between samples of the clip, which a pitch that is not one lands
// on, it takes the line between the two that are either side.
func (v *voice) mixInto(sum []float32) {
	samples := v.clip.samples
	frames := len(sum) / 2

	gainLeft, gainRight := v.fadedLeft, v.fadedRight
	stepLeft := (v.left - gainLeft) / float32(frames)
	stepRight := (v.right - gainRight) / float32(frames)

	for i := range frames {
		index := int(v.position)

		sample := samples[index]
		next := float32(0)
		if index+1 < len(samples) {
			next = samples[index+1]
		} else if v.loop {
			next = samples[0]
		}

		fraction := float32(v.position - float64(index))
		sample += (next - sample) * fraction

		gainLeft += stepLeft
		gainRight += stepRight
		sum[2*i] += sample * gainLeft
		sum[2*i+1] += sample * gainRight

		v.position += v.step
		for v.loop && v.position >= float64(len(samples)) {
			v.position -= float64(len(samples))
		}
		if v.position >= float64(len(samples)) {
			v.ended = true
			break
		}
	}

	v.fadedLeft, v.fadedRight = v.left, v.right
}

// softClip leaves a quiet sample nearly as it was, and bends a loud one toward one without ever
// passing it, so that sounds that pile up are squeezed and not cut off flat.
func softClip(s float32) float32 {
	return float32(math.Tanh(float64(s)))
}
