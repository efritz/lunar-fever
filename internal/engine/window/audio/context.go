// Package audio is how a game plays sounds on the machine it runs on. A Context is what the
// engine hands to every view for it: ask it to Play a sound by name, and it is heard if
// there is anything to hear it on.
//
// What is asked for and how it is mixed are in the audio package of the engine core, which
// needs no device, and is what makes up everything here but the opening of the device.
package audio

import (
	"fmt"
	"math"
	"os"
	"strconv"

	coreaudio "github.com/efritz/lunar-fever/internal/engine/core/audio"
)

// VolumeEnvVar sets the volume of everything the game plays, from 0 to 1. Zero opens no
// device at all, which is what a run that nobody is listening to (a profile) wants.
const VolumeEnvVar = "LUNAR_FEVER_VOLUME"

// defaultVolume is the volume of the device when nothing sets it. A sound is mixed as loud
// as it was recorded, and a speaker is much louder than a game is expected to be.
const defaultVolume = 0.5

// Config is what a game tells the engine about its sounds.
type Config struct {
	// Assets is where sounds are loaded from by name. A game without any leaves it nil, and
	// is silent.
	Assets coreaudio.Assets
}

// Context plays a game's sounds. It is a coreaudio.Player, and its zero value, which a
// context made by hand has, plays nothing: a sound is never the reason that something fails.
//
// The one InitContext makes plays through the output device of the machine, and plays
// nothing where the game has no sounds, the volume is zero, or the machine has no device.
type Context struct {
	player coreaudio.Player
	output *output
}

// InitContext opens the output device and returns a context that plays through it, at the
// volume that VolumeEnvVar asks for. It fails only for a volume that is not a number from 0 to
// 1. A machine without a sound device, or whose device is busy, plays the game without sound:
// that is no reason to refuse to play, so it is said on stderr, once, and the context is
// silent.
func InitContext(config Config) (Context, error) {
	volume, err := VolumeFromEnv()
	if err != nil {
		return Context{}, err
	}

	if config.Assets == nil || volume == 0 {
		return Context{}, nil
	}

	player := coreaudio.NewMixingPlayer(config.Assets)
	output, err := openOutput(player.Stream(), volume)
	if err != nil {
		fmt.Fprintln(os.Stderr, "audio:", err)
		return Context{}, nil
	}

	return Context{player: player, output: output}, nil
}

// NewContext returns a context that plays through a player and opens no device, for a test
// that wants to hear what is asked for (a coreaudio.Recorder).
func NewContext(player coreaudio.Player) Context {
	return Context{player: player}
}

// Play plays a sound. It returns at once and never waits for the sound to end. The voice it
// returns changes or stops the sound, and does nothing where nothing is playing.
func (c Context) Play(sound coreaudio.Sound, options coreaudio.Options) coreaudio.Voice {
	if c.player != nil {
		return c.player.Play(sound, options)
	}

	return coreaudio.Discard{}.Play(sound, options)
}

// Close stops playing. A sound that is playing is cut off.
func (c Context) Close() {
	c.output.close()
}

// VolumeFromEnv returns the volume that VolumeEnvVar asks for, or the default if it is not
// set.
func VolumeFromEnv() (float32, error) {
	value, ok := os.LookupEnv(VolumeEnvVar)
	if !ok {
		return defaultVolume, nil
	}

	volume, err := strconv.ParseFloat(value, 32)
	if err != nil || math.IsNaN(volume) || volume < 0 || volume > 1 {
		return 0, fmt.Errorf("%s must be a number from 0 to 1, not %q", VolumeEnvVar, value)
	}

	return float32(volume), nil
}
