package audio

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// constant returns a clip of n samples that are all the same.
func constant(n int, value float32) *Clip {
	samples := make([]float32, n)
	for i := range samples {
		samples[i] = value
	}
	return clipOf(samples...)
}

// lasts returns how many frames a sound plays for, to the nearest read of one.
func lasts(t *testing.T, clip *Clip, options Options) int {
	t.Helper()

	m := NewMixer()
	m.Play(clip, options)

	for n := 0; n < 1000; n++ {
		frames(t, m, 1)
		if m.Playing() == 0 {
			return n + 1
		}
	}
	return -1
}

func TestPitchPlaysFasterAndSlower(t *testing.T) {
	clip := constant(8, 0.1)

	assert.Equal(t, 8, lasts(t, clip, Options{Volume: 1}))
	assert.Equal(t, 8, lasts(t, clip, Options{Volume: 1, Pitch: 1}), "one is as it was recorded")
	assert.Equal(t, 4, lasts(t, clip, Options{Volume: 1, Pitch: 2}), "an octave up is half as long")
	assert.Equal(t, 16, lasts(t, clip, Options{Volume: 1, Pitch: 0.5}), "and one down twice")
	assert.Equal(t, 2, lasts(t, clip, Options{Volume: 1, Pitch: 100}), "held to the fastest")
	assert.Equal(t, 32, lasts(t, clip, Options{Volume: 1, Pitch: 0.001}), "and the slowest")
}

func TestPitchBlendsBetweenSamples(t *testing.T) {
	m := NewMixer()
	m.Play(clipOf(0, 0.4), Options{Volume: 1, Pan: -1, Pitch: 0.5})

	left, _ := frames(t, m, 3)
	assert.Zero(t, left[0])
	assert.InDelta(t, 0.2*32767, float64(left[1]), 800, "half-way between the two")
	assert.InDelta(t, 0.4*32767, float64(left[2]), 1200)
}

func TestALoopingSoundStartsAgainUntilItIsStopped(t *testing.T) {
	m := NewMixer()
	voice := m.Play(clipOf(0.1, 0.2, 0.3), Options{Volume: 1, Pan: -1, Loop: true})

	left, _ := frames(t, m, 8)
	assert.Equal(t, 1, m.Playing())
	assert.Equal(t, left[0], left[3], "the second time through is the first")
	assert.Equal(t, left[1], left[7])
	assert.NotZero(t, left[5])

	voice.Stop()
	assert.Zero(t, m.Playing())
	left, _ = frames(t, m, 2)
	assert.Equal(t, []int16{0, 0}, left)
}

func TestALoopingSoundJoinsUpWithItselfAtAnyPitch(t *testing.T) {
	m := NewMixer()
	m.Play(constant(3, 0.1), Options{Volume: 1, Pan: -1, Pitch: 4, Loop: true})

	// It moves four samples a frame through a clip of three, so it wraps more than once.
	left, _ := frames(t, m, 50)
	assert.Equal(t, 1, m.Playing())
	for _, sample := range left {
		assert.NotZero(t, sample)
	}
}

func TestUpdateChangesAVoiceAsARampAndNotAStep(t *testing.T) {
	m := NewMixer()
	voice := m.Play(constant(1000, 0.1), Options{Volume: 1, Pan: -1})
	before, _ := frames(t, m, 1)

	voice.Update(Options{Volume: 0, Pan: -1})
	ramp, _ := frames(t, m, 100)
	assert.InDelta(t, before[0], ramp[0], float64(before[0])/50, "begins where it was")
	assert.Zero(t, ramp[99], "and gets there")
	for i := 1; i < len(ramp); i++ {
		assert.LessOrEqual(t, ramp[i], ramp[i-1], "by falling the whole way")
	}

	after, _ := frames(t, m, 10)
	assert.Equal(t, make([]int16, 10), after, "and stays")
	assert.Equal(t, 1, m.Playing(), "a voice at no volume is still playing")
}

