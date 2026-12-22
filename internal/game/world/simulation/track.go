package simulation

import (
	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/maps/rooms"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/efritz/lunar-fever/internal/game/world/playstats"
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
	Health         float32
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

	// Problems are what the world would not make of the level, and of what the scenario placed
	// over it (Scenario.Base), when the run was on a world of its own.
	Problems []error

	// OpenTogetherMs is how long both doorways of some air lock were open at the end of an
	// update, which the rule of the air lock keeps at zero.
	OpenTogetherMs int64

	// VentArrivals say, for each vent of the world, when poison first turned up in the room of
	// its second end.
	VentArrivals []VentArrival

	// Releases says what became of each release of poison that came due, and Infections who
	// was infected and when, both in the order they happened.
	Releases   []ReleaseRecord
	Infections []InfectionRecord

	// Alarms says which alarms were raised, by whom, and when, in the order they were raised, and
	// Answers which npc answered each, in the order they were sent.
	Alarms  []AlarmRecord
	Answers []AnswerRecord

	// Suspicions says, for each npc of a run that had a player, how suspicious it got and when it
	// began to watch.
	Suspicions []SuspicionRecord

	// Routines says, for each body of a run that keeps a routine, the steps it took and when each
	// was begun.
	Routines []RoutineRecord

	// Robots says, for each robot of a run, what it did and when: the rooms it swept and cleaned,
	// when it fled and was calm again, and the longest it was blocked.
	Robots []RobotRecord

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

	// Stats are the play stats samples of the run (SampleStats), taken every so many milliseconds
	// of it and once more when it ends, and nil unless they were asked for.
	Stats []playstats.Sample

	// world is the simulation that a scenario with a breach or a release was run on. Its map,
	// mesh, and walls are as the run left them, which is what an image of the run is drawn over.
	world *Simulation
}

// Aftermath returns the simulation that a scenario with a breach or a release of poison was
// run on, with its map, mesh, and walls as the run left them, and nil for a run without one.
func (r Result) Aftermath() *Simulation {
	return r.world
}

// AlarmRecord says that an actor raised the alarm on a tile, by the end of which update.
type AlarmRecord struct {
	Actor  string
	Tile   maps.Tile
	TimeMs int64
}

// AnswerRecord says that an actor answered the alarm on a tile: by the end of which updates it was
// sent, began to look (ArrivedMs), and ended its answer (EndedMs), each -1 if it did not by the end of
// the run, and whether it cleared the alarm.
type AnswerRecord struct {
	Actor     string
	Tile      maps.Tile
	SentMs    int64
	ArrivedMs int64
	EndedMs   int64
	Cleared   bool
}

// SuspicionRecord says how suspicious an npc of a run got of the body the player controlled: the
// highest level it reached, in points, and when it began to watch, which is -1 for an npc that
// never did.
type SuspicionRecord struct {
	Actor      string
	PeakPoints int64
	WatchAtMs  int64
}
