package simulation

import (
	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/efritz/lunar-fever/internal/game/world/level"
)

// suspicionWatch notes how suspicious each npc of a run gets: its peak, and the update it begins
// to watch in. It notes nothing in a world with no player, whose npcs suspect nobody.
type suspicionWatch struct {
	ctx    *world.World
	actors []*actorState
	peaks  []int64
	began  []int64
}

func newSuspicionWatch(ctx *world.World, actors []*actorState) *suspicionWatch {
	w := &suspicionWatch{ctx: ctx, actors: actors, peaks: make([]int64, len(actors)), began: make([]int64, len(actors))}
	for i := range w.began {
		w.began[i] = -1
	}

	return w
}

// watch notes the levels as of the end of an update at a time, and returns true if any npc is
// suspicious still, so that a run in which one is has not ended.
func (w *suspicionWatch) watch(timeMs int64) bool {
	if _, ok := w.ctx.Controlled(); !ok {
		return false
	}

	suspicious := false
	for i, actor := range w.actors {
		if actor.path == nil {
			continue
		}

		points := world.Suspicion(w.ctx, actor.entity)
		w.peaks[i] = max(w.peaks[i], points)
		suspicious = suspicious || points > 0

		if _, watching := world.Watching(w.ctx, actor.entity); watching && w.began[i] < 0 {
			w.began[i] = timeMs
		}
	}

	return suspicious
}

// records returns what was noted for each npc that is not a scripted body, in the order of the
// actors, and nothing for a run with no player.
func (w *suspicionWatch) records() []SuspicionRecord {
	if _, ok := w.ctx.Controlled(); !ok {
		return nil
	}

	var records []SuspicionRecord
	for i, actor := range w.actors {
		if actor.path != nil {
			records = append(records, SuspicionRecord{Actor: actor.spec.Name, PeakPoints: w.peaks[i], WatchAtMs: w.began[i]})
		}
	}

	return records
}

// handlerRoutine returns a routine of the freight handler between two stops in a column of the
// test map: of room A for a column up to 5, and of room B past it.
func handlerRoutine(col int) world.Routine {
	return world.Routine{Role: world.RoleFreightHandler, Steps: []world.Step{
		{Stop: world.Stop{Name: "one", Tile: maps.Tile{Row: 1, Col: col}, DwellMs: 1000}},
		{Stop: world.Stop{Name: "two", Tile: maps.Tile{Row: 5, Col: col}, DwellMs: 1000}},
	}}
}

