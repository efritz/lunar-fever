package world

import (
	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
)

// decompressionSystem lets the air out of a room that a hole has opened to less pressure,
// and pushes the bodies in it toward the hole until the two sides are even. It also puts
// air back, slowly, into a room that is short of it and has no hole in its hull.
//
// A door holds air whether it is open or shut. Letting the air of a room out through an
// open door into a room that has none is still to be done: it wants a burst through the
// portal, for as long as the door is open.
// objectBurstShare is how much of the force of a burst an object feels. An object has
// about a seventh of the mass of a scientist, so at this share it is pushed nearly twice
// as hard for its weight, and nothing in it pushes back as a scientist's legs do: it is
// carried faster and further than they are.
const objectBurstShare = float32(0.25)

type decompressionSystem struct {
	*World
}

func NewDecompressionSystem(ctx *World) system.System {
	return &decompressionSystem{World: ctx}
}

func (s *decompressionSystem) Init() {
	s.WallBreached.Subscribe(s.onWallBreached)

	// A map may come with a hole in its hull already.
	s.Air.VentOpenings(s.Rooms, s.TileMap)
}

func (s *decompressionSystem) onWallBreached(e WallBreachedEvent) {
	s.Air.EdgeOpened(s.Rooms, s.TileMap, e.EdgeRef, e.Sides)
}

func (s *decompressionSystem) Process(elapsedMs int64) {
	// A room that has been sealed fills again, whether or not air is leaving another.
	s.Air.Refill(s.Rooms, elapsedMs)

	if len(s.Bursts) == 0 {
		return
	}

	s.Air.Vent(elapsedMs)

	for _, entity := range s.PhysicsCollection.Entities() {
		physicsComponent, ok := s.PhysicsComponentManager.GetComponent(entity)
		if !ok || physicsComponent.Body.Static() {
			continue
		}

		force := s.PressureForce(physicsComponent.Body.Position)
		if force == (math.Vector{}) {
			continue
		}

		// An object is small, and catches less of the air than a scientist does.
		if s.ObjectComponentManager.HasComponent(entity) {
			force = force.Muls(objectBurstShare)
		}

		physicsComponent.Body.ApplyForce(force)
	}
}
