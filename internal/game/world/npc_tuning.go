package world

import stdmath "math"

// The groups below are the numbers of how an npc moves, which package npc reads through the
// world's Tuning on every update, so a change is seen in the next. They are defined here, and
// not beside the code that reads them, because package npc imports this one. A number that is
// the size of a body, or is worked out of one (how close two bodies may come, how far apart
// the places that npcs walk to are kept), is a constant of package npc and not one of these.
// Where a time is in milliseconds the name says so; speeds are in units per millisecond, and
// distances in units.

// SteeringTuning is how an npc walks along its path: how fast, how it turns, how it slows for
// a corner and for where it is going, and when it has arrived.
type SteeringTuning struct {
	// DesiredSpeed is the speed an npc is steered toward. The physics system damps velocity
	// every step, so it settles at Gain/(Gain+2) of this (the 2 is the linear damping rate).
	DesiredSpeed float32

	// Gain is how quickly velocity converges on the desired velocity. A low gain makes the npc
	// drift in its old direction for a long time after a waypoint changes.
	Gain float32

	// MaxForce is the most that an npc is accelerated by in a second, in units per
	// millisecond.
	MaxForce float32

	// SlowingRadius is how far from the last waypoint an npc begins to slow down.
	SlowingRadius float32

	// MaxTurnRate is the fastest an npc turns, in radians per second.
	MaxTurnRate float32

	// CornerRadius is how far from an intermediate waypoint an npc begins to slow down in
	// proportion to how sharply the path turns there, down to MinCornerSpeedFactor of its
	// speed for a right angle or more. Momentum carries the npc past a corner, and a one-tile
	// corridor has almost no slack.
	CornerRadius         float32
	MinCornerSpeedFactor float32

	// ArrivalRadius is how close an npc gets to where it is going before it has arrived.
	ArrivalRadius float32

	// OccupiedTargetMargin is how far short of touching a body at rest on an npc's target the
	// npc may come to rest and have arrived.
	OccupiedTargetMargin float32

	// ImpededSpeedFactor is the fraction of the speed it wants to go at that an npc that
	// avoidance has slowed to less than is stopped by the body in its way.
	ImpededSpeedFactor float32

	// RouteRefreshMs is how long an npc follows the nodes it planned its way through before it
	// searches for them again. Nothing tells it that a shorter way has opened that does not
	// change the mesh or a lock, and this is how soon it finds out.
	RouteRefreshMs int64

	// FallbackRefreshMs is how long it follows a way that is not clear of its blocked spots,
	// having found none that is. Whether one is clear depends on where it stands, so it looks
	// again sooner.
	FallbackRefreshMs int64
}

// DefaultSteeringTuning returns the steering that the npcs were tuned to by hand.
func DefaultSteeringTuning() SteeringTuning {
	return SteeringTuning{
		DesiredSpeed:         0.15,
		Gain:                 8,
		MaxForce:             2,
		SlowingRadius:        80,
		MaxTurnRate:          6,
		CornerRadius:         48,
		MinCornerSpeedFactor: 0.25,
		ArrivalRadius:        30,
		OccupiedTargetMargin: 40,
		ImpededSpeedFactor:   0.5,
		RouteRefreshMs:       500,
		FallbackRefreshMs:    100,
	}
}

// AvoidanceTuning is how an npc keeps clear of the bodies around it: how far ahead it looks,
// what it weighs in choosing a velocity, and how it leans on the body that stops it.
type AvoidanceTuning struct {
	// HorizonMs is how far ahead a collision matters. A velocity that would not bring the npc
	// within the radius of a body in this time is as good as a free one.
	HorizonMs float32

	// MinTimeMs is the least time to a collision that an npc accepts. A body takes a moment to
	// change its velocity, so an npc that kept moving until the last instant would touch the
	// body it was stopping for.
	MinTimeMs float32

	// Lookahead is how far along a new direction the navigation mesh must extend for the npc
	// to turn that way.
	Lookahead float32

	// The weights of the reasons to prefer one velocity to another: staying close to the
	// velocity the npc wants, not changing the velocity it has, and not colliding soon. A
	// collision HorizonMs/2 away costs as much as stopping, and none costs more than
	// MaxCollision.
	PreferredWeight float32
	CurrentWeight   float32
	CollisionWeight float32
	MaxCollision    float32

	// LeftCost makes passing on the right slightly cheaper than passing on the left, so that
	// two npcs meeting head on step to opposite sides.
	LeftCost float32

	// ShoveLeanDelayMs is how long a body must have stopped an npc that walks into bodies
	// before it turns ShoveLeanAngle, in radians, to its right where the mesh extends that way.
	ShoveLeanDelayMs int64
	ShoveLeanAngle   float32
}

// DefaultAvoidanceTuning returns the avoidance that the npcs were tuned to by hand.
func DefaultAvoidanceTuning() AvoidanceTuning {
	return AvoidanceTuning{
		HorizonMs:        1200,
		MinTimeMs:        300,
		Lookahead:        24,
		PreferredWeight:  1,
		CurrentWeight:    0.2,
		CollisionWeight:  1,
		MaxCollision:     50,
		LeftCost:         0.05,
		ShoveLeanDelayMs: 250,
		ShoveLeanAngle:   float32(stdmath.Pi / 3),
	}
}

