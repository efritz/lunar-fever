package world

import (
	"fmt"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/maps/rooms"
)

// Stop is a place that a routine takes an npc to, on a tile, and stands it at for a time once it
// has arrived. What it does there besides standing is a later feature of a stop.
type Stop struct {
	// Name is what the stop is called to a player ("stores", "the bay").
	Name string

	// Tile is the tile of the stop. It is a tile and not a point of the mesh: a breach builds the
	// mesh again and may leave a point in a wall, and the point is found when the stop is walked
	// to.
	Tile maps.Tile

	// DwellMs is how long, in game milliseconds, the npc stands at the stop after it has arrived,
	// before the step is done. For a stop with a Task it is counted from when the npc has done it, or
	// was refused.
	DwellMs int64

	// Task is what the npc does at the stop, if it is to work at a thing there and not only stand.
	Task *Task
}

// Task is the work of a stop: an action at the thing that stands on its tile. The things a stop can
// work at are those that are on a tile (a receiving locker or a terminal), and what an npc can be
// told to do at each is what npc.Tell allows.
//
// An npc told to put in or take out with no object named stows what it picked up last and takes
// out the first thing in the locker, which for a body that carries nothing else is its own badge. A
// task that handles one kind of object (ByKind) puts in the object of Kind that the npc carries, in
// the first empty slot, and takes out the first one of Kind that the locker holds, and is refused,
// with no walk, if there is none.
type Task struct {
	Thing  InteractableKind
	Action Action

	Kind   ObjectKind
	ByKind bool
}

// Interactable returns the thing of a task, which is on the tile of the stop.
func (s Stop) Interactable() Interactable {
	return Interactable{Kind: s.Task.Thing, Tile: s.Tile, Position: maps.TileCenter(s.Tile.Row, s.Tile.Col)}
}

// Step is one step of a routine: a stop to go to, or a routine of its own that is held for a
// span of the clock, which is a phase of a schedule. A routine nests as deep as it is made.
type Step struct {
	// Stop is where a step that is not a phase goes.
	Stop Stop

	// Routine is the loop that a phase holds, and SpanMs how much of the world's clock it holds
	// for. Both are zero for a step that is a stop.
	Routine *Routine
	SpanMs  int64
}

// IsPhase returns true for a step that holds a routine of its own.
func (s Step) IsPhase() bool {
	return s.Routine != nil
}

// Routine is a loop of steps that a role keeps: when the last is done the first is next. It has
// no time of its own: a step is taken when it is possible, and nothing is late. A routine whose
// steps are phases is a schedule, and is the only kind that reads the clock.
type Routine struct {
	// Role is the role that keeps it. It is set on the routine a role has, and not on the
	// routines nested inside.
	Role Role

	Steps []Step
}

// RoutineComponent is where a body is in the routine of its role: the cursor. It holds an index
// for each level of nesting, outermost first, and an index too large is taken from the start of
// the steps it is of, so that where a body begins can be said before its routine is known. A
// body that has none past a level is at the first step of the routine it holds.
type RoutineComponent struct {
	Cursor []int

	// Role is the role of the body, when the component was made with it (KnownRole), so that the
	// routine system need not read the badge of each npc in each update, which allocates.
	Role      Role
	KnownRole bool

	// Own is the routine that the body keeps in place of that of its role, if it has one: the
	// auto-pilot of a body that the player left (Autopilot).
	Own *Routine

	// ElapsedMs is how long the body has stood at the step it is at, counted from its arrival.
	ElapsedMs int64

	// The rest is kept by the routine system. Begun is true once the body has been sent to the
	// stop of its step. Target is the point it was sent to, which the pathfinding component of the
	// body points at while the routine is the one that sent it, so that sending it allocates
	// nothing and a body that was sent elsewhere is told by the pointer. StepMs is how long the
	// step has taken, from being begun, and RetryMs how long the body has stood short of the stop
	// since it last was sent.
	Begun bool

	// Retries is how many times the body has been sent to the stop of its step again, short of it.
	// Told is true once the body has been told the work of a step that is about a kind of object,
	// which is done where it is to be done.
	Retries int64
	Told    bool

	// Broken is true while the loop is broken off by an order that was not the routine's, and
	// BrokenMs how long the npc has had no target since. InterruptedMs is how long the routine
	// is held off by an interruption (InterruptRoutine), counted down by the routine system.
	Broken        bool
	BrokenMs      int64
	InterruptedMs int64

	// Taken is how many steps the body has finished, or given up, which a run counts to say how
	// far a body has got.
	Taken   int64
	Target  math.Vector
	StepMs  int64
	RetryMs int64
}

