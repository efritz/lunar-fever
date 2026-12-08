package simulation

import (
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/world/level"
)

// AirLockScenarios returns the scenarios of the map built by maps.NewAirLockTestMap, a row of
// two rooms with an air lock between them. Their positions only mean something on that map.
// They are kept apart from the fixed scenarios so that what those print stays what a change
// to npc movement is compared against.
func AirLockScenarios() []Scenario {
	click := func(row, col int) Input {
		return Input{Target: maps.TileCenter(row, col)}
	}
	npc := func(name string, row, col int, inputs ...Input) Actor {
		return Actor{Name: name, Start: maps.TileCenter(row, col), Inputs: inputs}
	}

	var (
		base  = level.Level{AirLocks: []maps.Tile{maps.AirLockTestChamber}}
		hullB = Breach{EdgeRef: maps.EdgeRef{Row: 0, Col: 7, Edge: maps.SouthEdge}} // the hull above room B
	)

	return []Scenario{
		// Room A has its air and room B has none: the npc goes through the chamber from room A
		// to room B, and the air of room A is where it was
		{
			Name: "air-lock-out", Start: maps.TileCenter(2, 2), Inputs: []Input{click(2, 8)}, DurationMs: 30000,
			Base: base, Breaches: []Breach{hullB},
		},

		// The same walk onto the surface in a suit: with the helmet shut the npc comes out
		// whole, with it open it is as hurt as with none
		{
			Name: "air-lock-out-sealed", Start: maps.TileCenter(2, 2), Inputs: []Input{click(2, 8)}, DurationMs: 30000,
			Base: base, Breaches: []Breach{hullB}, Wears: WearsSealed,
		},
		{
			Name: "air-lock-out-open", Start: maps.TileCenter(2, 2), Inputs: []Input{click(2, 8)}, DurationMs: 30000,
			Base: base, Breaches: []Breach{hullB}, Wears: WearsOpen,
		},

		// Two npcs go through from both sides at once, each stopped by the door of the other
		{
			Name: "air-lock-both-ways", Start: maps.TileCenter(2, 2), Inputs: []Input{click(2, 8)}, DurationMs: 40000,
			Others: []Actor{npc("npc-2", 2, 8, click(2, 2))},
			Base:   base,
		},

		// The same with room B breached, which the one who comes from room B has no air in. The
		// chamber is brought to the air of each side before its door opens, and room A keeps its
		// air, which fell to 0.84 when an npc came in with the door of the vacuum open
		{
			Name: "air-lock-both-ways-breached", Start: maps.TileCenter(2, 2), Inputs: []Input{click(2, 8)}, DurationMs: 60000,
			Others: []Actor{npc("npc-2", 2, 8, click(2, 2))},
			Base:   base, Breaches: []Breach{hullB},
		},
	}
}
