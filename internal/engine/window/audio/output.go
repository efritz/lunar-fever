package audio

import (
	"fmt"
	"io"
	"time"

	"github.com/ebitengine/oto/v3"
	coreaudio "github.com/efritz/lunar-fever/internal/engine/core/audio"
)

// output is the output device of the machine, playing a stream. A process has one, as the
// operating system hands out one context for all of its sound. It is all that is here of
// oto, and nothing else touches it.
type output struct {
	player *oto.Player
}

// bufferSize is how much sound the device holds that has been mixed and not yet played. It
// is how long a sound takes to be heard after it is asked for, and how long the game may
// stall before the device runs dry and clicks.
const bufferSize = 40 * time.Millisecond

// openOutput opens the output device and starts it playing a stream of stereo 16-bit samples
// at coreaudio.SampleRate, at a volume from 0 to 1. It fails when the machine has no device
// to open.
func openOutput(stream io.Reader, volume float32) (*output, error) {
	context, ready, err := oto.NewContext(&oto.NewContextOptions{
		SampleRate:   coreaudio.SampleRate,
		ChannelCount: 2,
		Format:       oto.FormatSignedInt16LE,
		BufferSize:   bufferSize / 2,
	})
	if err != nil {
		return nil, fmt.Errorf("open the sound device: %w", err)
	}
	<-ready

	player := context.NewPlayer(stream)
	player.SetBufferSize(int(bufferSize.Seconds() * coreaudio.SampleRate * 4))
	player.SetVolume(float64(volume))
	player.Play()

	return &output{player: player}, nil
}

// close stops the device playing. The operating system takes it back when the process ends,
// which oto does not ask to be closed for. It does nothing for a context that has none.
func (o *output) close() {
	if o != nil {
		o.player.Pause()
	}
}