// Next puts the cursor at the step after the one it is at, in the innermost routine, which is the
// first when it was at the last, and starts the step afresh. A cursor that is shorter than the
// routine is deep is made as long as it.
func (c *RoutineComponent) Next(r *Routine) {
	steps, depth := r.Steps, 0

	for {
		if depth >= len(c.Cursor) {
			c.Cursor = append(c.Cursor, 0)
		}

		index := ((c.Cursor[depth] % len(steps)) + len(steps)) % len(steps)
		c.Cursor[depth] = index

		if !steps[index].IsPhase() {
			c.Cursor[depth] = (index + 1) % len(steps)
			break
		}

		steps, depth = steps[index].Routine.Steps, depth+1
	}

	c.Cursor = c.Cursor[:depth+1]
	c.ElapsedMs, c.StepMs, c.RetryMs, c.Begun = 0, 0, 0, false
	c.Retries, c.Told = 0, false
	c.Taken++
}

type RoutineComponentType struct{}

var routineComponentType = RoutineComponentType{}

func (c *RoutineComponent) ComponentType() RoutineComponentType {
	return routineComponentType
}

// NewRoutineComponent returns the component of a body that begins at a step of the first
// level of its routine.
func NewRoutineComponent(startStep int) *RoutineComponent {
	return &RoutineComponent{Cursor: []int{startStep}}
}

// RoutineProblem says what is wrong with a routine that was added to the world.
type RoutineProblem struct {
	Role   Role
	Reason string
}

func (p RoutineProblem) Error() string {
	return fmt.Sprintf("the routine of %s: %s", p.Role.Name(), p.Reason)
}

// AddRoutine gives a role its routine. It returns an error, and adds nothing, if the role has one
// already, the routine has no steps, a stop is on a tile that is not floor, or a step holds a
// routine for no time (or a stop for a span of the clock).
func (w *World) AddRoutine(routine Routine) error {
	if _, ok := w.RoutineOf(routine.Role); ok {
		return RoutineProblem{Role: routine.Role, Reason: "the role has a routine already"}
	}

	if err := w.checkRoutine(routine.Role, routine.Steps); err != nil {
		return err
	}

	w.routines = append(w.routines, routine)

	return nil
}

func (w *World) checkRoutine(role Role, steps []Step) error {
	if len(steps) == 0 {
		return RoutineProblem{Role: role, Reason: "it has no steps"}
	}

	phases := 0
	for _, step := range steps {
		if step.IsPhase() {
			phases++
		}
	}

	if phases != 0 && phases != len(steps) {
		return RoutineProblem{Role: role, Reason: "a routine holds phases or stops, and not both"}
	}

	for _, step := range steps {
		switch {
		case step.IsPhase() && step.SpanMs <= 0:
			return RoutineProblem{Role: role, Reason: "a phase holds its routine for no time"}
		case !step.IsPhase() && step.SpanMs != 0:
			return RoutineProblem{Role: role, Reason: fmt.Sprintf("the stop %q has a span of the clock, which only a phase has", step.Stop.Name)}
		case step.IsPhase():
			if err := w.checkRoutine(role, step.Routine.Steps); err != nil {
				return err
			}
		case !w.TileMap.GetBit(step.Stop.Tile.Row, step.Stop.Tile.Col, maps.FloorBit):
			return RoutineProblem{Role: role, Reason: fmt.Sprintf("the stop %q is on row %d and column %d, which is not floor", step.Stop.Name, step.Stop.Tile.Row, step.Stop.Tile.Col)}
		case step.Stop.Task != nil && !w.thingOn(step.Stop.Task.Thing, step.Stop.Tile):
			return RoutineProblem{Role: role, Reason: fmt.Sprintf("the stop %q works at a thing that is not on row %d and column %d: only a receiving locker or a terminal is", step.Stop.Name, step.Stop.Tile.Row, step.Stop.Tile.Col)}
		}
	}

	return nil
}