// SuspicionScenarios returns the scenarios in which a scripted body that is infected, and stands
// in for the player, goes back and forth in room A in front of the npcs, on the map built by
// maps.NewTestMap. Each npc watches what is in front of it: the one of the scenario faces up, and
// the carrier is on the row above it. They are kept apart from the fixed scenarios for the
// reason the poison scenarios are.
func SuspicionScenarios() []Scenario {
	// The carrier goes up and down a row, which for row 3 is two tiles from the npc on row 5 and
	// out of the reach of its infection, sixteen legs of up to four tiles each
	legs := func(row, farCol int) []Input {
		var inputs []Input
		for i := range 16 {
			col := farCol
			if i%2 == 1 {
				col = 1
			}

			inputs = append(inputs, Input{AtMs: 0, Target: maps.TileCenter(row, col)})
		}

		return inputs
	}

	carrier := func(name string, row, farCol int, with Actor) Actor {
		with.Name, with.Scripted, with.Carrier = name, true, true
		with.Start, with.Inputs = maps.TileCenter(row, 1), legs(row, farCol)

		return with
	}

	return []Scenario{
		// The carrier walks past an npc that watches the row it walks on
		{
			Name: "suspicion-walks", Start: maps.TileCenter(5, 3), DurationMs: 30000,
			Others: []Actor{carrier("carrier", 3, 5, Actor{})},
		},

		// The same, running: the npc grows suspicious, and begins to watch
		{
			Name: "suspicion-runs", Start: maps.TileCenter(5, 3), DurationMs: 30000,
			Others: []Actor{carrier("carrier", 3, 5, Actor{Run: true})},
		},

		// Walking, with a charge on it: which is read as quickly as a run is, and quicker
		{
			Name: "suspicion-charge", Start: maps.TileCenter(5, 3), DurationMs: 30000,
			Others: []Actor{carrier("carrier", 3, 5, Actor{Carries: []world.ObjectKind{world.ObjectCharge}})},
		},

		// Running in the half of room A that is behind a wall stub from the npc, which sees
		// nothing of it
		{
			Name: "suspicion-hidden", Start: maps.TileCenter(4, 2), DurationMs: 30000,
			Others: []Actor{carrier("carrier", 1, 3, Actor{Run: true})},
		},

		// The carrier infects the npc beside it with another three tiles from it in the open,
		// turned toward it: that one watches before the infection is done
		{
			Name: "suspicion-infects", Start: maps.TileCenter(4, 3), DurationMs: 30000,
			Others: []Actor{
				{Name: "carrier", Start: maps.TileCenter(4, 2), Scripted: true, Carrier: true, Infects: "npc"},
				{Name: "witness", Start: maps.TileCenter(4, 5), Facing: math.Vector{X: -1}},
			},
		},

		// The same, with the witness on the other side of the wall stub, which sees nothing of it
		{
			Name: "suspicion-infects-hidden", Start: maps.TileCenter(2, 3), DurationMs: 30000,
			Others: []Actor{
				{Name: "carrier", Start: maps.TileCenter(2, 2), Scripted: true, Carrier: true, Infects: "npc"},
				{Name: "witness", Start: maps.TileCenter(3, 2)},
			},
		},

		// The carrier stands beside a calm npc and infects it, as a player who is not seen does
		{
			Name: "suspicion-beside-calm", Start: maps.TileCenter(4, 3), DurationMs: 30000,
			Others: []Actor{{Name: "carrier", Start: maps.TileCenter(4, 2), Scripted: true, Carrier: true, Infects: "npc"}},
		},

		// The same beside an npc that watches it: it backs out of the reach of the infection into
		// the open room, which lets it go, and is not infected
		{
			Name: "suspicion-beside-watcher", Start: maps.TileCenter(4, 3), DurationMs: 30000, Suspicion: world.SuspicionMax,
			Others: []Actor{{Name: "carrier", Start: maps.TileCenter(4, 2), Scripted: true, Carrier: true, Infects: "npc"}},
		},

		// The same with the watcher at the end of the closet, a dead end a tile wide, and the carrier
		// between it and the way out: it backs to the wall, is cornered in reach, and is infected
		{
			Name: "suspicion-beside-cornered", Start: maps.TileCenter(11, 1), DurationMs: 30000, Suspicion: world.SuspicionMax,
			Others: []Actor{{Name: "carrier", Start: maps.TileCenter(12, 1), Scripted: true, Carrier: true, Infects: "npc"}},
		},

		// The carrier walks past the npc with the badge of a freight handler, whose routine goes to
		// room B only: it is out of place in room A, and is watched for it
		{
			Name: "suspicion-out-of-place", Start: maps.TileCenter(5, 3), DurationMs: 30000,
			Base:   level.Level{Routines: []world.Routine{handlerRoutine(8)}},
			Others: []Actor{carrier("carrier", 3, 5, Actor{Role: world.RoleFreightHandler})},
		},

		// The same, with the routine going to room A: the handler is where its role goes
		{
			Name: "suspicion-in-place", Start: maps.TileCenter(5, 3), DurationMs: 30000,
			Base:   level.Level{Routines: []world.Routine{handlerRoutine(3)}},
			Others: []Actor{carrier("carrier", 3, 5, Actor{Role: world.RoleFreightHandler})},
		},

		// The carrier runs back and forth in front of the npc and then off down to room C. The npc,
		// wary of what it saw, goes to raise the nearest alarm, which is the one in room B through the
		// door and not the one at the far end of room C, once it is calm enough to go on
		{
			Name: "suspicion-alarm", Start: maps.TileCenter(5, 3), DurationMs: 40000,
			Base: level.Level{Alarms: []maps.Tile{{Row: 1, Col: 8}, {Row: 12, Col: 10}}},
			Others: []Actor{{
				Name: "carrier", Scripted: true, Carrier: true, Run: true, Start: maps.TileCenter(3, 1),
				Inputs: append(legs(3, 5)[:4], Input{AtMs: 0, Target: maps.TileCenter(10, 4)}),
			}},
		},

		// Two npcs see a run, and one of them is turned the other way
		{
			Name: "suspicion-looks-away", Start: maps.TileCenter(5, 3), DurationMs: 30000,
			Others: []Actor{
				carrier("carrier", 3, 5, Actor{Run: true}),
				{Name: "away", Start: maps.TileCenter(5, 2), Facing: math.Vector{Y: 1}},
			},
		},
	}
}
