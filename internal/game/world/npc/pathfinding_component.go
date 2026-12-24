package npc

import (
	"slices"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/game/maps/navmesh"
	"github.com/efritz/lunar-fever/internal/game/maps/rooms"
	"github.com/efritz/lunar-fever/internal/game/world"
)

// PathfindingComponent is what an npc knows about where it is going. Target, Behavior, and
// Patience are set from outside (a patience of zero is the default of the world's tuning). The rest is kept by the movement system: how the npc is
// getting on (Progress), and what it has decided along the way.
type PathfindingComponent struct {
	Target *math.Vector

	// CanEnter says which rooms the npc may go into, or is nil for one that may go
	// anywhere. Its way to its target keeps out of the rooms it may not enter, and it gives
	// up a target that it cannot reach without them. It may always leave the room it is in.
	CanEnter  func(rooms.ID) bool
	Waypoints []math.Vector
	Behavior  Behavior

	// Through is true for a body that goes through its target on its way to the next, as a robot
	// does the tiles of its sweep: it does not slow for the target, and has reached it once it is
	// within Tuning.Robot.PassRadius of it, so that it goes over each and turns at each, and does
	// not cut a corner of the way it was given.
	Through bool

	// Patience is how long in milliseconds the npc stays stopped by another body before it
	// counts as blocked. Zero means the default of the tuning (patience.default_ms).
	Patience int64

	// Work is the action the npc was told to do at a thing (Tell), and what became of it.
	Work Work

	// Errand is the errand the npc was last sent on (SendOnErrand, TellOnErrand), and what became of
	// it.
	Errand Errand

	// door is the doorway of an air lock that the npc has opened on its way, and is to shut.
	door doorOrder

	Progress

	destination destinationState
	stepAside   stepAsideState

	// laneRetreat is how far the npc is from where it came into the lane that it is in, or
	// negative if it is not in a lane.
	laneRetreat float32

	// blockedSpots are the places where the npc found a body blocking its way. Its path
	// stays clear of them for as long as it can.
	blockedSpots []blockedSpot

	// obstructions are the blocked spots as the navigation mesh takes them. It is kept in
	// step with blockedSpots so that planning a path does not have to build it.
	obstructions []navmesh.Obstruction

	// planned is the last way that was planned for the npc, and what it was planned from.
	planned plannedRoute
}

// plannedRoute is a way that was planned for an npc, with everything the plan was worked
// out from. A plan is worked out from nothing else, so asking again with the same of each
// would give the same way, and the one that is held is given instead.
type plannedRoute struct {
	held bool

	// position and goal are where the way starts and where it is to end.
	position math.Vector
	goal     math.Vector

	// obstructions are the blocked spots the way was to keep clear of, and avoiding is
	// true if the npc had any: one that does takes the shortest way when none is clear.
	obstructions []navmesh.Obstruction
	avoiding     bool

	// navigation and locks are the counts of the world when the way was planned: of the
	// times the mesh has been built, and of the times a door has been locked or unlocked.
	navigation int
	locks      int

	// waypoints and route are the way, and found is false if there was none. end is the
	// point of the mesh that the way ends at, which is the goal or as near it as the mesh
	// comes.
	waypoints []math.Vector
	route     []int
	end       math.Vector
	found     bool

	// fallback is true if no way was clear of the blocked spots, and the way is the
	// shortest one whatever it passes.
	fallback bool

	// ageMs is how long ago the nodes of the way were searched for. The npc has since
	// been following them, and they are searched for again when this is too long.
	ageMs int64
}

// to returns true if the way that is held was searched for with exactly the given, from
// wherever it started.
func (r *plannedRoute) to(goal math.Vector, obstructions []navmesh.Obstruction, avoiding bool, navigation, locks int) bool {
	return r.held &&
		r.goal == goal &&
		r.avoiding == avoiding &&
		r.navigation == navigation &&
		r.locks == locks &&
		slices.Equal(r.obstructions, obstructions)
}

// Progress is how an npc is getting on: what has stopped it and for how long. These are
// the signals for whatever chooses an npc's behavior.
type Progress struct {
	// BlockedMs is how long the npc has been stopped by the body BlockedBy, which is only
	// meaningful while BlockedMs is positive. These are kept up to date for every npc that
	// stops for other bodies.
	//
	// A shove npc does not stop for a body, so for one these say which body it is pushing
	// against while it is making less than half its speed.
	BlockedMs int64
	BlockedBy entity.Entity

	// StuckMs is how long an npc with a target has gone without getting anywhere, whatever
	// the reason: stopped by a body, waiting its turn for a lane, or pushing against something
	// that will not move. It is zero for an npc with no target.
	StuckMs int64

	// stuckAnchor is where the npc was when StuckMs was last zero.
	stuckAnchor math.Vector
}