// RoutineOf returns the routine that a role keeps, if it keeps one.
func (w *World) RoutineOf(role Role) (*Routine, bool) {
	for i := range w.routines {
		if w.routines[i].Role == role {
			return &w.routines[i], true
		}
	}

	return nil, false
}

// Expected is what a body is expected to be doing: the stop its cursor is at, and the one after
// it.
type Expected struct {
	Role Role

	// Stop is the stop it is at, and Next the one after, which is Stop again for a routine of one.
	Stop Stop
	Next Stop

	// Distance is how far the middle of the body is from the middle of Stop.
	Distance float32
}

// Expectation returns what a scientist is expected to be doing: the stop that the cursor of its
// routine is at. It returns false for a body with no routine, whether it has no role, its role
// keeps none, or it has no component. It is asked of the body the player holds as of any other:
// what a person of that role would be doing is the step they are at.
func Expectation(ctx *World, body entity.Entity) (Expected, bool) {
	component, ok := ctx.RoutineComponentManager.GetComponent(body)
	if !ok {
		return Expected{}, false
	}

	routine, ok := ctx.RoutineFor(body)
	if !ok {
		return Expected{}, false
	}

	role, _ := RoleOf(ctx, body)

	stop, next := routine.at(component.Cursor)

	expected := Expected{Role: role, Stop: stop, Next: next}
	if physicsComponent, ok := ctx.PhysicsComponentManager.GetComponent(body); ok {
		expected.Distance = physicsComponent.Body.Position.Sub(stopPosition(stop)).Len()
	}

	return expected, true
}

// stopPosition is the middle of the tile of a stop.
func stopPosition(stop Stop) math.Vector {
	return maps.TileCenter(stop.Tile.Row, stop.Tile.Col)
}

// at returns the stop that a cursor is at in a routine, and the stop after it in the routine that
// holds that stop: the first stop of the step that follows, going into a phase by its first step.
func (r *Routine) at(cursor []int) (stop, next Stop) {
	steps := r.Steps

	for depth := 0; ; depth++ {
		index := 0
		if depth < len(cursor) {
			index = cursor[depth]
		}

		index = ((index % len(steps)) + len(steps)) % len(steps)
		step := steps[index]

		if !step.IsPhase() {
			return step.Stop, firstStop(steps[(index+1)%len(steps)])
		}

		steps = step.Routine.Steps
	}
}

// firstStop returns where a step begins: its stop, or that of the first step of the routine it holds.
func firstStop(step Step) Stop {
	for step.IsPhase() {
		step = step.Routine.Steps[0]
	}

	return step.Stop
}

// StopNames returns the names of the stops of a routine, in the order of their first
// appearance, which a terminal lists for a role.
func (r *Routine) StopNames() []string {
	var names []string
	seen := map[string]bool{}

	var walk func(steps []Step)
	walk = func(steps []Step) {
		for _, step := range steps {
			switch {
			case step.IsPhase():
				walk(step.Routine.Steps)
			case !seen[step.Stop.Name]:
				seen[step.Stop.Name] = true
				names = append(names, step.Stop.Name)
			}
		}
	}

	walk(r.Steps)

	return names
}

// StopAt returns the stop that a cursor is at in a routine.
func (r *Routine) StopAt(cursor []int) Stop {
	stop, _ := r.at(cursor)
	return stop
}

// thingOn returns true if a thing of a kind that a stop can work at is on a tile.
func (w *World) thingOn(kind InteractableKind, tile maps.Tile) bool {
	switch kind {
	case InteractableLocker:
		for _, locker := range w.lockers {
			if locker.Tile == tile {
				return true
			}
		}

		return false
	case InteractableTerminal:
		return w.terminalOn(tile)
	default:
		return false
	}
}

