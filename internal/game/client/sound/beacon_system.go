package sound

import (
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/core/audio"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
	"github.com/efritz/lunar-fever/internal/game/client"
	"github.com/efritz/lunar-fever/internal/game/world"
)

const (
	// beaconRange is how far from the middle of the view a beacon can still be heard: eight
	// tiles, so that it is a thing to walk toward and not a noise over the whole base.
	beaconRange = float32(8 * constants.TileSize)

	// beaconVolume is how loud a beacon is at the middle of the view.
	beaconVolume = 0.6

	// beaconLowestPitch and beaconHighestPitch are the pitch of its hum at the edge of its
	// range and at the middle of the view: it rises as the listener comes up to it.
	beaconLowestPitch  = 0.85
	beaconHighestPitch = 1.2
)

// beaconSystem hums for each beacon that lies on the floor within earshot. Unlike a cue, a
// hum is not the answer to an event: it lasts for as long as the beacon lies there, and what
// is heard of it changes as the view moves or the beacon is pushed. So each update it looks at
// the beacons, starts a looping voice for one that has come into range, tells the voice of
// each where it is now (its volume, pan, and pitch), and stops one that is picked up or has
// gone out of range. The world announces nothing of it, and knows nothing of sound.
//
// It runs in the update and not in a render: the view that a hum follows is moved by an
// update. The mixer ramps a voice from one update's volume to the next, so a hum is smooth
// between them.
type beaconSystem struct {
	*client.GameContext

	// humming are the voices of the beacons that are heard, by entity id, and update counts
	// how often the beacons have been looked at. The voice of a beacon that was not found on
	// the last look is the one to stop.
	humming map[int64]*hum
	update  int
}

// hum is the voice of a beacon and the last look at which it was found.
type hum struct {
	voice audio.Voice
	seen  int
}

func NewBeaconSystem(ctx *client.GameContext) system.System {
	return newBeaconSystem(ctx)
}

func newBeaconSystem(ctx *client.GameContext) *beaconSystem {
	return &beaconSystem{GameContext: ctx, humming: map[int64]*hum{}}
}

func (s *beaconSystem) Process(int64) {
	s.update++
	listener := hearingFrom(s.GameContext, beaconRange)

	for _, entity := range s.ObjectCollection.Entities() {
		objectComponent, ok := s.ObjectComponentManager.GetComponent(entity)
		if !ok || objectComponent.Kind != world.ObjectBeacon || objectComponent.Carried {
			continue
		}

		// A beacon that is carried has no body, and is not heard.
		physicsComponent, ok := s.PhysicsComponentManager.GetComponent(entity)
		if !ok {
			continue
		}

		position := physicsComponent.Body.Position
		options := listener.Place(position, beaconVolume)
		if options.Volume < inaudible {
			continue
		}

		options.Pitch = beaconLowestPitch + (beaconHighestPitch-beaconLowestPitch)*listener.Closeness(position)
		options.Loop = true

		h, ok := s.humming[entity.ID]
		if !ok {
			h = &hum{voice: s.AudioContext.Play(Hum, options)}
			s.humming[entity.ID] = h
		} else {
			h.voice.Update(options)
		}
		h.seen = s.update
	}

	// What was not found this time is not heard any more. Deleting from a map while ranging
	// over it is safe, and which is stopped first is no matter.
	for id, h := range s.humming {
		if h.seen != s.update {
			h.voice.Stop()
			delete(s.humming, id)
		}
	}
}

// Exit stops every hum, which would otherwise go on for as long as the game does.
func (s *beaconSystem) Exit() {
	for id, h := range s.humming {
		h.voice.Stop()
		delete(s.humming, id)
	}
}
