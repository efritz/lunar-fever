package audio

import (
	"fmt"
	"io"
	"os"
)

// Assets is where a game keeps its sounds.
type Assets interface {
	// LoadSound returns the bytes of the WAV file of a sound, by name.
	LoadSound(name string) ([]byte, error)
}

// MixingPlayer is a Player that has everything but the device: it loads a sound from the
// game's assets the first time it is asked for it, keeps it, and mixes the sounds that are
// playing into one stream (Stream), for whatever has a device to read.
//
// Play is called from the game's thread, and is the one place that touches the files. The
// stream is read from the thread of the device, which the Mixer is safe against.
type MixingPlayer struct {
	assets Assets
	mixer  *Mixer

	// clips are the sounds loaded so far. A sound that failed to load is kept as nil, so that
	// it is reported once and not on every request.
	clips map[Sound]*Clip
}

func NewMixingPlayer(assets Assets) *MixingPlayer {
	return &MixingPlayer{assets: assets, mixer: NewMixer(), clips: map[Sound]*Clip{}}
}

// Play mixes a sound in from the next read of the stream. A sound that cannot be loaded or
// decoded is said on stderr once, and dropped on every request after, and its voice does
// nothing.
func (p *MixingPlayer) Play(sound Sound, options Options) Voice {
	if clip := p.clip(sound); clip != nil {
		return p.mixer.Play(clip, options)
	}

	return noVoice{}
}

// Stream is what is playing, as stereo samples of 16-bit signed integers, little-endian, at
// SampleRate. It never ends: with nothing playing it is silence.
func (p *MixingPlayer) Stream() io.Reader {
	return p.mixer
}

// Playing returns how many sounds are playing.
func (p *MixingPlayer) Playing() int {
	return p.mixer.Playing()
}

func (p *MixingPlayer) clip(sound Sound) *Clip {
	if clip, ok := p.clips[sound]; ok {
		return clip
	}

	clip, err := p.load(sound)
	if err != nil {
		fmt.Fprintf(os.Stderr, "audio: sound %q: %v\n", sound, err)
	}

	p.clips[sound] = clip
	return clip
}

func (p *MixingPlayer) load(sound Sound) (*Clip, error) {
	data, err := p.assets.LoadSound(string(sound))
	if err != nil {
		return nil, err
	}

	return DecodeWAV(data)
}
