package world

import (
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
)

// doorOpenerSystem opens each door while a scientist is near it, and shuts it behind them.
// A locked door opens for nobody.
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

		// A door that is locked while it is open stays open for as long as someone stands
		// in it, and does not shut on them.
		wasOpen := component.CollisionsDisabled
		bounds := component.Body.CoverBound()

		collisionsDisabled := false
		for _, entity := range s.ScientistCollection.Entities() {
			scientistPhysicsComponent, ok := s.PhysicsComponentManager.GetComponent(entity)
			if !ok {
				continue
			}

			if locked {
				if wasOpen && bounds.Intersects(scientistPhysicsComponent.Body.CoverBound()) {
					collisionsDisabled = true
					break
				}
			} else if component.Body.Position.Sub(scientistPhysicsComponent.Body.Position).Len() < doorOpeningDistance {
				collisionsDisabled = true
				break
			}
		}

		component.CollisionsDisabled = collisionsDisabled
	}
}
