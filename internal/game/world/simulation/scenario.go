package simulation

import (
	"slices"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/efritz/lunar-fever/internal/game/world/level"
	"github.com/efritz/lunar-fever/internal/game/world/npc"
)

// Input directs a body to a world position. An npc is given the position as its
// target at the given time, replacing any target it already has. A scripted body walks to
// its positions in order, leaving for each one no earlier than the given time.
type Input struct {
	AtMs   int64
	Target math.Vector
}

// Wearing is whether a body starts with a space suit on, and with its helmet shut.
type Wearing int

const (
	// WearsNothing is a body with no suit.
	WearsNothing Wearing = iota

	// WearsOpen is a body in a suit with the helmet open, which protects from nothing.
	WearsOpen

	// WearsSealed is a body in a suit with the helmet shut, in the air of the room it starts in.
	WearsSealed
)

// Actor is a body sharing the map with the scenario's npc. It is either another
// npc or a scripted body standing in for the player: one that walks in straight lines, makes
// no attempt to avoid anything, and stands still once it runs out of inputs.
type Actor struct {
	Name     string
	Start    math.Vector
	Inputs   []Input
	Scripted bool

	// Carrier makes the body the infected one that the player is: the world sees it as the
	// controlled body, and it infects the actor named in Infects (the infection system).
	// It is a scripted body, and a scenario has at most one.
	Carrier bool

	// Infects is the name of the actor that a carrier infects: on every update that nobody is being
	// infected and it could begin on them (world.StartInfection), it does, as a player chooses Infect
	// from the menu. A carrier that infects nobody stands, walks, and runs as it was told. Nobody is
	// infected by being near.
	Infects  string
	Behavior npc.Behavior // ignored by scripted bodies

	// Raises is the tile of an alarm that a carrier raises, once, on the first update that it is
	// within reach of it, as a player chooses Raise alarm from the menu (world.Interact). Nil is none.
	Raises *maps.Tile

	// Wears is the suit the body starts in. A scenario with a suit is run on a world of its own,
	// and says the health the body ended with.
	Wears Wearing

	// Run makes a scripted body walk with the direction scaled by 1.5, as the shift key does,
	// so that it settles at the speed of the full WalkSpeed, which is a run to the npcs
	// (Tuning.Suspicion.RunningSpeed).
	Run bool

	// Carries is the objects that the body starts with in its inventory. A scenario with any is
	// run on a world of its own.
	Carries []world.ObjectKind

	// Facing is the way the body is turned when a run starts, and zero is up, as a body faces
	// at zero rotation. An npc sees what is in front of it (Tuning.Suspicion.SightHalfAngle).
	Facing math.Vector

	// Role is the role of the body, and StartStep the step of its routine that it begins at
	// (npc.Spawn). A body of a role that keeps a routine (Scenario.Base.Routines) walks it
	// until the run is over, and a scenario with one runs for all of its DurationMs.
	Role      world.Role
	StartStep int

	// Robot makes the body a robot vacuum (npc.CreateRobot) in place of a scientist: it cleans
	// room after room and flees the infected, and is never idle, so a scenario with one runs for
	// all of its DurationMs. It is not scripted, and is no carrier.
	Robot bool

	// Suspicion is the level, in points, that the body starts the run with (world.SetSuspicion): at
	// Tuning.Suspicion.WatchAt or more it watches the carrier from the first update. It is ignored by
	// scripted bodies, which keep none.
	Suspicion int64
}

type Scenario struct {
	Name       string
	Start      math.Vector
	Inputs     []Input
	Behavior   npc.Behavior
	Others     []Actor
	DurationMs int64

	// Wears is the suit that the npc of the scenario starts in (Actor.Wears), and Suspicion the
	// level it starts with (Actor.Suspicion).
	Wears     Wearing
	Suspicion int64

	// Breaches are the walls and doors that go during the run. A scenario with any is run
	// on a map and a world of its own, so nothing of it is left for the next scenario.
	Breaches []Breach

	// Base is what the scenario places over the map, as a level does (level.PlaceBase): air
	// locks, switches, surface, vents, objects, and rovers, which are laid over those of the
	// level the simulation was made of. Its tile map, player, and npcs are not used. A scenario
	// that places anything is run on a world of its own, like one with a breach, and what the
	// world would not make is Result.Problems.
	Base level.Level

	// Releases are the puffs of poison that are let go during the run. Like a breach, one
	// puts a scenario on a map and a world of its own, whose motes draw on Seed (zero is the
	// default seed of the world), so that the same scenario infects the same bodies.
	Releases []Release
	Seed     int64

	// Setup is called with the world a scenario is run on, once it is made and before anyone is in
	// it, to change what the scenario needs: its tuning, or what is in a locker. It puts the
	// scenario on a world of its own.
	Setup func(ctx *world.World)

	// Each is called with the world after every update, for a test to measure what a run does
	// not. It has no effect on the run, and the scenarios of the simulator have none.
	Each func(ctx *world.World, timeMs int64)

	// RemoveArrived takes an npc off the map once it has nowhere left to go: nothing collides
	// with it or keeps clear of it from then on. Comparing a run with and without it shows
	// how much of the trouble in the run comes from npcs standing where they arrived.
	RemoveArrived bool
}

// placesBase returns true if the scenario places anything over the map.
func (s Scenario) placesBase() bool {
	b := s.Base
	return len(b.AirLocks) > 0 || len(b.Switches) > 0 || len(b.RoverDoors) > 0 || len(b.Outdoors) > 0 || len(b.Vents) > 0 ||
		len(b.LooseVents) > 0 || len(b.Objects) > 0 || len(b.Rovers) > 0 ||
		len(b.Routines) > 0 || len(b.Lockers) > 0 || len(b.Terminals) > 0 || len(b.Alarms) > 0 || s.Setup != nil
}

// laidOver returns the level with what the scenario places added to it, on the tile map given.
func (s Scenario) laidOver(lvl level.Level, tileMap *maps.TileMap) level.Level {
	b := s.Base

	lvl.TileMap = tileMap
	lvl.Rovers = append(slices.Clone(lvl.Rovers), b.Rovers...)
	lvl.Objects = append(slices.Clone(lvl.Objects), b.Objects...)
	lvl.AirLocks = append(slices.Clone(lvl.AirLocks), b.AirLocks...)
	lvl.RoverDoors = append(slices.Clone(lvl.RoverDoors), b.RoverDoors...)
	lvl.Switches = append(slices.Clone(lvl.Switches), b.Switches...)
	lvl.Outdoors = append(slices.Clone(lvl.Outdoors), b.Outdoors...)
	lvl.Vents = append(slices.Clone(lvl.Vents), b.Vents...)
	lvl.LooseVents = append(slices.Clone(lvl.LooseVents), b.LooseVents...)
	lvl.Lockers = append(slices.Clone(lvl.Lockers), b.Lockers...)
	lvl.Terminals = append(slices.Clone(lvl.Terminals), b.Terminals...)
	lvl.Alarms = append(slices.Clone(lvl.Alarms), b.Alarms...)
	lvl.Routines = append(slices.Clone(lvl.Routines), b.Routines...)

	return lvl
}

// hasCarrier returns true if one of the bodies of the scenario is a carrier. What it infects
// stays infected, so a scenario with one is run on a world of its own, like one with a breach.
func (s Scenario) hasCarrier() bool {
	if s.Wears != WearsNothing {
		return true
	}

	for _, actor := range s.Others {
		if actor.Wears != WearsNothing || len(actor.Carries) > 0 {
			return true
		}
	}

	for _, actor := range s.Others {
		if actor.Carrier {
			return true
		}
	}

	return false
}
