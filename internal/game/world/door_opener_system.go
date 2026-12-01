package world

import (
	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
)

// doorOpenerSystem opens each door while a scientist who is up and on foot is near it, and shuts it behind
// them. A locked door opens for nobody, and no door shuts on a body that is in it.
type doorOpenerSystem struct {
	*World

	// walkers holds the scientists that a door can open for or stay open for, gathered
	// once an update. It is kept between updates so that gathering them allocates nothing.
	walkers []doorWalker
}

// doorWalker is what a door asks of a scientist who is not in the rover: where they are,
// the bounds of their body, and whether they have fallen.
type doorWalker struct {
	position math.Vector
	bounds   math.Rect
	fallen   bool
}

func NewDoorOpenerSystem(ctx *World) system.System {
	return &doorOpenerSystem{World: ctx}
}

// doorOpeningDistance is how near a door a scientist has to be for it to open.
const doorOpeningDistance = 50

func (s *doorOpenerSystem) Process(elapsedMs int64) {
	s.gatherWalkers()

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
		position := component.Body.Position

		collisionsDisabled := false
		for i := range s.walkers {
			walker := &s.walkers[i]

			if wasOpen && bounds.Intersects(walker.bounds) {
				collisionsDisabled = true
				break
			}

			if !locked && !walker.fallen && position.Sub(walker.position).Len() < doorOpeningDistance {
				collisionsDisabled = true
				break
			}
		}

		component.CollisionsDisabled = collisionsDisabled
	}
}

// gatherWalkers reads what every door asks of the scientists, once for all of the doors:
// each door would otherwise look up the body, the health, and the rover of every scientist
// again.
func (s *doorOpenerSystem) gatherWalkers() {
	s.walkers = s.walkers[:0]

	for _, scientist := range s.ScientistCollection.Entities() {
		physicsComponent, ok := s.PhysicsComponentManager.GetComponent(scientist)
		if !ok {
			continue
		}

		// A scientist in the rover is not at the door, wherever the rover is
		if _, driving := Driving(s.World, scientist); driving {
			continue
		}

		s.walkers = append(s.walkers, doorWalker{
			position: physicsComponent.Body.Position,
			bounds:   physicsComponent.Body.CoverBound(),
			fallen:   s.Fallen(scientist),
		})
	}
}
