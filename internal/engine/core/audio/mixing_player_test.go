package audio

import (
	"encoding/binary"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// countingAssets serves what it has, and counts how often each name is asked for.
type countingAssets struct {
	asked map[string]int
	files map[string][]byte
}

func (a *countingAssets) LoadSound(name string) ([]byte, error) {
	a.asked[name]++
	if data, ok := a.files[name]; ok {
		return data, nil
	}
	return nil, errors.New("no such sound")
}

func TestMixingPlayerLoadsASoundOnceAndDropsOnesItCannotPlay(t *testing.T) {
	assets := &countingAssets{asked: map[string]int{}, files: map[string][]byte{
		"tick":   wav(1, 16, SampleRate, 16384),
		"broken": []byte("junk"),
	}}
	p := NewMixingPlayer(assets)

	p.Play("tick", Options{Volume: 1})
	p.Play("tick", Options{Volume: 1})
	assert.Equal(t, 2, p.Playing())
	assert.Equal(t, 1, assets.asked["tick"], "a sound is read once")

	for range 3 {
		p.Play("missing", Options{Volume: 1})
		p.Play("broken", Options{Volume: 1})
	}
	assert.Equal(t, 2, p.Playing(), "a sound that cannot be loaded plays nothing")
	assert.Equal(t, 1, assets.asked["missing"], "and is not looked for again")
	assert.Equal(t, 1, assets.asked["broken"])
}

func TestMixingPlayerStreamIsWhatIsPlaying(t *testing.T) {
	p := NewMixingPlayer(&countingAssets{asked: map[string]int{}, files: map[string][]byte{
		"tick": wav(1, 16, SampleRate, 16384, 16384),
	}})

	read := func() []byte {
		buffer := make([]byte, 8)
		n, err := p.Stream().Read(buffer)
		require.NoError(t, err)
		require.Equal(t, len(buffer), n)
		return buffer
	}

	assert.Equal(t, make([]byte, 8), read(), "silence, with nothing playing")

	p.Play("tick", Options{Volume: 1, Pan: -1})
	heard := read()
	assert.NotZero(t, int16(binary.LittleEndian.Uint16(heard[0:])), "in the left speaker")
	assert.Zero(t, int16(binary.LittleEndian.Uint16(heard[2:])), "and not the right")
	assert.Zero(t, p.Playing(), "the sound has ended")
}
