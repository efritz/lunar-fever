package simulation

import (
	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/efritz/lunar-fever/internal/game/world/level"
	"github.com/efritz/lunar-fever/internal/game/world/motes"
)

// Release lets a puff of poison go at a point part way through a run. It goes between two
// updates: before the first update that begins at or after AtMs.
//
// A release with a Direction is a spore and not a puff: it is launched from the point the way
// the direction points ([motes.Motes.Launch]), and becomes its puff where it ends.
type Release struct {
	AtMs  int64
	Point math.Vector
	Count int

	// Direction is the way a spore goes, or zero for a puff of Count motes.
	Direction math.Vector
}

// Spore returns true if the release launches a spore.
func (r Release) Spore() bool { return r.Direction != (math.Vector{}) }

// ReleaseRecord is what became of one release of a scenario.
type ReleaseRecord struct {
	Release

	// TimeMs is when it was let go, which is the start of an update, and Made how many
	// motes the world made of the Count it was asked for, or one for a spore.
	TimeMs int64
	Made   int
}

// InfectionRecord says that a body was infected, and by the end of which update.
type InfectionRecord struct {
	// Actor is the name of the body, as in Actor.Name.
	Actor  string
	TimeMs int64
}

// VentArrival says that poison was in the room at the second end of a vent of the scenario at
// the end of an update, the first that it was. Poison that infects a body in the update that it
// arrives is used up, and is not seen. Vent is its place among the vents the world made.
type VentArrival struct {
	Vent   int
	TimeMs int64
}

// ventWatch finds when poison first reaches the room at the second end of each vent.
type ventWatch struct {
	ctx     *world.World
	arrived []bool
}

func newVentWatch(ctx *world.World) *ventWatch {
	return &ventWatch{ctx: ctx, arrived: make([]bool, len(ctx.Vents()))}
}

// watch adds an arrival for each vent that poison has reached since it was last asked. The
// room is asked of the partition each time, so a breach that changes the rooms is followed.
func (v *ventWatch) watch(arrivals []VentArrival, timeMs int64) []VentArrival {
	if v.ctx.Motes.Count(motes.Poison) == 0 {
		return arrivals
	}

	for i, vent := range v.ctx.Vents() {
		if v.arrived[i] {
			continue
		}

		room := v.ctx.Rooms.At(vent.Ends[1].Row, vent.Ends[1].Col)
		for _, mote := range v.ctx.Motes.All() {
			if mote.Kind == motes.Poison && v.ctx.Rooms.AtPoint(mote.Pos) == room {
				v.arrived[i] = true
				arrivals = append(arrivals, VentArrival{Vent: i, TimeMs: timeMs})
				break
			}
		}
	}

	return arrivals
}

// Poisoned returns true if a release of the run made any poison. The lines that say what the
// poison did are printed only for such a run, so that a run without one prints what it always
// has.
func (r Result) Poisoned() bool {
	for _, record := range r.Releases {
		if record.Made > 0 {
			return true
		}
	}

	return false
}

// release lets one release of a scenario go and says what came of it.
func (s *Simulation) release(release Release, timeMs int64) ReleaseRecord {
	if release.Spore() {
		s.ctx.Motes.Launch(release.Point, release.Direction)
		return ReleaseRecord{Release: release, TimeMs: timeMs, Made: 1}
	}

	return ReleaseRecord{
		Release: release,
		TimeMs:  timeMs,
		Made:    world.Emit(s.ctx, motes.Poison, release.Point, release.Count),
	}
}

// infections returns the actors that the world has said were infected since it was last
// asked, in the order they were infected, as of the end of an update at the given time.
func (s *Simulation) infections(actors []*actorState, timeMs int64) []InfectionRecord {
	var records []InfectionRecord
	for _, infected := range s.infected {
		// A scientist that is not one of the actors of the run is not part of it
		if i, ok := s.actorAt[infected]; ok {
			records = append(records, InfectionRecord{Actor: actors[i].spec.Name, TimeMs: timeMs})
		}
	}

	s.infected = s.infected[:0]
	return records
}

