package world

import "github.com/efritz/lunar-fever/internal/constants"

// RobotTuning is the numbers of what a robot vacuum does (robot.go, npc.NewRobotSystem).
type RobotTuning struct {
	// TravelGiveUpMs is how long a robot on its way to the next room goes without getting into
	// it before it gives that room up for the round and picks another.
	TravelGiveUpMs int64

	// FleeReach is how near the body the player controls a robot that sees it has to be to flee it,
	// in units, and CalmReach how far from it a fleeing robot has to be, or out of its sight, to stop.
	// FleeFactor is the fraction of a walk it flees at.
	FleeReach  float32
	CalmReach  float32
	FleeFactor float32

	// CleanReach is how near the middle of a robot a mote has to be, in units, for the robot to
	// take it up as it goes (motesSystem.clean): its body and a little more.
	CleanReach float32

	// MaxHealth is the health a robot starts with. The rover and the blast of a charge take it, as
	// they do a scientist's, and a robot with none is a wreck.
	MaxHealth float32

	// CorneredMs is how long a fleeing robot goes without getting further from the body it flees
	// before it is cornered, and calm where it is.
	CorneredMs int64

	// PassRadius is how near the middle of a tile of its sweep a robot goes before it turns for the
	// next (PathfindingComponent.Through), in units: near enough that it goes over every tile and
	// turns at the end of a lane and not before.
	PassRadius float32

	// SkipStuckMs is how long a robot that sweeps goes without getting nearer the tile it is going to
	// before it leaves the tile out and goes on to the next (npc.robotSystem.skipBlocked).
	SkipStuckMs int64
}

// DefaultRobotTuning returns the numbers as they were tuned by hand: a room not got into in a
// minute is given up, and a robot flees the controlled body three tiles off, at a walk, until it is five
// tiles from it, takes up the motes within six units of its body, and has half the health of a
// scientist, so that two blows of the rover flat out wreck it; one that gets no further for a second
// and a half is cornered. It passes within twelve units of the middle of each tile of its sweep, and leaves out
// one it has got no nearer to in a second.
func DefaultRobotTuning() RobotTuning {
	return RobotTuning{
		TravelGiveUpMs: 60_000,

		FleeReach:  192,
		CalmReach:  320,
		FleeFactor: 1,

		CleanReach: constants.RobotApothem + 6,

		MaxHealth: 50,

		CorneredMs: 1500,

		PassRadius:  12,
		SkipStuckMs: 1000,
	}
}
