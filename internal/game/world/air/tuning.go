package air

// Tuning is the numbers that say how air refills, evens out through a door, and rushes
// through a hole. The world holds one (which a file, the console, or a flag of the simulator
// can change), and the air reads it on every update, so a change is seen in the next. Where a
// time is in milliseconds, or a rate is for each second, the name says so.
type Tuning struct {
	// RefillPerSecond is how much pressure a sealed room that is short of air gains each
	// second, so that one that was emptied can be breathed in ten seconds after it is sealed
	// and is full in twenty.
	RefillPerSecond float32

	// DoorMsPerTile is how long each tile of the smaller of two rooms adds to the time that
	// the difference in pressure between them takes to fall to about a third through an open
	// door. It is the same as through a hole: a door is no narrower than the hole of a
	// charge. A duct is four times slower.
	DoorMsPerTile float32

	// DoorEven is the difference in pressure under which the rooms either side of an open
	// door, or of a duct, are taken to have shared their air, and are given the same
	// pressure.
	DoorEven float32

	// VentMsPerTile is how long each tile of a room adds to the time its air takes to fall to
	// about a third through one hole in the hull.
	VentMsPerTile float32

	// BurstForce is the force on a body standing at a hole that has the whole pressure of a
	// sealed room behind it. It gives a scientist, braking, about its walking speed, so that
	// one near the hole is carried to it and one across the room can walk against it.
	BurstForce float32

	// BurstFalloffTiles is how many tiles from the hole the force is down to a half.
	BurstFalloffTiles float32

	// BurstSpike is how many times BurstForce the force of a burst is when it begins: the
	// blast that flings what is near the hole. It falls from there, in a curve that is
	// exponential, to a third of itself in BurstDecayMs and to nothing soon after, however
	// much air is still to go, so that bodies are thrown at the start and not dragged on
	// for as long as the room takes to empty.
	BurstSpike float32

	// BurstDecayMs is how long the force of a burst takes to fall to about a third (1/e) of
	// what it was, in milliseconds. It sets how long the blast is, and not how long the air
	// takes to leave, which is VentMsPerTile.
	BurstDecayMs float32

	// MinBurstStrength is the difference in pressure below which a burst is over.
	MinBurstStrength float32

	// MatchMargin is how far apart the pressures of an air lock's chamber and of the room on
	// one side of it can be for the two to count as the same, which lets the door on that side
	// open.
	MatchMargin float32

	// SteadyPerSecond is the change in a room's pressure, for each second, under which the
	// pressure counts as steady and so as one that can be read. A room that is emptying,
	// filling, or evening out with another by more than this is not.
	SteadyPerSecond float32

	// CycleMs is how long it takes to bring a chamber from no air to full pressure or back, in
	// milliseconds. A chamber that has less to go takes less.
	CycleMs float32
}

// DefaultTuning returns the numbers that the air was tuned to by hand.
func DefaultTuning() Tuning {
	return Tuning{
		RefillPerSecond:   0.05,
		DoorMsPerTile:     60,
		DoorEven:          0.001,
		VentMsPerTile:     60,
		BurstForce:        2.0,
		BurstFalloffTiles: 4,
		BurstSpike:        4,
		BurstDecayMs:      400,
		MinBurstStrength:  0.02,
		MatchMargin:       0.05,
		SteadyPerSecond:   0.005,
		CycleMs:           4000,
	}
}
