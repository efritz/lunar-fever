package simulation

import (
	"fmt"
	"slices"
	"strings"

	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/maps/rooms"
	"github.com/efritz/lunar-fever/internal/game/world"
)

// Breach takes away the wall or door on an edge of the map part way through a run. The edge
// is named the way maps.TileMap.SetEdge is told of one. It goes between two updates: before
// the first update that begins at or after AtMs.
type Breach struct {
	AtMs     int64
	Row, Col int
	Edge     maps.TileEdge
}

// BreachRecord is what became of one breach of a scenario.
type BreachRecord struct {
	Breach

	// TimeMs is when the breach was made, which is the start of an update.
	TimeMs int64

	// Applied is false if nothing stood on the edge, in which case nothing changed.
	Applied bool

	// Sides and Merges are what the world said of the breach: the rooms on the two sides of
	// the edge and their pressures before it went, and the rooms that are gone because of it.
	Sides  [2]world.BreachSide
	Merges []rooms.Merge

	// Rooms is how many rooms the map has once the breach is made.
	Rooms int
}

func edgeName(edge maps.TileEdge) string {
	if edge == maps.EastEdge {
		return "east"
	}

	return "south"
}

func (r BreachRecord) String() string {
	at := fmt.Sprintf("%dms (%d,%d) %s", r.TimeMs, r.Row, r.Col, edgeName(r.Edge))
	if !r.Applied {
		return at + " | nothing on that edge"
	}

	side := func(side world.BreachSide) string {
		if side.Room == rooms.Outside {
			return "outside"
		}

		return fmt.Sprintf("room %d at %.2f", side.Room, side.Pressure)
	}

	merged := "no rooms merged"
	if len(r.Merges) > 0 {
		var merges []string
		for _, merge := range r.Merges {
			merges = append(merges, fmt.Sprintf("room %d into room %d", merge.From, merge.Into))
		}
		merged = strings.Join(merges, ", ")
	}

	return fmt.Sprintf("%s | %s / %s | %s | %d rooms", at, side(r.Sides[0]), side(r.Sides[1]), merged, r.Rooms)
}

// RoomEnd is a room that had lost air by the end of a run, and the pressure it was left at.
type RoomEnd struct {
	ID       rooms.ID
	Pressure float32
}

// Breached returns true if a breach of the run took something away. The lines that say what
// the air did are printed only for such a run, so that a run without one prints what it
// always has.
func (r Result) Breached() bool {
	return slices.ContainsFunc(r.Breaches, func(record BreachRecord) bool { return record.Applied })
}

// Outside counts the bodies that ended the run off the floor of the base.
func (r Result) Outside() int {
	outside := 0
	for _, track := range r.Tracks {
		if track.Metrics().EndedOutside {
			outside++
		}
	}

	return outside
}

// AirString says what the air of the base did over a run with a breach: the rooms that lost
// some, how many bodies ended outside, and the fastest that a burst carried any of them.
func (r Result) AirString() string {
	lost := "no room lost air"
	if len(r.Vented) > 0 {
		var vented []string
		for _, room := range r.Vented {
			vented = append(vented, fmt.Sprintf("room %d at %.2f", room.ID, room.Pressure))
		}
		lost = strings.Join(vented, ", ")
	}

	peak := float32(0)
	for _, track := range r.Tracks {
		peak = max(peak, track.Metrics().PeakSweptSpeed)
	}

	return fmt.Sprintf("%s | %d of %d bodies outside | peak swept speed %.3f", lost, r.Outside(), len(r.Tracks), peak)
}

// SweptString says how a burst of air moved one body, which must have been swept.
func (m Metrics) SweptString() string {
	ended := fmt.Sprintf("ended in room %d", m.EndRoom)
	if m.EndedOutside {
		ended = "ended outside"
	}

	return fmt.Sprintf("%dms | displaced %.0f | peak speed %.3f | %s", m.SweptMs, m.SweptDisplacement, m.PeakSweptSpeed, ended)
}

// copyTileMap returns a map with the same tiles that shares nothing with the one given.
func copyTileMap(tileMap *maps.TileMap) *maps.TileMap {
	tiles := maps.NewTileMap(tileMap.Width(), tileMap.Height())
	for row := range tileMap.Height() {
		for col := range tileMap.Width() {
			tiles.SetBits(row, col, tileMap.GetBits(row, col))
		}
	}

	return tiles
}

// breach makes one breach of a scenario and says what came of it.
func (s *Simulation) breach(breach Breach, timeMs int64) BreachRecord {
	record := BreachRecord{Breach: breach, TimeMs: timeMs}

	s.breached = nil
	if record.Applied = world.Breach(s.ctx, breach.Row, breach.Col, breach.Edge); record.Applied && s.breached != nil {
		record.Sides, record.Merges = s.breached.Sides, s.breached.Merges
	}
	record.Rooms = len(s.ctx.Rooms.Rooms())

	// The bodies of the wall are gone. One left in the list would still be touched, and
	// still be the nearest obstacle, where there is now a gap.
	s.obstacles = slices.DeleteFunc(s.obstacles, func(obstacle staticBody) bool {
		_, ok := s.ctx.PhysicsComponentManager.GetComponent(obstacle.entity)
		return !ok
	})

	return record
}

