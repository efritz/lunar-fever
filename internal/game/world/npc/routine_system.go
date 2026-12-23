package npc

import (
	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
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
// An npc that is infected, fallen, or watching, or a robot that flees, is not the routine's, and nor is one that has been
// sent somewhere that the routine did not send it: it is left as it is, and the step is gone on
// with when it has no target again. An npc on an errand (SendOnErrand) is held, and goes on with the
// step it was at, begun afresh, when the errand is over.
type routineSystem struct {
	*world.World
	paths *Components
}

// NewRoutineSystem returns the system that keeps the routines of the npcs.
func NewRoutineSystem(ctx *world.World) system.System {
	return &routineSystem{World: ctx, paths: NewComponents(ctx)}
}

func (s *routineSystem) Process(elapsedMs int64) {
	s.followHeld(elapsedMs)

	for _, e := range s.NpcCollection.Entities() {
		routine, ok := s.RoutineComponentManager.GetComponent(e)
		if !ok || s.Fallen(e) {
			continue
		}

		// An infected npc is the fever's, and keeps no human's loop
		if s.Infected(e) {
			continue
		}

		if _, watching := world.Watching(s.World, e); watching {
			continue
		}

		// A robot that flees is held, and goes on from where it was when it is clear
		if _, fleeing := world.Fleeing(s.World, e); fleeing {
			continue
		}

		keep, ok := s.RoutineFor(e)
		if !ok {
			continue
		}

		path, ok := s.paths.GetComponent(e)
		if !ok {
			continue
		}

		physicsComponent, ok := s.PhysicsComponentManager.GetComponent(e)
		if !ok {
			continue
		}

		// A schedule moves an npc to the phase that the clock is at, and what it was sent to is let go
		if routine.FollowClock(keep, s.Clock()) && path.Target == &routine.Target {
			path.Target = nil
		}

		s.step(e, keep, routine, path, physicsComponent.Body.Position, elapsedMs)
	}
}

// followHeld moves the cursor of the body that the player holds, which the routine does not walk: it
// goes on to the next step when the player has stood at the stop of its step for the dwell, so that
// what a person of its role would be doing now is the step the player is at, and the player may take
// a step at its own time. A stop that is work at a thing is not asked to be done, only to be stood at.
func (s *routineSystem) followHeld(elapsedMs int64) {
	held, ok := s.Controlled()
	if !ok {
		return
	}

	routine, ok := s.RoutineComponentManager.GetComponent(held)
	if !ok || s.Fallen(held) {
		return
	}

	keep, ok := s.RoutineFor(held)
	if !ok {
		return
	}

	physicsComponent, ok := s.PhysicsComponentManager.GetComponent(held)
	if !ok {
		return
	}

	routine.FollowClock(keep, s.Clock())

	stop := keep.StopAt(routine.Cursor)
	if physicsComponent.Body.Position.Sub(maps.TileCenter(stop.Tile.Row, stop.Tile.Col)).Len() > s.Tuning.Routines.AtStopRadius {
		routine.ElapsedMs = 0
		return
	}

	routine.ElapsedMs += elapsedMs
	if routine.ElapsedMs >= stop.DwellMs {
		routine.Next(keep)
	}
}

// step takes one npc through an update of its routine.
func (s *routineSystem) step(npc entity.Entity, keep *world.Routine, routine *world.RoutineComponent, path *PathfindingComponent, position math.Vector, elapsedMs int64) {
	tuning := &s.Tuning.Routines

	// An interruption holds the routine off, and ends in a reset
	if routine.InterruptedMs > 0 {
		routine.InterruptedMs -= elapsedMs
		if routine.InterruptedMs <= 0 {
			s.reset(keep, routine, path)
		}

		return
	}

	// An errand holds the loop, and when it is over the step the npc was at is begun afresh, unless
	// another order took the npc from it, which breaks the loop as any order does
	if path.Errand.Active() {
		routine.Errand, routine.Broken, routine.BrokenMs = true, false, 0
		return
	}

	if routine.Errand {
		routine.Restart()

		if path.Target != nil {
			routine.Broken, routine.BrokenMs = true, 0
			return
		}
	}

	// An order that was not the routine's breaks the loop. Once the npc has no target the routine
	// waits ResumeMs, and then resets, so that it goes on from the head and not from the step it
	// was at: it is not late for anything.
	if s.brokenBy(routine, path) {
		if path.Target == nil {
			routine.BrokenMs += elapsedMs
			if routine.BrokenMs >= tuning.ResumeMs {
				s.reset(keep, routine, path)
			}
		} else {
			routine.BrokenMs = 0
		}

		return
	}

	stop := keep.StopAt(routine.Cursor)
	middle := maps.TileCenter(stop.Tile.Row, stop.Tile.Col)

	if stop.Task != nil {
		s.work(npc, keep, routine, path, stop, position, elapsedMs)
		return
	}

	if !s.approach(keep, routine, path, position, middle, elapsedMs) {
		return
	}

	routine.ElapsedMs += elapsedMs
	if routine.ElapsedMs >= stop.DwellMs {
		routine.Next(keep)
	}
}

// approach takes an npc toward the middle of the stop of its step, and returns true once it is at
// the stop: it has stopped within AtStopRadius of the middle, or has stopped short of it,
// where another body is standing, and has been sent there again SettleRetries times with no nearer
// to go. A step that has taken GiveUpMs is given up, which is not an arrival.
func (s *routineSystem) approach(keep *world.Routine, routine *world.RoutineComponent, path *PathfindingComponent, position, middle math.Vector, elapsedMs int64) bool {
	tuning := &s.Tuning.Routines

	if !routine.Begun {
		routine.Begun = true
		s.send(routine, path, position, middle)
	}

	routine.StepMs += elapsedMs

	if path.Target == nil && position.Sub(middle).Len() <= tuning.AtStopRadius {
		return true
	}

	if routine.StepMs >= tuning.GiveUpMs {
		routine.Next(keep)
		return false
	}

	// The npc has stopped short of the stop, which it could not get nearer to: try again, and
	// settle for where it is when that is the most it can do
	if path.Target == nil {
		routine.RetryMs += elapsedMs
		if routine.RetryMs >= tuning.RetryMs {
			routine.RetryMs = 0

			routine.Retries++
			if routine.Retries >= tuning.SettleRetries {
				return true
			}

			s.send(routine, path, position, middle)
		}
	}

	return false
}

// work takes an npc through a step that is work at a thing: it is told to do it (Tell), which has it
// walk there and ask the world once, and the dwell of the stop is counted once the world has
// answered, whether it did it or refused. A refusal does not hold the loop: the npc stands
// the dwell and goes on, so a handler that finds the locker empty is not stuck at it. An order that
// the npc was taken from (it was sent elsewhere) is told again once it has no target, every
// RetryMs, and the step is given up after GiveUpMs, as any other.
func (s *routineSystem) work(npc entity.Entity, keep *world.Routine, routine *world.RoutineComponent, path *PathfindingComponent, stop world.Stop, position math.Vector, elapsedMs int64) {
	tuning := &s.Tuning.Routines

	// A task that is about a kind of object is walked to first and asked of at the place, where
	// what is there to take or to put in is known, so that a body with nothing to do there still
	// goes
	if stop.Task.ByKind && !routine.Told {
		if s.approach(keep, routine, path, position, maps.TileCenter(stop.Tile.Row, stop.Tile.Col), elapsedMs) {
			routine.Told = true
			s.tell(npc, stop)
		}

		return
	}

	if !routine.Begun {
		routine.Begun = true
		s.tell(npc, stop)
	}

	routine.StepMs += elapsedMs

	switch path.Work.State {
	case WorkDone, WorkRefused:
		routine.ElapsedMs += elapsedMs
		if routine.ElapsedMs >= stop.DwellMs {
			routine.Next(keep)
		}
	case WorkWalking:
		// On its way, and answered at the latest by the work timeout
	default:
		// The order is gone: the npc was sent elsewhere, or could not be told
		if routine.StepMs >= tuning.GiveUpMs {
			routine.Next(keep)
			return
		}

		if path.Target == nil {
			routine.RetryMs += elapsedMs
			if routine.RetryMs >= tuning.RetryMs {
				routine.RetryMs = 0
				s.tell(npc, stop)
			}
		}
	}
}

// tell gives an npc the order of a stop. An order that cannot be given at all (a thing that an npc is
// not told to work at) leaves it with none, and the step is given up in time.
func (s *routineSystem) tell(npc entity.Entity, stop world.Stop) {
	task := stop.Task
	if !task.ByKind || stop.Task.Thing != world.InteractableLocker {
		Tell(s.World, npc, stop.Interactable(), task.Action)
		return
	}

	object, slot, ok := s.handled(npc, stop)
	if ok && TellAtSlot(s.World, npc, stop.Interactable(), task.Action, slot, object) {
		return
	}

	// There is nothing of the kind to work at: refused, with no walk
	if path, ok := s.paths.GetComponent(npc); ok {
		path.Work = Work{State: WorkRefused}
		path.Target = nil
	}
}

// handled returns the object and the slot of a locker that a task of a kind is about: for Put in, the
// object of the kind that the npc carries and the first empty slot, and for Take out, the first
// slot that holds one of the kind.
func (s *routineSystem) handled(npc entity.Entity, stop world.Stop) (entity.Entity, int, bool) {
	task := stop.Task

	switch task.Action {
	case world.ActionStow:
		inventory, ok := s.InventoryComponentManager.GetComponent(npc)
		if !ok {
			return entity.Entity{}, 0, false
		}

		for _, item := range inventory.Carried() {
			if component, ok := s.ObjectComponentManager.GetComponent(item); !ok || component.Kind != task.Kind {
				continue
			}

			for slot, held := range s.LockerSlots(stop.Tile) {
				if !held.Filled {
					return item, slot, true
				}
			}
		}
	case world.ActionRetrieve:
		for slot, held := range s.LockerSlots(stop.Tile) {
			if component, ok := s.ObjectComponentManager.GetComponent(held.Object); held.Filled && ok && component.Kind == task.Kind {
				return held.Object, slot, true
			}
		}
	}

	return entity.Entity{}, 0, false
}

// brokenBy returns true while an order that was not the routine's has the npc: it has a target that
// the routine did not give it (the walk of a work that it began is the routine's), and the loop is broken until it has none.
func (s *routineSystem) brokenBy(routine *world.RoutineComponent, path *PathfindingComponent) bool {
	if routine.Broken {
		return true
	}

	if routine.Begun && path.Target != nil && path.Target != &routine.Target && path.Work.State != WorkWalking {
		routine.Broken, routine.BrokenMs = true, 0
		return true
	}

	return false
}

// reset puts the routine at the head of its loop, and has the npc let go of what it was sent to.
func (s *routineSystem) reset(keep *world.Routine, routine *world.RoutineComponent, path *PathfindingComponent) {
	if path.Target == &routine.Target {
		path.Target = nil
	}

	routine.Reset(keep)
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
