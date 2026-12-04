package world

import (
	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
	"github.com/efritz/lunar-fever/internal/game/maps"
)

// decompressionSystem lets the air out of a room that a hole has opened to less pressure,
// and pushes the bodies in it toward the hole until the two sides are even. It also puts
// air back, slowly, into a room that is short of it and has no hole in its hull.
//
// An open door lets the air of the two rooms it joins even out, with a burst through it
// while they differ. A shut door holds air.
//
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

	// The doors were opened and shut by the system before this one.
	s.Air.Equalize(s.Rooms, s.TileMap, s.doorOpen, elapsedMs)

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

// doorOpen returns true if the door on an edge of the map is open, which is a body of it
// with its collisions off ([doorOpenerSystem]).
func (s *decompressionSystem) doorOpen(edge maps.EdgeRef) bool {
	for _, entity := range s.edgeBodies[edge] {
		if !s.DoorComponentManager.HasComponent(entity) {
			continue
		}

		if physicsComponent, ok := s.PhysicsComponentManager.GetComponent(entity); ok && physicsComponent.CollisionsDisabled {
			return true
		}
	}

	return false
}