// Reset puts the cursor at the head of the routine that it is in: the first step of the innermost
// routine, which is where an npc goes on from when its loop was broken off. It does not go back to the
// step that was left, and it does not go to a phase that the clock is not at. A step that was begun
// is not, and the loop is no longer broken.
func (c *RoutineComponent) Reset(r *Routine) {
	steps, depth := r.Steps, 0

	for {
		if depth >= len(c.Cursor) {
			c.Cursor = append(c.Cursor, 0)
		}

		index := ((c.Cursor[depth] % len(steps)) + len(steps)) % len(steps)
		if !steps[index].IsPhase() {
			c.Cursor[depth] = 0
			break
		}

		c.Cursor[depth] = index
		steps, depth = steps[index].Routine.Steps, depth+1
	}

	c.Cursor = c.Cursor[:depth+1]
	c.ElapsedMs, c.StepMs, c.RetryMs, c.Begun = 0, 0, 0, false
	c.Retries, c.Told = 0, false
	c.Broken, c.BrokenMs, c.InterruptedMs = false, 0, 0
}

// InterruptRoutine holds the routine of an npc off for a time, in game milliseconds: it is left
// where it is and is not sent anywhere by it, which is how an npc that is suspicious stops, or an
// alarm takes over, with the routine knowing of neither. When the time is up the routine resets, to
// the head of its loop. It returns false, and does nothing, for an npc that keeps no routine.
func InterruptRoutine(ctx *World, npc entity.Entity, forMs int64) bool {
	component, ok := ctx.RoutineComponentManager.GetComponent(npc)
	if !ok || forMs <= 0 {
		return false
	}

	component.InterruptedMs = forMs

	return true
}

// ResumeRoutine ends an interruption at once, and the routine resets in the next update. It
// returns false for an npc that is not interrupted.
func ResumeRoutine(ctx *World, npc entity.Entity) bool {
	component, ok := ctx.RoutineComponentManager.GetComponent(npc)
	if !ok || component.InterruptedMs <= 0 {
		return false
	}

	component.InterruptedMs = 1

	return true
}

// RoutineInterrupted returns true for an npc whose routine is held off, by an interruption or by
// an order that was not the routine's.
func RoutineInterrupted(ctx *World, npc entity.Entity) bool {
	component, ok := ctx.RoutineComponentManager.GetComponent(npc)
	return ok && (component.InterruptedMs > 0 || component.Broken)
}

// FollowClock puts the cursor in the phase that the clock is at, at each level of a schedule: a
// routine whose steps are phases holds each for its span, and goes round when the last is done. It
// returns true, and has the step begun afresh from the head of the new phase, if the cursor was in
// another. A routine of stops has no phases, and is not moved by the clock.
func (c *RoutineComponent) FollowClock(r *Routine, clock int64) bool {
	steps, depth, offset := r.Steps, 0, clock
	changed := false

	for steps[0].IsPhase() {
		phase, at := phaseAt(steps, offset)

		if depth >= len(c.Cursor) {
			c.Cursor = append(c.Cursor, 0)
		}

		if c.Cursor[depth] != phase {
			c.Cursor[depth] = phase
			c.Cursor = c.Cursor[:depth+1]
			c.ElapsedMs, c.StepMs, c.RetryMs, c.Begun = 0, 0, 0, false
			c.Retries, c.Told = 0, false
			changed = true
		}

		steps, depth, offset = steps[phase].Routine.Steps, depth+1, at
	}

	return changed
}

// phaseAt returns the phase of the steps of a schedule that a time of its loop is in, and how far
// into that phase the time is. Each phase holds for its span, and the loop goes round when the last
// is done.
func phaseAt(steps []Step, offset int64) (int, int64) {
	var period int64
	for _, step := range steps {
		period += step.SpanMs
	}

	at := offset % period
	phase := 0
	for at >= steps[phase].SpanMs {
		at -= steps[phase].SpanMs
		phase++
	}

	return phase, at
}

// LoopAt returns the steps of the loop of stops that a routine holds at a time of the clock: its own
// steps, or, for a schedule, those of the phase the clock is at, at each level. It is where a role
// goes at that time, whoever keeps it and wherever their cursor is.
func (r *Routine) LoopAt(clock int64) []Step {
	steps, offset := r.Steps, clock
	for steps[0].IsPhase() {
		phase, at := phaseAt(steps, offset)
		steps, offset = steps[phase].Routine.Steps, at
	}

	return steps
}

