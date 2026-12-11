package world

// RobotTuning is the numbers of what a robot vacuum does (robot.go, npc.NewRobotSystem).
type RobotTuning struct {
	// TravelGiveUpMs is how long a robot on its way to the next room goes without getting into
	// it before it gives that room up for the round and picks another.
	TravelGiveUpMs int64
}

// DefaultRobotTuning returns the numbers as they were tuned by hand: a room not got into in a
// minute is given up.
func DefaultRobotTuning() RobotTuning {
	return RobotTuning{
		TravelGiveUpMs: 60_000,
	}
}
