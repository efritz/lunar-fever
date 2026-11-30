package simulation

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/stretchr/testify/assert"
)

// touching returns a track with a frame every hundred milliseconds from zero, each touching
// an obstacle ('o'), another body ('b'), or nothing ('.'), as the letters say in order.
func touching(frames string) Track {
	var track Track
	for i, kind := range frames {
		frame := Frame{TimeMs: int64(i) * 100, Position: math.Vector{X: float32(i)}}
		switch kind {
		case 'o':
			frame.Touching = []string{constants.KindWall}
		case 'b':
			frame.TouchingBodies = []string{"npc-2"}
		}
		track.Frames = append(track.Frames, frame)
	}

	return track
}

func TestContactEpisodes(t *testing.T) {
	at := func(fromMs, toMs int64) ContactEpisode {
		return ContactEpisode{FromMs: fromMs, ToMs: toMs, Center: math.Vector{X: float32(fromMs / 100)}}
	}

	for _, tc := range []struct {
		name     string
		frames   string
		expected []ContactEpisode
	}{
		{"no frames", "", nil},
		{"never touching", "....", nil},
		{"one frame", ".o...", []ContactEpisode{at(100, 100)}},
		{"a run of frames", ".ooo....", []ContactEpisode{at(100, 300)}},
		{"an obstacle and then a body are one episode", ".obb....", []ContactEpisode{at(100, 300)}},
		{"a gap of a quarter of a second does not end an episode", ".o..o....", []ContactEpisode{at(100, 400)}},
		{"a longer gap does", ".o...o....", []ContactEpisode{at(100, 100), at(500, 500)}},
		{"touching from the first frame", "oo....", []ContactEpisode{at(0, 100)}},
		{"still touching at the end", "...oo", []ContactEpisode{at(300, 400)}},
		{"ended just before the run did", "...oo.", []ContactEpisode{at(300, 400)}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.expected, touching(tc.frames).ContactEpisodes())
		})
	}
}