// RoutineFor returns the routine that a body keeps: its own, if it was given one, and otherwise the
// one of its role.
func (w *World) RoutineFor(body entity.Entity) (*Routine, bool) {
	if component, ok := w.RoutineComponentManager.GetComponent(body); ok && component.Own != nil {
		return component.Own, true
	}

	if component, ok := w.RoutineComponentManager.GetComponent(body); ok && component.KnownRole {
		return w.RoutineOf(component.Role)
	}

	role, ok := RoleOf(w, body)
	if !ok {
		return nil, false
	}

	return w.RoutineOf(role)
}

// autopilotReach is how far from where a body is left, in tiles, the stops of its auto-pilot are.
const autopilotReach = 3

// autopilotDwellMs is how long the auto-pilot stands at each of its stops.
const autopilotDwellMs = 4000

// Autopilot returns the routine of a body that the player has left at a point, so that it does not
// stand where it was left: a loop between the tile it is on and up to three tiles of the same room
// three tiles off, in the order east, south, west, north. It is a placeholder, and is data as any
// routine is. It returns false for a point that is in no room, or in a room with no other tile
// that far off, which has nothing to walk between.
func Autopilot(ctx *World, at math.Vector) (Routine, bool) {
	tile := maps.TileAt(at)
	room := ctx.Rooms.At(tile.Row, tile.Col)
	if room == rooms.Outside {
		return Routine{}, false
	}

	routine := Routine{Steps: []Step{{Stop: Stop{Name: "here", Tile: tile, DwellMs: autopilotDwellMs}}}}
	for _, offset := range [][2]int{{0, autopilotReach}, {autopilotReach, 0}, {0, -autopilotReach}, {-autopilotReach, 0}} {
		other := maps.Tile{Row: tile.Row + offset[0], Col: tile.Col + offset[1]}
		if ctx.Rooms.At(other.Row, other.Col) != room || !ctx.TileMap.CanHoldItem(other.Row, other.Col) {
			continue
		}

		routine.Steps = append(routine.Steps, Step{Stop: Stop{Name: "about", Tile: other, DwellMs: autopilotDwellMs}})
	}

	return routine, len(routine.Steps) > 1
}

// GiveAutopilot has a body keep the auto-pilot for where it stands, which is the routine of its
// own and not of its role, and begins it at its first stop. It returns false, and changes
// nothing, if there is none to give (Autopilot).
func GiveAutopilot(ctx *World, body entity.Entity) bool {
	physicsComponent, ok := ctx.PhysicsComponentManager.GetComponent(body)
	if !ok {
		return false
	}

	routine, ok := Autopilot(ctx, physicsComponent.Body.Position)
	if !ok {
		return false
	}

	component, ok := ctx.RoutineComponentManager.GetComponent(body)
	if !ok {
		component = NewRoutineComponent(0)
		ctx.RoutineComponentManager.AddComponent(body, component)
	}

	component.Own = &routine
	component.Reset(&routine)

	return true
}

// TakeAutopilot has a body that the player has entered give up the auto-pilot it had.
func TakeAutopilot(ctx *World, body entity.Entity) {
	if component, ok := ctx.RoutineComponentManager.GetComponent(body); ok && component.Own != nil {
		component.Own = nil
		component.Cursor = component.Cursor[:0]
		component.ElapsedMs, component.StepMs, component.RetryMs, component.Begun = 0, 0, 0, false
		component.Retries, component.Told = 0, false
		component.Broken, component.BrokenMs, component.InterruptedMs = false, 0, 0
	}
}

// heldAt returns where the body the player holds is in its routine, if it is of a role: the step it
// is at and the one after it.
func (w *World) heldAt(role Role) (Expected, bool) {
	held, ok := w.Controlled()
	if !ok {
		return Expected{}, false
	}

	heldRole, ok := RoleOf(w, held)
	if !ok || heldRole != role {
		return Expected{}, false
	}

	return Expectation(w, held)
}

// RoleKept returns the role of a scientist that keeps a routine (which every npc of a role other than
// the scientist's does), without reading its badge, which makes a slice: a drawing asks it for
// each scientist in each frame. A scientist with no routine component is the scientist's.
func RoleKept(ctx *World, scientist entity.Entity) Role {
	component, ok := ctx.RoutineComponentManager.GetComponent(scientist)
	switch {
	case !ok:
		return RoleScientist
	case component.KnownRole:
		return component.Role
	default:
		role, _ := RoleOf(ctx, scientist)
		return role
	}
}
