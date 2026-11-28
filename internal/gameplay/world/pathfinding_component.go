package world

import (
	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/ecs/entity"
)

type PathfindingComponent struct {
	// NextWaypoint []math.Vector
	Target    *math.Vector
	Waypoints []math.Vector
	Behavior  NpcBehavior

	// Patience is how long in milliseconds the npc stays stopped by another body before it
	// counts as blocked. Zero means DefaultNpcPatienceMs.
	Patience int64

	// BlockedMs is how long the npc has been stopped by the body BlockedBy, which is only
	// meaningful while BlockedMs is positive. These are kept up to date for every npc that
	// stops for other bodies, so that whatever chooses its behavior can react to them.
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

	// destination is where the npc is walking to in order to reach Target: the target itself,
	// or a place near it if the target is taken. destinationTarget is the target that it was
	// chosen for, and destinationCooldownMs how long until the npc checks it again.
	destination           *math.Vector
	destinationTarget     math.Vector
	destinationCooldownMs int64

	// laneRetreat is how far the npc is from where it came into the lane that it is in, or
	// negative if it is not in a lane.
	laneRetreat float32

	// blockedSpots are the places where the npc found a body blocking its way. Its path
	// stays clear of them for as long as it can.
	blockedSpots []blockedSpot

	// stepAside is where an npc with no target is walking to in order to get out of the way
	// of another npc, and stepAsideCooldownMs how long until it may choose such a place again.
	stepAside           *math.Vector
	stepAsideCooldownMs int64

	// stepAsideForLane is true if the npc is stepping aside for one that it met at or in a
	// lane on the way to its target. It goes on to its target afterward.
	stepAsideForLane bool
}

// DefaultNpcPatienceMs is how long an npc stays stopped by another body before it counts as
// blocked, unless it has a patience of its own.
const DefaultNpcPatienceMs = int64(1500)

// Blocked returns true if the npc has been stopped by another body for longer than its patience.
func (c *PathfindingComponent) Blocked() bool {
	return c.BlockedMs >= c.patience()
}

// Stuck returns true if the npc has gone without getting anywhere for longer than its patience.
func (c *PathfindingComponent) Stuck() bool {
	return c.StuckMs >= c.patience()
}

func (c *PathfindingComponent) patience() int64 {
	if c.Patience > 0 {
		return c.Patience
	}

	return DefaultNpcPatienceMs
}

// BlockedSpots returns the places where the npc found a body blocking its way and is avoiding.
func (c *PathfindingComponent) BlockedSpots() []math.Vector {
	spots := make([]math.Vector, 0, len(c.blockedSpots))
	for _, spot := range c.blockedSpots {
		spots = append(spots, spot.position)
	}

	return spots
}

type PathfindingComponentType struct{}

var pathfindingComponentType = PathfindingComponentType{}

func (c *PathfindingComponent) ComponentType() PathfindingComponentType {
	return pathfindingComponentType
}

// newPathfindingComponent returns the component of an npc that has not been sent anywhere.
func newPathfindingComponent(behavior NpcBehavior) *PathfindingComponent {
	return &PathfindingComponent{Behavior: behavior, laneRetreat: -1}
}

// reset returns the component to how it was when its npc was created. The npc keeps its
// behavior and its patience, and forgets everything it has learned on its way.
func (c *PathfindingComponent) reset() {
	*c = PathfindingComponent{Behavior: c.Behavior, Patience: c.Patience, laneRetreat: -1}
}
