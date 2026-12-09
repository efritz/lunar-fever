package npc

import (
	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/world"
)

// routineSystem sends each npc that keeps a routine to the stop of its step, stands it there for
// the dwell of the stop, and goes on to the next step, round the loop. It runs before the
// movement system, so that a target set in an update is walked in it.
//
// An npc is never late: nothing but its own step moves its cursor. A step that cannot be taken is
// tried again every Tuning.Routines.RetryMs while the npc stands short of its stop, and is given
// up after Tuning.Routines.GiveUpMs, so that the loop goes on. It keeps no state of its own: it is
// on the components, and the npcs are walked in the order of the collection.
//
// An npc that is infected, fallen, or watching is not the routine's, and nor is one that has been
// sent somewhere that the routine did not send it: it is left as it is, and the step is gone on
// with when it has no target again.
type routineSystem struct {
	*world.World
	paths *Components
}

// NewRoutineSystem returns the system that keeps the routines of the npcs.
func NewRoutineSystem(ctx *world.World) system.System {
	return &routineSystem{World: ctx, paths: NewComponents(ctx)}
}

func (s *routineSystem) Process(elapsedMs int64) {
	for _, entity := range s.NpcCollection.Entities() {
		routine, ok := s.RoutineComponentManager.GetComponent(entity)
		if !ok || s.Fallen(entity) || s.Infected(entity) {
			continue
		}

		if _, watching := world.Watching(s.World, entity); watching {
			continue
		}

		role, ok := world.RoleOf(s.World, entity)
		if !ok {
			continue
		}

		keep, ok := s.RoutineOf(role)
		if !ok {
			continue
		}

		path, ok := s.paths.GetComponent(entity)
		if !ok {
			continue
		}

		physicsComponent, ok := s.PhysicsComponentManager.GetComponent(entity)
		if !ok {
			continue
		}

		s.step(keep, routine, path, physicsComponent.Body.Position, elapsedMs)
	}
}

// step takes one npc through an update of its routine.
func (s *routineSystem) step(keep *world.Routine, routine *world.RoutineComponent, path *PathfindingComponent, position math.Vector, elapsedMs int64) {
	stop := keep.StopAt(routine.Cursor)
	middle := maps.TileCenter(stop.Tile.Row, stop.Tile.Col)
	tuning := &s.Tuning.Routines

	if !routine.Begun {
		routine.Begun = true
		s.send(routine, path, position, middle)
	}

	// An npc that was sent elsewhere is left where it is going
	if path.Target != nil && path.Target != &routine.Target {
		return
	}

	routine.StepMs += elapsedMs

	if path.Target == nil && position.Sub(middle).Len() <= tuning.AtStopRadius {
		routine.ElapsedMs += elapsedMs
		if routine.ElapsedMs >= stop.DwellMs {
			routine.Next(keep)
		}

		return
	}

	if routine.StepMs >= tuning.GiveUpMs {
		routine.Next(keep)
		return
	}

	// The npc has stopped short of the stop, which it could not get nearer to: try again
	if path.Target == nil {
		routine.RetryMs += elapsedMs
		if routine.RetryMs >= tuning.RetryMs {
			routine.RetryMs = 0
			s.send(routine, path, position, middle)
		}
	}
}

// send sends the npc to the middle of a stop, by the point that the routine keeps for it. An npc
// that is there already is not sent: the movement system ends a walk only when it has made one,
// so a target that is under the npc's feet would never be cleared, and it would never be
// at the stop.
func (s *routineSystem) send(routine *world.RoutineComponent, path *PathfindingComponent, position, middle math.Vector) {
	routine.Target = middle
	if position.Sub(middle).Len() < s.Tuning.Steering.ArrivalRadius {
		return
	}

	path.Target = &routine.Target
}
