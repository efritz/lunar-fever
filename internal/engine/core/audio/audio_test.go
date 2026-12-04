package audio

import (
	"encoding/binary"
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRecorderRemembersWhatItWasAskedToPlayInOrder(t *testing.T) {
	var r Recorder
	r.Play("breach", Options{Volume: 1})
	r.Play("thud", Options{Volume: 0.5, Pan: -1})

	assert.Equal(t, []Sound{"breach", "thud"}, r.Sounds())
	assert.Equal(t, Played{Sound: "thud", Options: Options{Volume: 0.5, Pan: -1}}, r.Played[1])

	r.Reset()
	assert.Empty(t, r.Played)
}

func TestListenerPlace(t *testing.T) {
	l := Listener{Position: math.Vector{X: 100, Y: 100}, Range: 1000, PanRange: 500}

	tests := []struct {
		name   string
		source math.Vector
		volume float32
		pan    float32
	}{
		{"at the listener", math.Vector{X: 100, Y: 100}, 1, 0},
		{"to the right", math.Vector{X: 350, Y: 100}, 0.5625, 0.5}, // (1 - 250/1000)^2
		{"to the left, and fully panned", math.Vector{X: -400, Y: 100}, 0.25, -1},
		{"above makes no difference to the pan", math.Vector{X: 100, Y: -400}, 0.25, 0},
		{"at the range", math.Vector{X: 1100, Y: 100}, 0, 1},
		{"beyond the range", math.Vector{X: 5000, Y: 5000}, 0, 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := l.Place(tt.source, 1)
			assert.InDelta(t, tt.volume, got.Volume, 1e-4)
			assert.InDelta(t, tt.pan, got.Pan, 1e-4)
		})
	}

	assert.InDelta(t, 0.2, l.Place(l.Position, 0.2).Volume, 1e-6, "the volume at the feet is the one asked for")
}

// wav returns a WAV file, laid out as the generator writes it.
func wav(channels, bits uint16, rate uint32, samples ...int16) []byte {
	var data []byte
	for _, s := range samples {
		data = binary.LittleEndian.AppendUint16(data, uint16(s))
	}

	file := []byte("RIFF")
	file = binary.LittleEndian.AppendUint32(file, uint32(36+len(data)))
	file = append(file, "WAVEfmt "...)
	file = binary.LittleEndian.AppendUint32(file, 16)
	file = binary.LittleEndian.AppendUint16(file, 1)
	file = binary.LittleEndian.AppendUint16(file, channels)
	file = binary.LittleEndian.AppendUint32(file, rate)
	file = binary.LittleEndian.AppendUint32(file, rate*uint32(channels)*uint32(bits)/8)
	file = binary.LittleEndian.AppendUint16(file, channels*bits/8)
	file = binary.LittleEndian.AppendUint16(file, bits)
	file = append(file, "data"...)
	file = binary.LittleEndian.AppendUint32(file, uint32(len(data)))
	return append(file, data...)
}

func TestDecodeWAV(t *testing.T) {
	clip, err := DecodeWAV(wav(1, 16, SampleRate, 0, 16384, -16384, -32768))
	require.NoError(t, err)
	assert.Equal(t, []float32{0, 0.5, -0.5, -1}, clip.samples)
	assert.Equal(t, 4, clip.Len())
}

func TestDecodeWAVSkipsChunksItDoesNotKnow(t *testing.T) {
	file := wav(1, 16, SampleRate, 16384)

	// A LIST chunk of odd length, which is followed by a pad byte, between the format and the data.
	list := append([]byte("LIST"), 3, 0, 0, 0, 'a', 'b', 'c', 0)
	file = append(file[:36:36], append(list, file[36:]...)...)

	clip, err := DecodeWAV(file)
	require.NoError(t, err)
	assert.Equal(t, []float32{0.5}, clip.samples)
}

func TestDecodeWAVRefuses(t *testing.T) {
	tests := []struct {
		name string
		data []byte
		err  string
	}{
		{"something else", []byte("not a sound at all"), "not a WAV"},
		{"nothing", nil, "not a WAV"},
		{"two channels", wav(2, 16, SampleRate, 0, 0), "2 channels"},
		{"eight bits", wav(1, 8, SampleRate, 0), "not 16-bit"},
		{"another rate", wav(1, 16, 22050, 0), "22050 Hz"},
		{"cut short", wav(1, 16, SampleRate, 1, 2, 3)[:46], "cut short"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := DecodeWAV(tt.data)
			require.Error(t, err)
			assert.Contains(t, err.Error(), tt.err)
		})
	}
}

func clipOf(samples ...float32) *Clip { return &Clip{samples: samples} }

