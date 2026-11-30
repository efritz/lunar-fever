package world

import (
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
)

// doorOpenerSystem opens each door while a scientist who is up and on foot is near it, and shuts it behind
// them. A locked door opens for nobody, and no door shuts on a body that is in it.
type doorOpenerSystem struct {
	*World
}

func NewDoorOpenerSystem(ctx *World) system.System {
	return &doorOpenerSystem{World: ctx}
}

// doorOpeningDistance is how near a door a scientist has to be for it to open.
const doorOpeningDistance = 50

func (s *doorOpenerSystem) Process(elapsedMs int64) {
	for _, entity := range s.DoorCollection.Entities() {
		component, ok := s.PhysicsComponentManager.GetComponent(entity)
		if !ok {
			continue
		}

		locked := false
		if doorComponent, ok := s.DoorComponentManager.GetComponent(entity); ok {
			locked = doorComponent.Locked
		}

		// An open door does not shut on a scientist in it, whether the door has been locked
		// since or the scientist has fallen there. One who has fallen beside a door is not on
		// their way through it, and does not hold it open.
		wasOpen := component.CollisionsDisabled
		bounds := component.Body.CoverBound()

		collisionsDisabled := false
		for _, scientist := range s.ScientistCollection.Entities() {
			scientistPhysicsComponent, ok := s.PhysicsComponentManager.GetComponent(scientist)
			if !ok {
				continue
			}

			// A scientist in the rover is not at the door, wherever the rover is
			if _, driving := Driving(s.World, scientist); driving {
				continue
			}

			if wasOpen && bounds.Intersects(scientistPhysicsComponent.Body.CoverBound()) {
				collisionsDisabled = true
				break
			}

			if !locked && !s.Fallen(scientist) && component.Body.Position.Sub(scientistPhysicsComponent.Body.Position).Len() < doorOpeningDistance {
				collisionsDisabled = true
				break
			}
		}

		component.CollisionsDisabled = collisionsDisabled
	}
}
