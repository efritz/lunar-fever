package simulation

import (
	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/efritz/lunar-fever/internal/game/world/motes"
)

// Release lets a puff of poison go at a point part way through a run. It goes between two
// updates: before the first update that begins at or after AtMs.
type Release struct {
	AtMs  int64
	Point math.Vector
	Count int
}

// ReleaseRecord is what became of one release of a scenario.
type ReleaseRecord struct {
	Release

	// TimeMs is when it was let go, which is the start of an update, and Made how many
	// motes the world made of the Count it was asked for.
	TimeMs int64
	Made   int
}

// InfectionRecord says that a body was infected, and by the end of which update.
type InfectionRecord struct {
	// Actor is the name of the body, as in Actor.Name.
	Actor  string
	TimeMs int64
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

		// A scientist who walks through a puff that hangs in the middle of the room
		{
			Name: "poison-walker", Start: maps.TileCenter(5, 1), Inputs: []Input{click(0, 1, 5)}, DurationMs: 30000, Seed: 1,
			Releases: []Release{puff(0, 3, 3, 80)},
		},

		// Dust and no poison: a release of nothing leaves the run what it was, and prints
		// nothing of poison
		{
			Name: "poison-none", Start: maps.TileCenter(3, 2), Inputs: []Input{click(0, 3, 4)}, DurationMs: 10000, Seed: 1,
			Releases: []Release{puff(0, 3, 3, 0)},
		},
	}
}