func TestUpdateMovesAVoiceBetweenTheSpeakersAndChangesItsPitch(t *testing.T) {
	m := NewMixer()
	voice := m.Play(constant(8, 0.1), Options{Volume: 1, Pan: -1})

	voice.Update(Options{Volume: 1, Pan: 1, Pitch: 2})
	frames(t, m, 1)
	_, right := frames(t, m, 1)
	assert.NotZero(t, right[0], "now in the right speaker")

	frames(t, m, 2)
	assert.Zero(t, m.Playing(), "and playing twice as fast: the eight samples took four frames")
}

func TestAVoiceThatEndedIgnoresWhatItIsToldAndFreesItsPlace(t *testing.T) {
	m := NewMixer()
	voice := m.Play(clipOf(0.1), Options{Volume: 1})
	frames(t, m, 2)
	require.Zero(t, m.Playing())

	voice.Update(Options{Volume: 1})
	voice.Stop()
	voice.Stop()
	left, right := frames(t, m, 2)
	assert.Equal(t, []int16{0, 0}, left)
	assert.Equal(t, []int16{0, 0}, right)
	assert.Zero(t, m.Playing())
}

func TestAVoiceThatStoppedIsNotBroughtBackByUpdate(t *testing.T) {
	m := NewMixer()
	voice := m.Play(constant(100, 0.1), Options{Volume: 1})
	voice.Stop()
	voice.Update(Options{Volume: 1, Pitch: 2})

	left, _ := frames(t, m, 2)
	assert.Equal(t, []int16{0, 0}, left)
}

func TestAMixerThatIsFullHandsBackAVoiceThatDoesNothing(t *testing.T) {
	m := NewMixer()
	for range maxVoices {
		m.Play(constant(10, 0.1), Options{Volume: 1})
	}

	voice := m.Play(constant(10, 0.1), Options{Volume: 1})
	voice.Update(Options{Volume: 1})
	voice.Stop()
	assert.Equal(t, maxVoices, m.Playing())
}

func TestMixerReadAllocatesNothingWithALoopingVoiceThatIsChanged(t *testing.T) {
	m := NewMixer()
	buffer := make([]byte, 4*512)
	voice := m.Play(constant(1000, 0.1), Options{Volume: 1, Loop: true})
	_, _ = m.Read(buffer)

	assert.Zero(t, testing.AllocsPerRun(20, func() {
		voice.Update(Options{Volume: 0.5, Pan: 0.3, Pitch: 1.1})
		_, _ = m.Read(buffer)
	}))
}

func TestMixingPlayerHandsBackAVoiceForASoundThatLoads(t *testing.T) {
	p := NewMixingPlayer(&countingAssets{asked: map[string]int{}, files: map[string][]byte{
		"hum": wav(1, 16, SampleRate, 3000, 3000, 3000),
	}})

	voice := p.Play("hum", Options{Volume: 1, Loop: true})
	assert.Equal(t, 1, p.Playing())
	voice.Stop()
	assert.Zero(t, p.Playing())

	missing := p.Play("missing", Options{Volume: 1})
	missing.Update(Options{Volume: 1})
	missing.Stop()
	assert.Zero(t, p.Playing())
}

func TestRecorderVoicesRecordWhatBecomesOfEachSound(t *testing.T) {
	var r Recorder
	hum := r.Play("hum", Options{Volume: 1, Loop: true})
	r.Play("thud", Options{Volume: 1})

	hum.Update(Options{Volume: 0.5})
	hum.Update(Options{Volume: 0.25})
	hum.Stop()

	assert.Equal(t, []Options{{Volume: 0.5}, {Volume: 0.25}}, r.Played[0].Updates)
	assert.True(t, r.Played[0].Stopped)
	assert.Empty(t, r.Played[1].Updates)
	assert.False(t, r.Played[1].Stopped)

	r.Reset()
	hum.Update(Options{Volume: 1})
	hum.Stop()
	assert.Empty(t, r.Played, "a voice from before the reset adds nothing to what was played since")
}

func TestDiscardHandsBackAVoiceThatDoesNothing(t *testing.T) {
	voice := Discard{}.Play("hum", Options{Volume: 1})
	voice.Update(Options{Volume: 0})
	voice.Stop()
}
