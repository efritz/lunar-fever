package simulation

import (
	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/game/maps/rooms"
	"github.com/efritz/lunar-fever/internal/game/world"
)

// Frame is a snapshot of one body taken after each update step.
type Frame struct {
	TimeMs         int64
	Position       math.Vector
	Outline        []math.Vector // collider vertices in world space
	Waypoints      []math.Vector
	Target         *math.Vector
	Touching       []string // names of obstacle bodies overlapping the collider
	TouchingBodies []string // names of the other actors overlapping the collider
	OffMeshDist    float32  // distance from the body's center to the navigation mesh
	Speed          float32
	BlockedMs      int64 // how long an npc has been stopped by another body
	Avoiding       int   // number of spots an npc is avoiding because it found them blocked
	Swept          bool  // true if a burst of air is pushing on the body
	Room           rooms.ID
}

// Track is the history of one body over a run.
type Track struct {
	Actor  Actor
	Frames []Frame

	// EndClearance is the distance from where the body ended up to the nearest obstacle. A
	// body in the middle of a one-tile corridor or a doorway is under 32 units from a wall.
	EndClearance float32

	// EndBlock is what stopped an npc that still had somewhere to go when the run ended.
	EndBlock Block

	// EndQueueDepth is the number of npcs between this one and the body at the head of the
	// queue it ended in. It is zero for an npc stopped by that body directly.
	EndQueueDepth int
}

type Result struct {
	Tracks []Track // the scenario's own npc comes first

	// Breaches says what became of each breach of the scenario that came due, in the order
	// they were made. Vented are the rooms left with less air than a sealed room.
	Breaches []BreachRecord
	Vented   []RoomEnd

	// AirLockProblems are the air locks of the scenario that the world would not make.
	AirLockProblems []error

	// OpenTogetherMs is how long both doorways of some air lock were open at the end of an
	// update, which the rule of the air lock keeps at zero.
	OpenTogetherMs int64

	// VentProblems are the vents of the scenario that the world would not make, and
	// VentArrivals say, for each vent of the scenario that it made, when poison first turned up
	// in the room of its second end.
	VentProblems []error
	VentArrivals []VentArrival

	// Releases says what became of each release of poison that came due, and Infections who
	// was infected and when, both in the order they happened.
	Releases   []ReleaseRecord
	Infections []InfectionRecord

	// Hosts is how many scientists were infected, uninfected, and dead when the run ended.
	// HasPlayer says that the world had a body that the player controls (a carrier), which
	// is what a game is won with, and Outcome and OutcomeAtMs say how the game stood: Playing
	// if it had not ended, and otherwise Won or Lost, and when the world announced it. The
	// world announces the end once, so only a run on a world of its own (one with a carrier,
	// a release, or a breach) can say.
	Hosts       world.Hosts
	HasPlayer   bool
	Outcome     world.Outcome
	OutcomeAtMs int64

	// world is the simulation that a scenario with a breach or a release was run on. Its map,
	// mesh, and walls are as the run left them, which is what an image of the run is drawn over.
	world *Simulation
}

// Aftermath returns the simulation that a scenario with a breach or a release of poison was
// run on, with its map, mesh, and walls as the run left them, and nil for a run without one.
func (r Result) Aftermath() *Simulation {
	return r.world
}
