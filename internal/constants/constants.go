// Package constants holds the fixed facts of the game that more than one package reads: the
// size of the window, the step of the simulator, the sizes of tiles and bodies, and the names
// entities are found by. Each is defined here once, so that two packages cannot come to
// disagree about it.
//
// A value that only one package reads, such as how hard an npc steers, stays beside the code
// it tunes. This package imports nothing, and anything may import it.
package constants

// The window.
const (
	WindowTitle = "Lunar Fever"

	// DisplayWidth and DisplayHeight are the size of the window in pixels, and of what the
	// camera shows at a zoom of one in world units.
	DisplayWidth  = 1024
	DisplayHeight = 576
)

// StepMs is the length in milliseconds of the step the headless simulator and the tests
// update the world in: 8, which is 125 updates a second. It is fixed so that a run is the
// same every time. It is not the step of the game, which has none: the windowed loop
// updates as fast as it can and tells each update how long it has been.
const StepMs = int64(8)

// PlayStatsSampleEveryMs is how much of the world's clock passes between two play stats
// samples, in the game (client/playstats) and by default in the simulator (cmd/simulate -stats).
const PlayStatsSampleEveryMs = int64(10000)

// The sizes below are shared by the navigation mesh, the physical bodies made for the map
// and the things that walk on it. The mesh is inset from walls by an amount worked out from
// them, so a body built with a literal of its own would quietly stop fitting the mesh.
const (
	// TileSize is the width and height of a tile in world units.
	TileSize = 64

	// AgentApothem is the distance from the center of a scientist's collider, which is an
	// octagon, to the middle of each of its sides.
	AgentApothem = 24

	// AgentRadius is the furthest a scientist's collider reaches from its center. The
	// vertices of the octagon sit AgentApothem / cos(π/8), just under 26 units, out. It is
	// rounded up to a whole number because the mesh is built on a grid of half units.
	AgentRadius = float32(26)

	// RobotApothem is the distance from the center of a robot's collider, an octagon smaller
	// than a scientist's, to the middle of each of its sides. A robot fits wherever the mesh
	// lets a scientist go.
	RobotApothem = 16

	// WallHalfThickness is half the thickness of the physical body of a wall or door.
	WallHalfThickness = 2

	// WallInset is how far the middle of a wall's body sits from the tile edge the wall is
	// on, toward the inside of the tile that owns it.
	WallInset = 1
)

// The room a rover takes, which the editor and the level ask of a map: the rover faces up the
// screen, and its tires reach RoverHalfWidth to either side of its middle and its hull
// RoverHalfLength ahead and behind it. The world holds that its collider is this size.
const (
	RoverHalfWidth  = float32(109.5)
	RoverHalfLength = float32(121)
)

// Speeds are in world units per millisecond.
const (
	// WalkSpeed is the speed that a body walking in a direction of unit length is steered
	// toward, and the fastest an npc is let go. The physics system damps velocity, so a
	// walking body settles below it.
	WalkSpeed = float32(0.35)

	// RestingSpeed is the speed below which a body has come to rest.
	RestingSpeed = float32(0.02)
)

// WalkableTolerance is how far outside the navigation mesh a point may be and still count as
// on it.
const WalkableTolerance = float32(0.5)

// The names entities are found by. A tag names one entity. A kind says what an entity is: it
// is both the group that the entities of the kind are in and the name of their bodies, so
// that whoever holds a body and whoever holds an entity ask the same question.
const (
	TagPlayer = "player"

	KindScientist = "scientist"
	KindWall      = "wall"
	KindDoor      = "door"
	KindBench     = "bench"
	KindObject    = "object"

	// KindRobot is a robot vacuum: a body that walks by itself and is no scientist.
	KindRobot = "robot"

	// GroupNpc holds the bodies that walk by themselves: the scientists that the player does
	// not hold, and the robots.
	GroupNpc = "npc"

	// GroupRover holds the rovers, of which a level has as many as it parks.
	GroupRover = "rover"

	// GroupAirLockDoor holds the bodies of the doors that were made doors of an air lock, which
	// stay in it after the air lock is gone. Their bodies are named for doors, as they are doors
	// still.
	GroupAirLockDoor = "air-lock-door"

	// A fallen scientist's body is named for no group, as it is still a scientist, and nor is the
	// wreck of a robot, which is still a robot; a rover's is named for the group of the rovers.
	BodyFallenScientist = "scientist-dead"
	BodyRobotWreck      = "robot-wreck"
	BodyRover           = GroupRover
)