// vented returns the rooms that have less air than a sealed room, in the order of their ids.
func (s *Simulation) vented() []RoomEnd {
	var vented []RoomEnd
	for _, room := range s.ctx.Rooms.Rooms() {
		if pressure := s.ctx.RoomState(room.ID).Pressure; pressure < 1 {
			vented = append(vented, RoomEnd{ID: room.ID, Pressure: pressure})
		}
	}

	return vented
}

// breachEdge returns the two ends of an edge of the map in world space.
func breachEdge(breach Breach) (from, to [2]float32) {
	const tile = float32(constants.TileSize)

	x, y := float32(breach.Col)*tile, float32(breach.Row)*tile
	if breach.Edge == maps.EastEdge {
		return [2]float32{x + tile, y}, [2]float32{x + tile, y + tile}
	}

	return [2]float32{x, y + tile}, [2]float32{x + tile, y + tile}
}

// BreachScenarios returns the scenarios in which a wall or door of the map built by
// maps.NewTestMap goes during the run. Like the fixed scenarios, their positions only mean
// something on that map. They are kept apart from the fixed scenarios so that what those
// print stays what a change to npc movement is compared against.
func BreachScenarios() []Scenario {
	click := func(atMs int64, row, col int) Input {
		return Input{AtMs: atMs, Target: maps.TileCenter(row, col)}
	}
	npc := func(name string, row, col int, inputs ...Input) Actor {
		return Actor{Name: name, Start: maps.TileCenter(row, col), Inputs: inputs}
	}

	var (
		hullA  = Breach{Row: 0, Col: 1, Edge: maps.SouthEdge} // the hull above the top left tile of room A
		wallAB = Breach{Row: 1, Col: 5, Edge: maps.EastEdge}  // the wall between the top rows of rooms A and B
		doorAB = Breach{Row: 3, Col: 5, Edge: maps.EastEdge}  // the door between rooms A and B
		open   = Breach{Row: 2, Col: 2, Edge: maps.EastEdge}  // between two tiles of room A, where nothing stands
	)
	at := func(atMs int64, breach Breach) Breach {
		breach.AtMs = atMs
		return breach
	}

	return []Scenario{
		// A hole in the hull of a room of npcs with nowhere to go: the nearest are carried
		// out, the rest are dragged toward it, and the one next door is left alone
		{
			Name: "breach-hull-idle", Start: maps.TileCenter(1, 3), DurationMs: 15000,
			Others: []Actor{
				npc("npc-2", 2, 2),
				npc("npc-3", 4, 4),
				npc("npc-4", 5, 1),
				npc("neighbor", 3, 8),
			},
			Breaches: []Breach{at(1000, hullA)},
		},

		// The same hole while an npc crosses the room on its way to room C
		{
			Name: "breach-hull-walking", Start: maps.TileCenter(1, 5), Inputs: []Input{click(0, 12, 3)}, DurationMs: 40000,
			Breaches: []Breach{at(500, hullA)},
		},

		// A wall between two rooms that both have their air: nobody is pushed, and the npc
		// on its way round by the door goes through the gap, on a mesh that was built
		// again while it and another were walking
		{
			Name: "breach-wall-shortcut", Start: maps.TileCenter(1, 2), Inputs: []Input{click(0, 1, 9)}, DurationMs: 20000,
			Others:   []Actor{npc("npc-2", 5, 9, click(0, 5, 3))},
			Breaches: []Breach{at(400, wallAB)},
		},

		// A door that goes while an npc is in its doorway
		{
			Name: "breach-door-walking", Start: maps.TileCenter(3, 3), Inputs: []Input{click(0, 3, 8)}, DurationMs: 20000,
			Breaches: []Breach{at(1400, doorAB)},
		},

		// Room A is emptied through its hull, and then the wall between it and room B
		// goes: what is in B is pulled through the gap and on toward the hole in the hull
		{
			Name: "breach-hull-then-wall", Start: maps.TileCenter(2, 7), DurationMs: 30000,
			Others: []Actor{
				npc("npc-2", 4, 9),
				npc("room-c", 10, 5),
			},
			Breaches: []Breach{at(0, hullA), at(8000, wallAB)},
		},

		// An edge with nothing on it: the run is that of the same walk with no breach
		{
			Name: "breach-nothing", Start: maps.TileCenter(1, 2), Inputs: []Input{click(0, 1, 9)}, DurationMs: 20000,
			Breaches: []Breach{at(400, open)},
		},

		// A hole that is there before the first update
		{
			Name: "breach-at-start", Start: maps.TileCenter(2, 2), Inputs: []Input{click(0, 3, 8)}, DurationMs: 30000,
			Others:   []Actor{npc("npc-2", 4, 3)},
			Breaches: []Breach{at(0, hullA)},
		},
	}
}
