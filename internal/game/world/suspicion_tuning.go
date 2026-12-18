package world

import stdmath "math"

// SuspicionTuning is the numbers of suspicion, as a group of the world's Tuning (suspicion.go).
// Suspicion is a number of points from 0 to SuspicionMax that an npc keeps; a rate is in points
// per second, and the world counts it in thousandths of a point, so that a rate times the
// milliseconds of an update is a whole number and a step of 8 ms and a step of 16 ms reach the
// same level.
type SuspicionTuning struct {
	// WaryAt is the level, in points, from which an npc shows a mark.
	WaryAt int64

	// WatchAt is the level, in points, at which an npc begins to watch: it stands where it is
	// and faces the body it suspects. CalmAt is the level it falls to before it goes on, which
	// is lower so that a level that is hovering does not make it start and stop.
	WatchAt int64
	CalmAt  int64

	// AnswerAt is the floor, in points, of an npc that answers an alarm: its level is raised to it
	// when it is sent and does not fall below it until its answer ends, so that it is wary all the
	// way there and while it looks.
	AnswerAt int64

	// SightReach is how far an npc sees a body, in units, and SightHalfAngle how far to either
	// side of the way it faces, in radians. A body behind an npc is not seen. WarySightHalfAngle is
	// the half angle of an npc that is wary (at or above WaryAt): it is alert, and looks around, so
	// it sees from further to the side.
	SightReach         float32
	SightHalfAngle     float32
	WarySightHalfAngle float32

	// SpreadReach is how far from a watching npc another npc that sees it is made wary, in units,
	// and SpreadPerSecond the points a second that raises it by. SpreadCap is the most that
	// spread alone raises a level to, below WatchAt, so that npcs cannot make one another watch
	// with nobody having seen anything.
	SpreadReach     float32
	SpreadPerSecond int64
	SpreadCap       int64

	// CoworkerFactor is how many times SpreadPerSecond a watcher with the same role as the npc that
	// sees it raises it by, and CoworkerReach how far off it does.
	CoworkerFactor int64
	CoworkerReach  float32

	// RunningSpeed is the speed above which a body on its own feet is running, in units per
	// millisecond: between a walk (about 0.23) and the walk with shift held (0.35).
	RunningSpeed float32

	// RunningPerSecond and ChargePerSecond are the points an npc that sees the body gains in a
	// second while it runs, and while it carries a charge. InfectingPerSecond is what an npc that
	// sees the body infect someone gains, other than the one being infected. FallPerSecond is what it loses in a
	// second when it sees neither. OutOfPlacePerSecond is what an npc gains in a second while it sees
	// the body out of the place of the role its badge names (isOutOfPlace).
	RunningPerSecond    int64
	ChargePerSecond     int64
	InfectingPerSecond  int64
	OutOfPlacePerSecond int64
	FallPerSecond       int64

	// KeepAway is how near the body it suspects a watching npc lets it come, in units, before it
	// backs away: further than InfectionReach, so that a watcher that is not cornered is not kept in
	// reach for an infection. BackAwayFactor is how fast it backs, as a fraction of a walk (the
	// length of the direction it is steered along), so that a body that walks at it gains on it.
	KeepAway       float32
	BackAwayFactor float32

	// BackAwayProbe is how far ahead of a backing watcher, in units, the floor is to be walkable and
	// clear for it to back that way: further than its own half width, so that a wall beside it is seen
	// before it is pressed against.
	BackAwayProbe float32
}

// SuspicionMax is the most suspicion an npc has, in points.
const SuspicionMax = 1000

// DefaultSuspicionTuning returns the numbers as they were tuned by hand: four seconds of
// running in sight, or two of carrying a charge, make an npc watch, and it is calm again six
// seconds after it sees nothing wrong.
func DefaultSuspicionTuning() SuspicionTuning {
	return SuspicionTuning{
		WaryAt:  200,
		WatchAt: 800,
		CalmAt:  300,

		AnswerAt: 200,

		SightReach:         5 * 64,
		SightHalfAngle:     100 * stdmath.Pi / 180,
		WarySightHalfAngle: 140 * stdmath.Pi / 180,

		SpreadReach:     4 * 64,
		SpreadPerSecond: 100,
		SpreadCap:       400,

		CoworkerFactor: 2,
		CoworkerReach:  8 * 64,

		RunningSpeed: 0.3,

		RunningPerSecond:    200,
		ChargePerSecond:     400,
		InfectingPerSecond:  400,
		OutOfPlacePerSecond: 150,
		FallPerSecond:       130,

		KeepAway:       2 * 64,
		BackAwayFactor: 0.75,
		BackAwayProbe:  32,
	}
}
