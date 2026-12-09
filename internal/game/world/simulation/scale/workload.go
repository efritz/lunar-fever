package scale

import (
	"fmt"
	"hash/fnv"
	"math/rand"

	stdmath "math"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
	"github.com/efritz/lunar-fever/internal/engine/core/physics"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/efritz/lunar-fever/internal/game/world/npc"
)

// behaviors are given to the npcs in turn, as the simulator's -mixed does, so that the
// crowd holds the ones that step around, wait, stand, and push.
var behaviors = []npc.Behavior{
	npc.BehaviorReroute, npc.BehaviorWait, npc.BehaviorReroute,
	npc.BehaviorHold, npc.BehaviorReroute, npc.BehaviorShove,
}

// Workload is a crowd of npcs on a world, each walking to a place and then to another.
type Workload struct {
	ctx     *world.World
	manager *system.Manager
	floors  []math.Vector
	rooms   int
	rng     *rand.Rand
	npcs    []walker

	player    *player
	static    int
	retargets int64

	// routines is true for a workload whose npcs keep a routine, which sends them from stop to
	// stop, and are not sent anywhere by the workload.
	routines bool
	kept     []*world.RoutineComponent
}

// Option changes what a workload is.
type Option func(*options)

type options struct {
	routines bool
}

// WithRoutines makes the npcs freight handlers, each of which keeps the routine of four stops on
// tiles spread over the base, begun at a step of its own by its number, in place of walking to
// places chosen at random. What is measured is then what keeping a routine costs a crowd.
func WithRoutines() Option {
	return func(o *options) { o.routines = true }
}

// routineStops is how many stops the routine of a workload has, spread over the floor of the base.
const routineStops = 4

// walker is an npc and the place it is walking to. Its target is kept here, where the
// npc's pathfinding component points at it, so that sending it somewhere allocates nothing.
type walker struct {
	entity entity.Entity
	body   *physics.Body
	path   *npc.PathfindingComponent
	target math.Vector
	start  math.Vector
}

// Shape says how big a workload is, so that a time can be read against it.
type Shape struct {
	Rooms int
	Tiles int

	// StaticBodies are the walls, doors, and fixtures of the map, and Nodes the polygons of
	// its navigation graph: triangles and doorways.
	StaticBodies int
	Nodes        int

	Npcs int
}

// NewWorkload puts the given number of npcs on a world made over the layout, each on a
// tile of its own and sent to a place chosen by the seed, and returns what steps them. The
// world is given and not made here so that the caller can time making it, which is most of
// what a large base costs before anything moves.
func NewWorkload(ctx *world.World, manager *system.Manager, layout Layout, npcs int, seed int64, opts ...Option) (*Workload, error) {
	var set options
	for _, opt := range opts {
		opt(&set)
	}

	// Two npcs on a tile touch, and a crowd that fills the floor does not walk anywhere.
	if limit := len(layout.Floors) / 2; npcs < 0 || npcs > limit {
		return nil, fmt.Errorf("a base of %d rooms has room for %d npcs, not %d", layout.Rooms, limit, npcs)
	}

	w := &Workload{
		ctx:     ctx,
		manager: manager,
		floors:  layout.Floors,
		rooms:   layout.Rooms,
		rng:     rand.New(rand.NewSource(seed)),
		static:  len(ctx.PhysicsCollection.Entities()),

		routines: set.routines,
	}

	if set.routines {
		routine := world.Routine{Role: world.RoleFreightHandler}
		for i := range routineStops {
			tile := maps.TileAt(layout.Floors[i*len(layout.Floors)/routineStops])
			routine.Steps = append(routine.Steps, world.Step{Stop: world.Stop{Name: fmt.Sprintf("stop %d", i+1), Tile: tile, DwellMs: 4000}})
		}

		if err := ctx.AddRoutine(routine); err != nil {
			return nil, err
		}
	}

	components := npc.NewComponents(ctx)
	w.npcs = make([]walker, 0, npcs)

	for i, floor := range w.rng.Perm(len(layout.Floors))[:npcs] {
		spawn := npc.Spawn{Position: layout.Floors[floor], Behavior: behaviors[i%len(behaviors)]}
		if set.routines {
			spawn.Role, spawn.StartStep = world.RoleFreightHandler, i
		}

		entity := npc.Create(ctx, spawn)

		path, ok := components.GetComponent(entity)
		if !ok {
			return nil, fmt.Errorf("the npc made for tile %d has no pathfinding component", floor)
		}

		physicsComponent, ok := ctx.PhysicsComponentManager.GetComponent(entity)
		if !ok {
			return nil, fmt.Errorf("the npc made for tile %d has no body", floor)
		}

		w.npcs = append(w.npcs, walker{entity: entity, body: physicsComponent.Body, path: path, start: layout.Floors[floor]})

		if set.routines {
			component, ok := ctx.RoutineComponentManager.GetComponent(entity)
			if !ok {
				return nil, fmt.Errorf("the npc made for tile %d has no routine", floor)
			}

			w.kept = append(w.kept, component)
		}
	}

	return w, nil
}

// Step steers the player, if there is one, sends every npc that has nowhere to go to a new
// place, and then runs one step of the update systems, as the simulator does.
func (w *Workload) Step() {
	if w.player != nil {
		w.player.steer(w)
	}

	for i := range w.npcs {
		walker := &w.npcs[i]
		if w.routines || walker.path.Target != nil {
			continue
		}

		walker.target = w.floors[w.rng.Intn(len(w.floors))]
		walker.path.Target = &walker.target
		w.retargets++
	}

	w.manager.Process(constants.StepMs)
}

// Retargets is how many times an npc has been sent somewhere, which says how much walking
// the run did. A run whose npcs are all stuck has few.
func (w *Workload) Retargets() int64 {
	if w.routines {
		var taken int64
		for _, component := range w.kept {
			taken += component.Taken
		}

		return taken
	}

	return w.retargets
}

// Shape returns how big the workload is.
func (w *Workload) Shape() Shape {
	return Shape{
		Rooms:        w.rooms,
		Tiles:        len(w.floors),
		StaticBodies: w.static,
		Nodes:        len(w.ctx.Base.NavigationGraph.Nodes),
		Npcs:         len(w.npcs),
	}
}

// Digest is a hash of where every npc is and how fast it is going, and of how many times
// one has been sent somewhere. Two runs that did the same give the same one, so a change to
// how the update works that moves a single npc changes it. It is the same only on one kind
// of processor: some fuse a multiplication with an addition and some do not.
func (w *Workload) Digest() uint64 {
	h := fnv.New64a()

	write := func(values ...float32) {
		var buf [4]byte
		for _, value := range values {
			bits := stdmath.Float32bits(value)
			buf[0], buf[1], buf[2], buf[3] = byte(bits), byte(bits>>8), byte(bits>>16), byte(bits>>24)
			h.Write(buf[:])
		}
	}

	for _, walker := range w.npcs {
		write(walker.body.Position.X, walker.body.Position.Y, walker.body.LinearVelocity.X, walker.body.LinearVelocity.Y)
	}

	fmt.Fprint(h, w.retargets)

	return h.Sum64()
}
