package audio

import (
	"testing"

	coreaudio "github.com/efritz/lunar-fever/internal/engine/core/audio"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestVolumeFromEnv(t *testing.T) {
	t.Run("unset is the default", func(t *testing.T) {
		volume, err := VolumeFromEnv()
		require.NoError(t, err)
		assert.Equal(t, float32(defaultVolume), volume)
	})

	for value, want := range map[string]float32{"0": 0, "0.25": 0.25, "1": 1} {
		t.Run(value, func(t *testing.T) {
			t.Setenv(VolumeEnvVar, value)
			volume, err := VolumeFromEnv()
			require.NoError(t, err)
			assert.Equal(t, want, volume)
		})
	}

	for _, value := range []string{"", "loud", "-0.1", "1.5", "NaN"} {
		t.Run("refuses "+value, func(t *testing.T) {
			t.Setenv(VolumeEnvVar, value)
			_, err := VolumeFromEnv()
			assert.ErrorContains(t, err, VolumeEnvVar)
		})
	}
}

func TestTheZeroContextIsSilent(t *testing.T) {
	var c Context

	assert.NotPanics(t, func() {
		c.Play("breach", coreaudio.Options{Volume: 1})
		c.Close()
	})
}

func TestAContextPlaysThroughItsPlayer(t *testing.T) {
	var recorder coreaudio.Recorder
	c := NewContext(&recorder)

	c.Play("breach", coreaudio.Options{Volume: 0.5, Pan: -1})

	assert.Equal(t, []coreaudio.Played{{Sound: "breach", Options: coreaudio.Options{Volume: 0.5, Pan: -1}}}, recorder.Played)
	assert.NotPanics(t, c.Close, "there is no device to close")
}

type noAssets struct{}

func (noAssets) LoadSound(string) ([]byte, error) { return nil, assert.AnError }

func TestInitContextOpensNoDeviceWhereThereIsNothingToPlayOrNobodyToHear(t *testing.T) {
	c, err := InitContext(Config{})
	require.NoError(t, err)
	assert.Nil(t, c.output, "a game without sounds")

	t.Setenv(VolumeEnvVar, "0")
	c, err = InitContext(Config{Assets: noAssets{}})
	require.NoError(t, err)
	assert.Nil(t, c.output, "a volume of zero")
	assert.NotPanics(t, func() { c.Play("breach", coreaudio.Options{Volume: 1}) })
}

func TestInitContextRefusesAVolumeItCannotUse(t *testing.T) {
	t.Setenv(VolumeEnvVar, "loud")

	_, err := InitContext(Config{Assets: noAssets{}})
	assert.ErrorContains(t, err, VolumeEnvVar)
}