// PoisonScenarios returns the scenarios in which poison is let go during the run, on the map
// built by maps.NewTestMap. Like the fixed scenarios, their positions only mean something on
// that map, and they are kept apart from them so that what those print stays what a change to
// npc movement is compared against.
func PoisonScenarios() []Scenario {
	click := func(atMs int64, row, col int) Input {
		return Input{AtMs: atMs, Target: maps.TileCenter(row, col)}
	}
	npc := func(name string, row, col int, inputs ...Input) Actor {
		return Actor{Name: name, Start: maps.TileCenter(row, col), Inputs: inputs}
	}

	puff := func(atMs int64, row, col, count int) Release {
		return Release{AtMs: atMs, Point: maps.TileCenter(row, col), Count: count}
	}

	spore := func(atMs int64, row, col int, direction math.Vector) Release {
		return Release{AtMs: atMs, Point: maps.TileCenter(row, col), Count: 1, Direction: direction}
	}

	hullA := Breach{AtMs: 0, EdgeRef: maps.EdgeRef{Row: 0, Col: 1, Edge: maps.SouthEdge}} // the hull above the top left tile of room A

	return []Scenario{
		// A puff in the middle of room A, with three scientists near it who are standing
		// still, and two out of its reach: one at the far side of the room, and one in room B
		// with the door shut
		{
			Name: "poison-room", Start: maps.TileCenter(2, 3), DurationMs: 30000, Seed: 1,
			Others: []Actor{
				npc("npc-2", 4, 3),
				npc("npc-3", 3, 4),
				npc("far", 5, 1),
				npc("neighbor", 3, 8),
			},
			Releases: []Release{puff(500, 3, 3, 80)},
		},

		// The same puff, with a hole in the hull of the room from the first update: the air
		// that takes the poison takes it out through the hole, and infects fewer
		{
			Name: "poison-breach", Start: maps.TileCenter(4, 3), DurationMs: 30000, Seed: 1,
			Others: []Actor{
				npc("npc-2", 3, 4),
				npc("far", 5, 1),
				npc("neighbor", 3, 8),
			},
			Releases: []Release{puff(0, 3, 3, 80)},
			Breaches: []Breach{hullA},
		},

		// A puff in room A, and a vent from room A to room B whose door is shut: some of the
		// poison goes through the vent and turns up in room B, and the run prints when. The
		// scientist in room B is a few tiles from the grate and may or may not be reached
		{
			Name: "poison-vent", Start: maps.TileCenter(3, 3), DurationMs: 30000, Seed: 1,
			Others: []Actor{
				npc("far", 5, 1),
				npc("neighbor", 3, 8),
			},
			Base:     level.Level{Vents: [][2]maps.Tile{{{Row: 2, Col: 4}, {Row: 2, Col: 7}}}},
			Releases: []Release{puff(500, 2, 3, 80)},
		},

		// A scientist who walks through a puff that hangs in the middle of the room
		{
			Name: "poison-walker", Start: maps.TileCenter(5, 1), Inputs: []Input{click(0, 1, 5)}, DurationMs: 30000, Seed: 1,
			Releases: []Release{puff(0, 3, 3, 80)},
		},

		// A spore launched east along room A from its west side: it meets the shut door of the
		// east wall of the room, and puffs there, and infects the scientists near that and not
		// those who are out of its reach
		{
			Name: "poison-spore", Start: maps.TileCenter(3, 1), DurationMs: 30000, Seed: 1,
			Others: []Actor{
				npc("npc-2", 3, 5),
				npc("npc-3", 4, 5),
				npc("far", 5, 1),
				npc("neighbor", 3, 8),
			},
			Releases: []Release{spore(500, 3, 1, math.Vector{X: 1})},
		},

		// Dust and no poison: a release of nothing leaves the run what it was, and prints
		// nothing of poison
		{
			Name: "poison-none", Start: maps.TileCenter(3, 2), Inputs: []Input{click(0, 3, 4)}, DurationMs: 10000, Seed: 1,
			Releases: []Release{puff(0, 3, 3, 0)},
		},
	}
}

// InfectionScenarios returns the scenarios in which a scripted body that is infected, and
// stands in for the player, infects the scientists near it, on the map built by
// maps.NewTestMap. They are kept apart from the fixed scenarios for the reason the poison
// scenarios are.
func InfectionScenarios() []Scenario {
	npc := func(name string, row, col int) Actor {
		return Actor{Name: name, Start: maps.TileCenter(row, col)}
	}
	carrier := func(row, col int, inputs ...Input) Actor {
		return Actor{Name: "carrier", Start: maps.TileCenter(row, col), Inputs: inputs, Scripted: true, Carrier: true}
	}

	return []Scenario{
		// The carrier stands in room A. The main npc is beside it and is infected; one is
		// just below it, behind a wall stub; one is at the far side of the room
		{
			Name: "carrier-stands", Start: maps.TileCenter(2, 3), DurationMs: 30000,
			Others: []Actor{
				carrier(2, 2),
				npc("behind", 3, 2),
				npc("far", 5, 5),
			},
		},

		// The carrier stands beside the one npc there is, which is infected, and so there is no
		// host left that is not infected: the fever wins
		{
			Name: "carrier-spreads", Start: maps.TileCenter(2, 3), DurationMs: 30000,
			Others: []Actor{carrier(2, 2)},
		},

		// The carrier is in room A when the hull above it is breached, with an npc far from it
		// that is not infected: the air goes, and the carrier dies of it with
		// nobody infected, which is the loss of the game
		{
			Name: "carrier-vented", Start: maps.TileCenter(5, 5), DurationMs: 60000,
			Others: []Actor{carrier(1, 2)},
			Breaches: []Breach{
				{AtMs: 0, EdgeRef: maps.EdgeRef{Row: 0, Col: 1, Edge: maps.SouthEdge}},
				// A run that has a breach to come is not over, and this holds it open for as
				// long as it takes the air to be gone and the carrier to die of it
				{AtMs: 25000, EdgeRef: maps.EdgeRef{Row: 1, Col: 5, Edge: maps.EastEdge}},
			},
		},

		// The carrier walks down the room past the npc, which is in reach for a part of the
		// time it takes to infect, and is not infected
		{
			Name: "carrier-passes", Start: maps.TileCenter(3, 3), DurationMs: 30000,
			Others: []Actor{
				carrier(1, 4, Input{AtMs: 0, Target: maps.TileCenter(5, 4)}),
			},
		},
	}
}
