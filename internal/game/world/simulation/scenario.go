package simulation

import (
	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/efritz/lunar-fever/internal/game/world/npc"
)

// Input directs a body to a world position. An npc is given the position as its
// target at the given time, replacing any target it already has. A scripted body walks to
// its positions in order, leaving for each one no earlier than the given time.
type Input struct {
	AtMs   int64
	Target math.Vector
}

// Actor is a body sharing the map with the scenario's npc. It is either another
// npc or a scripted body standing in for the player: one that walks in straight lines, makes
// no attempt to avoid anything, and stands still once it runs out of inputs.
type Actor struct {
	Name     string
	Start    math.Vector
	Inputs   []Input
	Scripted bool

	// Carrier makes the body the infected one that the player is: the world sees it as the
	// controlled body, and it infects the scientists that it stays near (the infection system).
	// It is a scripted body, and a scenario has at most one.
	Carrier  bool
	Behavior npc.Behavior // ignored by scripted bodies
}

type Scenario struct {
	Name       string
	Start      math.Vector
	Inputs     []Input
	Behavior   npc.Behavior
	Others     []Actor
	DurationMs int64

	// Breaches are the walls and doors that go during the run. A scenario with any is run
	// on a map and a world of its own, so nothing of it is left for the next scenario.
	Breaches []Breach

	// AirLocks are the tiles that are made air locks of the world before the run starts. A
	// scenario with any is run on a world of its own, like one with a breach.
	AirLocks []maps.Tile

	// Vents are the pairs of floor tiles that are joined by a vent of the world before the run
	// starts. A scenario with any is run on a world of its own, like one with a breach.
	Vents [][2]maps.Tile

	// Releases are the puffs of poison that are let go during the run. Like a breach, one
	// puts a scenario on a map and a world of its own, whose motes draw on Seed (zero is the
	// default seed of the world), so that the same scenario infects the same bodies.
	Releases []Release
	Seed     int64

	// Each is called with the world after every update, for a test to measure what a run does
	// not. It has no effect on the run, and the scenarios of the simulator have none.
	Each func(ctx *world.World, timeMs int64)

	// RemoveArrived takes an npc off the map once it has nowhere left to go: nothing collides
	// with it or keeps clear of it from then on. Comparing a run with and without it shows
	// how much of the trouble in the run comes from npcs standing where they arrived.
	RemoveArrived bool
}

// hasCarrier returns true if one of the bodies of the scenario is a carrier. What it infects
// stays infected, so a scenario with one is run on a world of its own, like one with a breach.
func (s Scenario) hasCarrier() bool {
	for _, actor := range s.Others {
		if actor.Carrier {
			return true
		}
	}

	return false
}