// frames reads n stereo samples from a mixer and returns them as left and right.
func frames(t *testing.T, m *Mixer, n int) (left, right []int16) {
	t.Helper()

	buffer := make([]byte, 4*n)
	read, err := m.Read(buffer)
	require.NoError(t, err)
	require.Equal(t, len(buffer), read)

	for i := range n {
		left = append(left, int16(binary.LittleEndian.Uint16(buffer[4*i:])))
		right = append(right, int16(binary.LittleEndian.Uint16(buffer[4*i+2:])))
	}
	return left, right
}

func TestMixerIsSilentWithNothingPlaying(t *testing.T) {
	left, right := frames(t, NewMixer(), 8)
	assert.Equal(t, make([]int16, 8), left)
	assert.Equal(t, make([]int16, 8), right)
}

func TestMixerPansBetweenTheSpeakersAtEqualPower(t *testing.T) {
	for _, tt := range []struct {
		pan         float32
		left, right bool
	}{{-1, true, false}, {1, false, true}, {0, true, true}} {
		m := NewMixer()
		m.Play(clipOf(0.2, 0.2), Options{Volume: 1, Pan: tt.pan})
		left, right := frames(t, m, 2)

		assert.Equal(t, tt.left, left[0] != 0, "left at pan %v", tt.pan)
		assert.Equal(t, tt.right, right[0] != 0, "right at pan %v", tt.pan)
	}

	// In the middle each speaker has 1/sqrt(2) of the sound, which tanh brings down a little.
	m := NewMixer()
	m.Play(clipOf(0.1), Options{Volume: 1})
	left, right := frames(t, m, 1)
	assert.Equal(t, left[0], right[0])
	assert.InDelta(t, 0.0707*32767, float64(left[0]), 40)
}

func TestMixerScalesByVolumeAndRefusesANegativeOne(t *testing.T) {
	m := NewMixer()
	m.Play(clipOf(0.2), Options{Volume: 0, Pan: -1})
	m.Play(clipOf(0.2), Options{Volume: -3, Pan: -1})
	left, _ := frames(t, m, 1)
	assert.Zero(t, left[0])
}

func TestMixerAddsSoundsAndDropsThemWhenTheyEnd(t *testing.T) {
	m := NewMixer()
	m.Play(clipOf(0.1, 0.1, 0.1), Options{Volume: 1, Pan: -1})
	m.Play(clipOf(0.1), Options{Volume: 1, Pan: -1})
	assert.Equal(t, 2, m.Playing())

	left, _ := frames(t, m, 4)
	assert.Greater(t, left[0], left[1], "two sounds are louder than one")
	assert.Equal(t, left[1], left[2], "the short one has ended")
	assert.Zero(t, left[3], "and then so has the long one")
	assert.Zero(t, m.Playing())

	// A sound that is started while another is half-way through begins from its own start.
	m.Play(clipOf(0.1, 0.2), Options{Volume: 1, Pan: -1})
	left, _ = frames(t, m, 1)
	assert.NotZero(t, left[0])
	left, _ = frames(t, m, 1)
	assert.Greater(t, left[0], int16(0))
	assert.Zero(t, m.Playing())
}

func TestMixerContinuesASoundAcrossReads(t *testing.T) {
	m := NewMixer()
	m.Play(clipOf(0.1, 0.2, 0.3), Options{Volume: 1, Pan: -1})

	first, _ := frames(t, m, 2)
	second, _ := frames(t, m, 2)
	assert.Less(t, first[0], first[1])
	assert.Greater(t, second[0], first[1])
	assert.Zero(t, second[1])
}

func TestMixerNeverClipsFlat(t *testing.T) {
	m := NewMixer()
	for range 3 {
		m.Play(clipOf(1, 0.9), Options{Volume: 1, Pan: -1})
	}

	left, _ := frames(t, m, 2)
	assert.Less(t, left[0], int16(32767))
	assert.Greater(t, left[0], left[1], "a louder sample is still louder")
}

func TestMixerLimitsHowManySoundsPlayAtOnce(t *testing.T) {
	m := NewMixer()
	for range 2 * maxVoices {
		m.Play(clipOf(0.1), Options{Volume: 1})
	}
	assert.Equal(t, maxVoices, m.Playing())
}

func TestMixerReadAllocatesNothingOnceWarm(t *testing.T) {
	m := NewMixer()
	buffer := make([]byte, 4*512)
	clip := clipOf(make([]float32, 100000)...)

	m.Play(clip, Options{Volume: 1})
	_, _ = m.Read(buffer)

	assert.Zero(t, testing.AllocsPerRun(20, func() { _, _ = m.Read(buffer) }))
}
