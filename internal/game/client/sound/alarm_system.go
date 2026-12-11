package sound

import (
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/core/audio"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
	"github.com/efritz/lunar-fever/internal/game/client"
	"github.com/efritz/lunar-fever/internal/game/maps"
)

const (
	// sirenRange is how far from the middle of the view a raised alarm can still be heard: thirty
	// tiles, further than any other sound, so that it is heard over much of the base.
	sirenRange = float32(30 * constants.TileSize)

	// sirenVolume is how loud a raised alarm is at the middle of the view.
	sirenVolume = 0.5
)

// alarmSystem sounds a siren from the button of each alarm that is raised and within earshot.
// Unlike a cue, a siren is not the answer to an event: it lasts for as long as the alarm is raised,
// and what is heard of it changes as the view moves. So each update it looks at the alarms, starts
// a looping voice for one that is raised and has come into range, tells the voice of each where it
// is now (its volume and pan), and stops one that is reset or has gone out of range. The world
// knows nothing of sound.
//
// It runs in the update and not in a render: the view that a siren follows is moved by an update.
// The mixer ramps a voice from one update's volume to the next, so a siren is smooth between them.
type alarmSystem struct {
	*client.GameContext

	// sounding are the voices of the alarms that are heard, by tile, and update counts how often
	// the alarms have been looked at. The voice of an alarm that was not heard on the last look is
	// the one to stop.
	sounding map[maps.Tile]*siren
	update   int
}

// siren is the voice of an alarm and the last look at which it was heard.
type siren struct {
	voice audio.Voice
	seen  int
}

func NewAlarmSystem(ctx *client.GameContext) system.System {
	return newAlarmSystem(ctx)
}

func newAlarmSystem(ctx *client.GameContext) *alarmSystem {
	return &alarmSystem{GameContext: ctx, sounding: map[maps.Tile]*siren{}}
}

func (s *alarmSystem) Process(int64) {
	s.update++
	listener := hearingFrom(s.GameContext, sirenRange)

	for _, alarm := range s.Alarms() {
		if !alarm.Raised {
			continue
		}

		options := listener.Place(alarm.Button, sirenVolume)
		if options.Volume < inaudible {
			continue
		}

		options.Loop = true

		v, ok := s.sounding[alarm.Tile]
		if !ok {
			v = &siren{voice: s.AudioContext.Play(Siren, options)}
			s.sounding[alarm.Tile] = v
		} else {
			v.voice.Update(options)
		}
		v.seen = s.update
	}

	// What was not heard this time is not heard any more. Deleting from a map while ranging over
	// it is safe, and which is stopped first is no matter.
	for tile, v := range s.sounding {
		if v.seen != s.update {
			v.voice.Stop()
			delete(s.sounding, tile)
		}
	}
}

// Exit stops every siren, which would otherwise go on for as long as the game does.
func (s *alarmSystem) Exit() {
	for tile, v := range s.sounding {
		v.voice.Stop()
		delete(s.sounding, tile)
	}
}