// PatienceTuning is how long an npc stays stopped, and what it does when its patience runs out:
// the places it avoids afterward, and which of two npcs stopped for each other gives way.
type PatienceTuning struct {
	// DefaultMs is how long an npc stays stopped by another body before it counts as blocked,
	// unless it has a patience of its own.
	DefaultMs int64

	// SettlePatience is how many times its patience an npc is stopped, by a body with nowhere
	// to go close to where the npc is going, before it settles for where it is.
	SettlePatience int64

	// StuckRadius is how far an npc has to get from where it was for that to count as getting
	// somewhere.
	StuckRadius float32

	// BackOutDelayMs is how long an npc in a lane stays stopped by one coming the other way
	// before one of the two backs out.
	BackOutDelayMs int64

	// StandoffDelayMs is how long two npcs in the open stay stopped by each other before one
	// of them gets out of the way.
	StandoffDelayMs int64

	// A path that passes just outside the reach of a blocked spot may still be one that an npc
	// cannot follow, since it also has to keep off the walls. Each time an npc is blocked at
	// the same spot again, the spot's reach grows by SpotReachStep up to SpotMaxReach.
	SpotReachStep float32
	SpotMaxReach  float32

	// SpotRadius is how far a body may be from a blocked spot and still be the one standing
	// at it.
	SpotRadius float32

	// SpotGraceMs is how long an npc goes on avoiding a blocked spot once there is no longer a
	// body at it. Without this an npc on its way around would turn back the moment the body
	// shifted, and then find it still in the way.
	SpotGraceMs int64

	// WorkTimeoutMs is how long an npc told to work at a thing (npc.Tell) may take, from the
	// order to the answer of the world, before the order is refused. It is how long one waits
	// for a place beside the thing that another npc stands at, or for a walk that never ends.
	WorkTimeoutMs int64
}

// DefaultPatienceTuning returns the patience that the npcs were tuned to by hand.
func DefaultPatienceTuning() PatienceTuning {
	return PatienceTuning{
		DefaultMs:       1500,
		SettlePatience:  2,
		StuckRadius:     32,
		BackOutDelayMs:  500,
		StandoffDelayMs: 1000,
		SpotReachStep:   32,
		SpotMaxReach:    192,
		SpotRadius:      32,
		SpotGraceMs:     2000,
		WorkTimeoutMs:   60000,
	}
}

// LanesTuning is how npcs take turns in the lanes of the navigation mesh.
type LanesTuning struct {
	// RequestDistance is how far along its path from the mouth of a lane an npc claims the
	// lane for the way it is going.
	RequestDistance float32

	// Standoff is how far short of the mouth of a lane an npc waits while npcs are coming
	// through the other way, so that they have room to get out past it.
	Standoff float32

	// PointTolerance is how far apart two ends of a lane may be and still be the same.
	PointTolerance float32

	// FairAfterMs is how long an npc may wait to go through a lane before the npcs about to go
	// in the other way wait for it instead, in milliseconds.
	FairAfterMs int64
}

// DefaultLanesTuning returns the lanes that the npcs were tuned to by hand.
func DefaultLanesTuning() LanesTuning {
	return LanesTuning{
		RequestDistance: 160,
		Standoff:        96,
		PointTolerance:  16,
		FairAfterMs:     4000,
	}
}

// StepAsideTuning is how an npc gets out of the way of one that it has stopped.
type StepAsideTuning struct {
	// DelayMs is how long an npc must have been stopped by an npc with nowhere to go before
	// that npc moves out of its way.
	DelayMs int64

	// CooldownMs is how long an npc waits after choosing a place to step aside to, or failing
	// to find one, before it looks for another.
	CooldownMs int64

	// CommitMs is how long an npc that found no place clear of every npc that asks it to move
	// goes on making way for the one it chose, before it looks at all of them again.
	CommitMs int64

	// ArrivalRadius is how close an npc gets to the place it is stepping aside to.
	ArrivalRadius float32

	// An npc steps aside to a place at least MinClearance from the path of the npc it is
	// making way for. It looks no further than MaxDistance in a straight line and MaxLength on
	// foot.
	MinClearance float32
	MaxDistance  float32
	MaxLength    float32

	// ClearanceCost is how many units an npc will walk to stand one unit further from the path
	// it is making way for, up to the clearance it prefers.
	ClearanceCost float32

	// PathLength is how much of a path an npc making way for it keeps clear of.
	PathLength float32
}

// DefaultStepAsideTuning returns the stepping aside that the npcs were tuned to by hand.
func DefaultStepAsideTuning() StepAsideTuning {
	return StepAsideTuning{
		DelayMs:       300,
		CooldownMs:    1000,
		CommitMs:      3000,
		ArrivalRadius: 12,
		MinClearance:  44,
		MaxDistance:   448,
		MaxLength:     640,
		ClearanceCost: 4,
		PathLength:    480,
	}
}

// DestinationsTuning is how npcs sent to one target spread out around it.
type DestinationsTuning struct {
	// OccupiedRadius is how close to an npc's destination a body with nowhere to go may stand
	// before the npc chooses another.
	OccupiedRadius float32

	// CooldownMs is how long an npc keeps a destination before it checks whether a body has
	// come to stand there.
	CooldownMs int64

	// A place near a target is part of the same area if the walk between the two is no longer
	// than DetourFactor times the straight line plus DetourSlack. This rules out a place on
	// the far side of a wall.
	DetourFactor float32
	DetourSlack  float32

	// WalkCost is how much further from the target, per unit, an npc will stand to walk one
	// unit less.
	WalkCost float32
}

// DefaultDestinationsTuning returns the destinations that the npcs were tuned to by hand.
func DefaultDestinationsTuning() DestinationsTuning {
	return DestinationsTuning{
		OccupiedRadius: 48,
		CooldownMs:     500,
		DetourFactor:   1.5,
		DetourSlack:    32,
		WalkCost:       0.2,
	}
}
