package world

import (
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
	"github.com/efritz/lunar-fever/internal/game/world/motes"
)

const (
	// moteBlastReach and moteBlastSpeed are how far from a breach the motes are thrown, and
	// how fast at the wall, in units a second.
	moteBlastReach = float32(constants.TileSize * 4)
	moteBlastSpeed = float32(900)
)

// motesSystem steps the motes of the world, stirs them round the bodies that move, and throws
// them out through a wall that is breached. It runs after the decompression system, so that
// the force on a mote is that of the same update as the force on a body.
type motesSystem struct {
	*World

	// bodies are the bodies that are moving, found again on every update.
	bodies []motes.Disturber
}

func NewMotesSystem(ctx *World) system.System {
	return &motesSystem{World: ctx}
}

func (s *motesSystem) Init() {
	s.WallBreached.Subscribe(s.onWallBreached)
}

// onWallBreached throws the motes round the wall outward.
func (s *motesSystem) onWallBreached(e WallBreachedEvent) {
	from, to := e.Ends()
	s.Motes.Blast(from.Add(to).Divs(2), moteBlastReach, moteBlastSpeed)
}

// findBodies lists every body that is moving, with how far from it motes are stirred.
func (s *motesSystem) findBodies() {
	s.bodies = s.bodies[:0]

	for _, entity := range s.PhysicsCollection.Entities() {
		physicsComponent, ok := s.PhysicsComponentManager.GetComponent(entity)
		if !ok || physicsComponent.Body.Static() {
			continue
		}

		// A body's velocity is in units a millisecond
		body := physicsComponent.Body
		velocity := body.LinearVelocity.Muls(1000)
		if velocity.Len() < motes.WakeSpeed {
			continue
		}

		bound := body.CoverBound()
		s.bodies = append(s.bodies, motes.DisturberOf(body.Position, velocity, bound.Width(), bound.Height()))
	}
}

func (s *motesSystem) Process(elapsedMs int64) {
	dtSec := float32(elapsedMs) / 1000

	s.findBodies()
	s.Motes.Disturb(dtSec, s.bodies)
	s.Motes.Step(dtSec)
}