// stoppedBy counts the time of one update toward how long the npc has been stopped by the
// given body, starting over if a different body stopped it before. It returns how long the
// npc had been stopped by this body before the update.
func (p *Progress) stoppedBy(body entity.Entity, elapsedMs int64) (previousMs int64) {
	if p.BlockedBy != body {
		p.BlockedMs = 0
	}

	previousMs = p.BlockedMs
	p.BlockedMs += elapsedMs
	p.BlockedBy = body
	return previousMs
}

// track counts the time of one update toward how long the npc has been stuck, starting over
// if it has a new place to go or has left the place where it last got somewhere, which is
// further than the stuck radius of the tuning from it.
func (p *Progress) track(position math.Vector, retargeted bool, elapsedMs int64, tuning *world.PatienceTuning) {
	if retargeted || position.Sub(p.stuckAnchor).Len() > tuning.StuckRadius {
		p.stuckAnchor = position
		p.StuckMs = 0
	} else {
		p.StuckMs += elapsedMs
	}
}

// destinationState is where an npc is walking to in order to reach its target.
type destinationState struct {
	// position is the target itself, or a place near it if the target is taken. It is nil
	// for an npc with no target.
	position *math.Vector

	// target is the target that the position was chosen for.
	target math.Vector

	// cooldownMs is how long until the npc checks whether its place has been taken.
	cooldownMs int64
}

// chosenFor returns true if the npc has a place to walk to that was chosen for the given target.
func (d *destinationState) chosenFor(target math.Vector) bool {
	return d.position != nil && d.target == target
}

// choose makes the given position the place that the npc walks to for the given target.
func (d *destinationState) choose(position, target math.Vector, tuning *world.DestinationsTuning) {
	d.position = &position
	d.target = target
	d.cooldownMs = tuning.CooldownMs
}

// stepAsideState is where an npc is walking to in order to get out of the way of another.
type stepAsideState struct {
	// position is the place out of the way, or nil if the npc is not stepping aside.
	position *math.Vector

	// cooldownMs is how long until the npc may choose such a place again.
	cooldownMs int64

	// forLane is true if the npc is stepping aside for one that it met at or in a lane on
	// the way to its target. It goes on to its target afterward.
	forLane bool

	// committed is the asker that the npc is making way for, and commitMs how much longer it
	// does so, if it found no place that was clear of every asker (beginStepAside).
	committed entity.Entity
	commitMs  int64
}

// Stuck returns true if the npc has gone without getting anywhere for longer than its patience.
func (c *PathfindingComponent) Stuck(tuning *world.PatienceTuning) bool {
	return c.StuckMs >= c.patience(tuning)
}

// patience returns how long the npc stays stopped by another body before it counts as
// blocked: its own, or the default of the tuning for one that has none.
func (c *PathfindingComponent) patience(tuning *world.PatienceTuning) int64 {
	if c.Patience > 0 {
		return c.Patience
	}

	return tuning.DefaultMs
}

// BlockedSpots returns the places where the npc found a body blocking its way and is avoiding.
func (c *PathfindingComponent) BlockedSpots() []math.Vector {
	spots := make([]math.Vector, 0, len(c.blockedSpots))
	for _, spot := range c.blockedSpots {
		spots = append(spots, spot.Position)
	}

	return spots
}

func (c *PathfindingComponent) syncObstructions() {
	c.obstructions = c.obstructions[:0]
	for _, spot := range c.blockedSpots {
		c.obstructions = append(c.obstructions, spot.Obstruction)
	}
}

type PathfindingComponentType struct{}

var pathfindingComponentType = PathfindingComponentType{}

func (c *PathfindingComponent) ComponentType() PathfindingComponentType {
	return pathfindingComponentType
}

// newPathfindingComponent returns the component of an npc that has not been sent anywhere.
func newPathfindingComponent(behavior Behavior) *PathfindingComponent {
	return &PathfindingComponent{Behavior: behavior, laneRetreat: -1}
}

// Reset returns the component to how it was when its npc was created. The npc keeps its
// behavior and its patience, and forgets everything it has learned on its way.
func (c *PathfindingComponent) Reset() {
	*c = PathfindingComponent{Behavior: c.Behavior, Patience: c.Patience, CanEnter: c.CanEnter, laneRetreat: -1}
}
