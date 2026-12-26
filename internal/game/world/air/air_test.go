package air

import (
	stdmath "math"
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/maps/rooms"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// What the air does to the bodies of a world, through every system, is followed by the
// tests of the decompression system in package world_test. These hold the numbers that
// only this package knows.

// testTuning returns the default numbers of the air, as a world would hold them.
func testTuning() *Tuning {
	numbers := DefaultTuning()
	return &numbers
}

// holedTestMap returns the test map with a hole in the hull above the top left tile of
// room A, the rooms of it, and the room that the hole lets out.
func holedTestMap(t *testing.T) (*maps.TileMap, *rooms.Partition, rooms.ID) {
	t.Helper()

	tileMap := maps.NewTestMap()
	tileMap.SetEdge(0, 1, maps.SouthEdge, maps.EdgeOpen)
	partition := rooms.Build(tileMap)

	room := partition.At(1, 1)
	require.NotEqual(t, rooms.Outside, room)
	return tileMap, partition, room
}

func TestAFullRoomPushesWithTheWholeForceAtItsHole(t *testing.T) {
	tileMap, partition, room := holedTestMap(t)

	a := New(partition, testTuning())
	a.VentOpenings(partition, tileMap)
	require.Len(t, a.Bursts, 1)
	assert.Equal(t, room, a.Bursts[0].Room)

	out := a.PressureForce(maps.TileCenter(1, 1))
	assert.Zero(t, out.X)
	assert.InDelta(t, -testTuning().BurstForce*testTuning().BurstSpike, out.Y, 0.001, "the spike, in the first moment")
	assert.True(t, a.Swept(maps.TileCenter(1, 1)))
}

func TestAChangeToTheTuningIsSeenByTheAirAndItsBursts(t *testing.T) {
	tileMap, partition, room := holedTestMap(t)
	numbers := testTuning()

	a := New(partition, numbers)
	a.VentOpenings(partition, tileMap)
	numbers.BurstForce = 4
	assert.InDelta(t, -4*numbers.BurstSpike, a.PressureForce(maps.TileCenter(1, 1)).Y, 0.001, "a burst under way")

	sealed := rooms.Build(maps.NewTestMap())
	b := New(sealed, numbers)
	b.roomState(room).Pressure = 0
	numbers.RefillPerSecond = 0.5
	assert.True(t, b.Refill(sealed, 1000))
	assert.InDelta(t, 0.5, b.RoomState(room).Pressure, 0.001, "a refill under way")
}

func TestAirTooThinForABurstIsGoneAtOnce(t *testing.T) {
	tileMap, partition, room := holedTestMap(t)

	a := New(partition, testTuning())
	a.roomState(room).Pressure = testTuning().MinBurstStrength / 2
	a.VentOpenings(partition, tileMap)

	assert.Empty(t, a.Bursts)
	assert.Zero(t, a.RoomState(room).Pressure)
}

func TestRoomsThatBecomeOneShareTheirAirByTheirSizes(t *testing.T) {
	a := New(rooms.Build(maps.NewTestMap()), testTuning())
	a.roomState(1).Pressure = 0
	a.roomState(2).Pressure = 0.4

	a.MergeRooms([]rooms.Room{{ID: 1, Tiles: 6}, {ID: 2, Tiles: 2}}, []rooms.Merge{{From: 2, Into: 1}})

	assert.InDelta(t, 0.1, a.RoomState(1).Pressure, 0.0001)
	assert.Zero(t, a.RoomState(2).Pressure, "the room that is gone holds nothing")
}

func TestTheOutsideHasNoAir(t *testing.T) {
	a := New(rooms.Build(maps.NewTestMap()), testTuning())

	assert.Zero(t, a.RoomState(rooms.Outside).Pressure)
	assert.InDelta(t, 1, a.RoomState(1).Pressure, 0.0001)
}

// doorTestMap returns the test map, its rooms, and the two rooms that the door at the
// middle of the wall between rooms A and B joins, with the edge of the door.
func doorTestMap(t *testing.T) (*maps.TileMap, *rooms.Partition, rooms.ID, rooms.ID, maps.EdgeRef) {
	t.Helper()

	tileMap := maps.NewTestMap()
	partition := rooms.Build(tileMap)
	a, b := partition.At(3, 5), partition.At(3, 6)
	require.NotEqual(t, a, b)
	require.NotEqual(t, rooms.Outside, a)
	require.NotEqual(t, rooms.Outside, b)

	return tileMap, partition, a, b, maps.EdgeRef{Row: 3, Col: 5, Edge: maps.EastEdge}
}

func openDoors(edges ...maps.EdgeRef) func(maps.EdgeRef) bool {
	return func(edge maps.EdgeRef) bool {
		for _, e := range edges {
			if e == edge {
				return true
			}
		}

		return false
	}
}

func TestAnOpenDoorSharesTheAirOfTwoRoomsByTheirSizes(t *testing.T) {
	tileMap, partition, a, b, door := doorTestMap(t)
	air := New(partition, testTuning())
	air.roomState(a).Pressure = 0

	roomA, _ := partition.Room(a)
	roomB, _ := partition.Room(b)
	total := float32(roomB.Tiles)

	for range 400 {
		air.Equalize(partition, tileMap, openDoors(door), 16)
	}

	shared := total / float32(roomA.Tiles+roomB.Tiles)
	assert.InDelta(t, shared, air.RoomState(a).Pressure, 0.001)
	assert.InDelta(t, shared, air.RoomState(b).Pressure, 0.001)
	assert.Empty(t, air.Bursts, "the burst is over with the difference")
}

func TestAShutDoorHoldsTheAir(t *testing.T) {
	tileMap, partition, a, b, _ := doorTestMap(t)
	air := New(partition, testTuning())
	air.roomState(a).Pressure = 0

	for range 100 {
		air.Equalize(partition, tileMap, openDoors(), 16)
	}

	assert.Zero(t, air.RoomState(a).Pressure)
	assert.InDelta(t, 1, air.RoomState(b).Pressure, 0.0001)
	assert.Empty(t, air.Bursts)
}

func TestAnOpenDoorPushesOnlyTheBodiesOfTheRoomWithMoreAir(t *testing.T) {
	tileMap, partition, a, _, door := doorTestMap(t)
	air := New(partition, testTuning())
	air.roomState(a).Pressure = 0

	air.Equalize(partition, tileMap, openDoors(door), 16)
	require.Len(t, air.Bursts, 1)

	// Room B is the one with air, and the door is on its west.
	assert.Less(t, air.PressureForce(maps.TileCenter(3, 6)).X, float32(0), "toward the door")
	assert.Greater(t, air.PressureForce(maps.TileCenter(3, 8)).Len(), float32(0))
	assert.Zero(t, air.PressureForce(maps.TileCenter(3, 4)), "nothing pushes the room with less")
	assert.Zero(t, air.PressureForce(maps.TileCenter(9, 5)), "or a room that the door does not join")
}

func TestABurstThroughADoorEndsWhenTheDoorShuts(t *testing.T) {
	tileMap, partition, a, b, door := doorTestMap(t)
	air := New(partition, testTuning())
	air.roomState(a).Pressure = 0

	air.Equalize(partition, tileMap, openDoors(door), 16)
	require.Len(t, air.Bursts, 1)
	air.Vent(16)
	require.Len(t, air.Bursts, 1, "a burst through a door does not fall of itself")

	air.Equalize(partition, tileMap, openDoors(), 16)
	assert.Empty(t, air.Bursts)
	assert.Greater(t, air.RoomState(a).Pressure, float32(0), "the air that has crossed stays")
	assert.Less(t, air.RoomState(b).Pressure, float32(1))
}

func TestAnOpenDoorGivesAnOutsideRoomsAirOnToTheOutside(t *testing.T) {
	tileMap, _, a, b, door := doorTestMap(t)
	tileMap.SetEdge(0, 1, maps.SouthEdge, maps.EdgeOpen)
	partition := rooms.Build(tileMap)

	air := New(partition, testTuning())
	air.VentOpenings(partition, tileMap)
	for range 3000 {
		air.Equalize(partition, tileMap, openDoors(door), 16)
		air.Vent(16)
	}

	// Room A is topped up from room B as fast as it loses air, until room B has none to give.
	assert.Less(t, air.RoomState(a).Pressure, float32(0.05))
	assert.Less(t, air.RoomState(b).Pressure, float32(0.05), "room B empties through room A")
}

// The middle of the hole above the top left tile of room A, which a body that sees it makes for.
var holeMiddle = maps.TileCenter(1, 1).Add(math.Vector{Y: -constants.TileSize / 2})

// directionAt returns which way the force of the burst on a body at the middle of a tile goes.
func directionAt(a *Air, row, col int) math.Vector {
	return a.PressureForce(maps.TileCenter(row, col)).Normalize()
}

func sameWay(t *testing.T, expected, actual math.Vector, msgAndArgs ...any) {
	t.Helper()
	assert.InDelta(t, 0, expected.Normalize().Sub(actual.Normalize()).Len(), 0.001, msgAndArgs...)
}

func TestAirGoesStraightToAHoleThatIsInSightAndNotAtRightAnglesToIt(t *testing.T) {
	// The hole is in the top of room B, which has nothing in it. From the far corner the way
	// to it is a diagonal, and a grid of steps would go along the wall and then up.
	tileMap := maps.NewTestMap()
	tileMap.SetEdge(0, 8, maps.SouthEdge, maps.EdgeOpen)
	partition := rooms.Build(tileMap)

	a := New(partition, testTuning())
	a.VentOpenings(partition, tileMap)
	require.Len(t, a.Bursts, 1)

	hole := maps.TileCenter(1, 8).Add(math.Vector{Y: -constants.TileSize / 2})
	for _, tile := range []maps.Tile{{Row: 5, Col: 10}, {Row: 5, Col: 6}, {Row: 3, Col: 10}, {Row: 2, Col: 6}, {Row: 4, Col: 8}} {
		toward := hole.Sub(maps.TileCenter(tile.Row, tile.Col))
		sameWay(t, toward, directionAt(a, tile.Row, tile.Col), "from %v", tile)
	}

	corner := directionAt(a, 5, 10)
	assert.NotZero(t, corner.X, "it is not up the column")
	assert.NotZero(t, corner.Y, "or along the row")
}

func TestAirGoesRoundACornerToTheEndOfTheWallAndThenStraightOn(t *testing.T) {
	// Under the wall stub of room A, the hole above its top left tile is out of sight. The
	// stub is on the south edge of the tiles from column 1 to 3 of row 2, which ends at the
	// corner where column 4 begins.
	tileMap, partition, _ := holedTestMap(t)
	a := New(partition, testTuning())
	a.VentOpenings(partition, tileMap)

	// Straight under it, the way is east to the end of the stub and not up through it
	under := directionAt(a, 3, 1)
	assert.Greater(t, under.X, float32(0.5), "toward the end of the wall")
	assert.Less(t, under.Y, float32(0.01), "and never down")

	// From the side of the end, past the corner, the hole is still out of sight and the way is
	// still to the corner and not to the hole
	beside := directionAt(a, 4, 5)
	assert.Less(t, beside.X, float32(0), "back toward the end of the wall")
	assert.Less(t, beside.Y, float32(0), "and up to it")

	// Above the stub the hole is in sight, from anywhere in the room above it
	for _, tile := range []maps.Tile{{Row: 2, Col: 3}, {Row: 2, Col: 1}, {Row: 2, Col: 5}, {Row: 1, Col: 3}} {
		sameWay(t, holeMiddle.Sub(maps.TileCenter(tile.Row, tile.Col)), directionAt(a, tile.Row, tile.Col), "from %v", tile)
	}

	// Along the wall that the hole is in, from further away than that, the line to the hole is
	// at a slant of under ten degrees to the wall, and a side of it is in the wall before it
	// comes to the hole. The air makes for the tile before the hole, and then for the hole,
	// which is a bend of a few degrees.
	along := directionAt(a, 1, 4)
	straight := holeMiddle.Sub(maps.TileCenter(1, 4)).Normalize()
	assert.Greater(t, along.Dot(straight), float32(0.97), "within about fourteen degrees of straight")
}

func TestBodiesAreNotAimedAtAWallCorner(t *testing.T) {
	// Round the end of the wall stub the way is to the middle of a tile, and not to the corner
	// itself, which a body with a width would catch on. The line from the tile to its point is
	// clear of the corner by about the width of a scientist.
	tileMap, partition, _ := holedTestMap(t)
	a := New(partition, testTuning())
	a.VentOpenings(partition, tileMap)

	for _, tile := range []maps.Tile{{Row: 3, Col: 4}, {Row: 4, Col: 5}, {Row: 3, Col: 5}} {
		aim := directionAt(a, tile.Row, tile.Col)
		from := maps.TileCenter(tile.Row, tile.Col)
		corner := math.Vector{X: 4 * constants.TileSize, Y: 3 * constants.TileSize} // where the stub ends

		// How far the line the body is given passes the corner, taken in front of the body
		toCorner := corner.Sub(from)
		if toCorner.Dot(aim) <= 0 {
			continue
		}

		miss := math.Abs32(toCorner.Cross(aim))
		assert.Greater(t, miss, constants.AgentRadius*0.8, "from %v", tile)
	}
}

func TestALineOfSightHasRoomAtItsSides(t *testing.T) {
	tileMap, partition, _ := holedTestMap(t)
	a := New(partition, testTuning())
	a.VentOpenings(partition, tileMap)

	trace := &flowTrace{tileMap: tileMap, hole: a.Bursts[0].Tile, far: maps.Tile{Row: 0, Col: 1}}

	// Across room A's wall stub, which is on the south edge of row 2 from column 1 to 3
	assert.False(t, trace.sees(maps.TileCenter(3, 2), maps.TileCenter(2, 2)), "through the wall")
	assert.True(t, trace.sees(maps.TileCenter(2, 2), maps.TileCenter(2, 5)), "along a row, with nothing between")

	// Past the end of it a line cuts the corner, which no body does
	assert.False(t, trace.sees(maps.TileCenter(3, 4), maps.TileCenter(2, 3)), "across the corner of the wall")
	assert.True(t, trace.sees(maps.TileCenter(3, 4), maps.TileCenter(2, 4)))

	// A line along a wall that is nearer it than the room it is given is not clear, though the
	// line itself never crosses it
	below := func(y float32) bool {
		return trace.sees(math.Vector{X: 5.5 * constants.TileSize, Y: y}, math.Vector{X: 3.1 * constants.TileSize, Y: y})
	}
	assert.False(t, below(3*constants.TileSize+6), "6 units under the wall, with 12 of room each side")
	assert.True(t, below(3*constants.TileSize+30), "30 units under it")
}

// BenchmarkBurstFlow works out the way to a hole in the hull from every tile of the biggest
// room of the test map, which is what a breach does once and what a seal or another breach
// does again. A breach also builds the navigation mesh again, which takes a millisecond or
// more.
func BenchmarkBurstFlow(b *testing.B) {
	tileMap := maps.NewTestMap()
	tileMap.SetEdge(0, 8, maps.SouthEdge, maps.EdgeOpen)
	burst := &Burst{Tile: maps.Tile{Row: 1, Col: 8}, Side: maps.NorthSide, Strength: 1, outside: true}

	b.ReportAllocs()
	b.ResetTimer()

	for range b.N {
		burst.flow(tileMap, nil)
	}

	b.ReportMetric(float64(burst.tiles), "tiles")
}

// ventFor runs the air for a time in steps of 16 ms, as the game does.
func ventFor(a *Air, ms int) {
	for elapsed := 0; elapsed < ms; elapsed += 16 {
		a.Vent(16)
	}
}

func TestTheForceOfABurstIsAtItsGreatestWhenItBeginsAndFallsAwayFast(t *testing.T) {
	tileMap, partition, _ := holedTestMap(t)
	numbers := testTuning()

	// The air is slow to leave, so that all that changes the force is its age
	numbers.VentMsPerTile = 1_000_000

	a := New(partition, numbers)
	a.VentOpenings(partition, tileMap)
	require.Len(t, a.Bursts, 1)

	at := func() float32 { return -a.PressureForce(maps.TileCenter(1, 1)).Y }

	start := at()
	assert.InDelta(t, numbers.BurstForce*numbers.BurstSpike, start, 0.001, "the spike is the force at the hole times BurstSpike")
	assert.Greater(t, numbers.BurstSpike, float32(1), "a spike is more than the force of a steady wind")

	previous := start
	for range 8 {
		ventFor(a, int(numbers.BurstDecayMs)/4)
		now := at()
		assert.Less(t, now, previous, "it only falls")
		previous = now
	}

	ventFor(a, 4*int(numbers.BurstDecayMs)) // 6 decay times in all
	assert.Less(t, at(), start*0.01, "after a few decay times it is nearly nothing, though the air is not yet out")
	assert.Len(t, a.Bursts, 1, "the burst goes on, since the air is still to leave")
}

func TestTheForceOfABurstFallsToAThirdInTheDecayTime(t *testing.T) {
	numbers := testTuning()

	assert.InDelta(t, numbers.BurstSpike, Blast(numbers, 0), 0.0001)
	assert.InDelta(t, numbers.BurstSpike/stdmath.E, Blast(numbers, numbers.BurstDecayMs), 0.001)
	assert.InDelta(t, numbers.BurstSpike*float32(stdmath.Exp(-3)), Blast(numbers, 3*numbers.BurstDecayMs), 0.001)

	numbers.BurstSpike, numbers.BurstDecayMs = 10, 100
	assert.InDelta(t, 10, Blast(numbers, 0), 0.0001, "a change to the tuning is seen at once")
	assert.InDelta(t, 10/stdmath.E, Blast(numbers, 100), 0.001)

	numbers.BurstDecayMs = 0
	assert.Zero(t, Blast(numbers, 0), "a blast with no time is no blast, and does not divide by zero")
}

func TestTheAirStillLeavesAtItsOwnPaceWhileTheForceFallsAway(t *testing.T) {
	tileMap, partition, room := holedTestMap(t)
	numbers := testTuning()

	a := New(partition, numbers)
	a.VentOpenings(partition, tileMap)

	// The room is as full as it was, and the burst has as much strength, a decay time on
	ventFor(a, int(numbers.BurstDecayMs))
	tiles := float32(a.Bursts[0].tiles)
	want := float32(stdmath.Exp(-float64(numbers.BurstDecayMs) / float64(numbers.VentMsPerTile*tiles)))
	assert.InDelta(t, want, a.RoomState(room).Pressure, 0.02, "the pressure falls by the room, and not by the blast")
	assert.InDelta(t, a.RoomState(room).Pressure, a.Bursts[0].Strength, 0.0001)
}
