package simulation

import (
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/efritz/lunar-fever/internal/game/world/level"
)

// RoutineStep is a step that a body of a run took: the stop it was sent to, and when it began it.
type RoutineStep struct {
	Stop    string
	BeganMs int64
}

// RoutineRecord says which steps of its routine a body took, in order, from the first it was at.
type RoutineRecord struct {
	Actor string
	Steps []RoutineStep
}

// routineWatch notes the steps that each body that keeps a routine takes.
type routineWatch struct {
	ctx     *world.World
	actors  []*actorState
	records []RoutineRecord
	taken   []int64
}

func newRoutineWatch(ctx *world.World, actors []*actorState) *routineWatch {
	w := &routineWatch{ctx: ctx, actors: actors, records: make([]RoutineRecord, len(actors)), taken: make([]int64, len(actors))}
	for i, actor := range actors {
		w.records[i].Actor = actor.spec.Name
		w.taken[i] = -1
	}

	return w
}

// watch notes the step each body is at at the end of an update, if it is not the one it was at.
func (w *routineWatch) watch(timeMs int64) {
	for i, actor := range w.actors {
		expected, ok := world.Expectation(w.ctx, actor.entity)
		if !ok {
			continue
		}

		component, ok := w.ctx.RoutineComponentManager.GetComponent(actor.entity)
		if !ok || component.Taken == w.taken[i] {
			continue
		}

		w.taken[i] = component.Taken
		w.records[i].Steps = append(w.records[i].Steps, RoutineStep{Stop: expected.Stop.Name, BeganMs: timeMs})
	}
}

// recordsOf returns what was noted of each body that keeps a routine, in the order of the actors.
func (w *routineWatch) recordsOf() []RoutineRecord {
	var records []RoutineRecord
	for _, record := range w.records {
		if len(record.Steps) > 0 {
			records = append(records, record)
		}
	}

	return records
}

// RoutineScenarios returns the scenarios in which npcs keep the routine of a freight handler on the
// map built by maps.NewTestMap: a loop between a stop in room A and one in room B, one that is begun
// at another step so that two of them are at different stops, and one with a stop that no walk
// reaches, which is given up. They are kept apart from the fixed scenarios for the reason the
// poison scenarios are.
func RoutineScenarios() []Scenario {
	stores := world.Stop{Name: "stores", Tile: maps.Tile{Row: 5, Col: 3}, DwellMs: 2000}
	bay := world.Stop{Name: "the bay", Tile: maps.Tile{Row: 4, Col: 9}, DwellMs: 2000}
	closet := world.Stop{Name: "the closet", Tile: maps.Tile{Row: 11, Col: 1}, DwellMs: 2000}

	handlers := func(stops ...world.Stop) level.Level {
		routine := world.Routine{Role: world.RoleFreightHandler}
		for _, stop := range stops {
			routine.Steps = append(routine.Steps, world.Step{Stop: stop})
		}

		return level.Level{Routines: []world.Routine{routine}}
	}

	handler := func(name string, start world.Stop, step int) Actor {
		return Actor{Name: name, Start: maps.TileCenter(start.Tile.Row, start.Tile.Col), Role: world.RoleFreightHandler, StartStep: step}
	}

	return []Scenario{
		// A handler walks from stores to the bay and back, twice round
		{
			Name: "routine-loop", Start: maps.TileCenter(2, 8), DurationMs: 60000,
			Base:   handlers(stores, bay),
			Others: []Actor{handler("handler", stores, 0)},
		},

		// Two of them, begun at different steps: one goes where the other has come from
		{
			Name: "routine-offset", Start: maps.TileCenter(2, 8), DurationMs: 60000,
			Base:   handlers(stores, bay),
			Others: []Actor{handler("first", stores, 0), handler("second", bay, 1)},
		},

		// A stop in the sealed closet is not reached, and is given up after the time the tuning
		// gives, which the scenario makes short, so the loop goes on to the next
		{
			Name: "routine-unreachable", Start: maps.TileCenter(2, 8), DurationMs: 60000,
			Base:   handlers(stores, closet, bay),
			Setup:  func(ctx *world.World) { ctx.Tuning.Routines.GiveUpMs = 6000 },
			Others: []Actor{handler("handler", stores, 0)},
		},
	}
}

// DeliveryScenarios returns the scenarios in which a freight handler takes a sample case out of the
// receiving locker in room A, stands at the bay in room B, and puts it back, on the map built by
// maps.NewTestMap, and one that begins with nothing to put in. They are run with RoutineScenarios by
// cmd/simulate -routine.
func DeliveryScenarios() []Scenario {
	locker := maps.Tile{Row: 5, Col: 3}
	steps := func() level.Level {
		task := func(action world.Action) *world.Task {
			return &world.Task{Thing: world.InteractableLocker, Action: action, Kind: world.ObjectCase, ByKind: true}
		}

		return level.Level{
			Lockers: []maps.Tile{locker},
			Routines: []world.Routine{{Role: world.RoleFreightHandler, Steps: []world.Step{
				{Stop: world.Stop{Name: "stores", Tile: locker, DwellMs: 1000, Task: task(world.ActionRetrieve)}},
				{Stop: world.Stop{Name: "the bay", Tile: maps.Tile{Row: 4, Col: 9}, DwellMs: 2000}},
				{Stop: world.Stop{Name: "stores", Tile: locker, DwellMs: 1000, Task: task(world.ActionStow)}},
			}}},
		}
	}

	stocked := func(ctx *world.World) { ctx.Stock(locker, world.ObjectCase) }
	handler := func(name string, row, step int) Actor {
		return Actor{Name: name, Start: maps.TileCenter(row, 3), Role: world.RoleFreightHandler, StartStep: step}
	}

	return []Scenario{
		// The case is in the locker at the start, in the handler's hands at the bay, and back
		{
			Name: "routine-delivery", Start: maps.TileCenter(2, 8), DurationMs: 60000,
			Base: steps(), Setup: stocked,
			Others: []Actor{handler("handler", 4, 0)},
		},

		// Begun at the step that puts the case in, with nothing to put: the locker refuses, which does
		// not stall the loop, and the next step takes the case that is there
		{
			Name: "routine-delivery-refused", Start: maps.TileCenter(2, 8), DurationMs: 60000,
			Base: steps(), Setup: stocked,
			Others: []Actor{handler("handler", 4, 2)},
		},
	}
}
