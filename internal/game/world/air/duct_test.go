package air

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/maps/rooms"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The ends of the duct of these tests: a tile of room A and a tile of room B of the test map,
// which a shut door is all that otherwise joins.
var ductEnds = [2]maps.Tile{{Row: 2, Col: 4}, {Row: 2, Col: 7}}

func TestADuctSharesTheAirOfTwoRoomsThatNothingElseJoins(t *testing.T) {
	tileMap, partition, a, b, _ := doorTestMap(t)
	air := New(partition, testTuning())
	air.roomState(a).Pressure = 0
	air.AddDuct(Duct{Ends: ductEnds})

	roomA, _ := partition.Room(a)
	roomB, _ := partition.Room(b)
	total := float32(roomB.Tiles)

	// Slower than a door, which is even in under 400 updates
	for range 400 {
		air.Ventilate(partition, tileMap, 16)
		sum := air.RoomState(a).Pressure*float32(roomA.Tiles) + air.RoomState(b).Pressure*float32(roomB.Tiles)
		assert.InDelta(t, total, sum, 0.01, "air is conserved")
	}

	assert.Greater(t, air.RoomState(a).Pressure, float32(0.05))
	assert.Less(t, air.RoomState(a).Pressure, air.RoomState(b).Pressure)

	for range 4000 {
		air.Ventilate(partition, tileMap, 16)
	}

	shared := total / float32(roomA.Tiles+roomB.Tiles)
	assert.InDelta(t, shared, air.RoomState(a).Pressure, 0.001)
	assert.InDelta(t, shared, air.RoomState(b).Pressure, 0.001)
	assert.Empty(t, air.Bursts, "air through a duct moves no body")
}

func TestADuctWithBothEndsInOneRoomOrOnNoFloorDoesNothing(t *testing.T) {
	tileMap, partition, a, b, _ := doorTestMap(t)
	air := New(partition, testTuning())
	air.roomState(a).Pressure = 0
	air.AddDuct(Duct{Ends: [2]maps.Tile{{Row: 2, Col: 1}, {Row: 4, Col: 4}}})
	air.AddDuct(Duct{Ends: [2]maps.Tile{{Row: 2, Col: 4}, {Row: 0, Col: 0}}})

	for range 100 {
		air.Ventilate(partition, tileMap, 16)
	}

	assert.Zero(t, air.RoomState(a).Pressure)
	assert.InDelta(t, 1, air.RoomState(b).Pressure, 0.0001)
}

func TestADuctGivesAnOutsideRoomsAirOnToTheOutside(t *testing.T) {
	tileMap, _, a, b, _ := doorTestMap(t)
	tileMap.SetEdge(0, 1, maps.SouthEdge, maps.EdgeOpen)
	partition := rooms.Build(tileMap)

	air := New(partition, testTuning())
	air.AddDuct(Duct{Ends: ductEnds})
	air.VentOpenings(partition, tileMap)
	for range 6000 {
		air.Ventilate(partition, tileMap, 16)
		air.Vent(16)
	}

	assert.Less(t, air.RoomState(a).Pressure, float32(0.05))
	assert.Less(t, air.RoomState(b).Pressure, float32(0.05), "room B empties through the duct and room A")
}

// Which rooms a duct joins is asked of the partition on every update, so a wall that goes
// between its ends makes it a duct inside one room, and a wall that is put back makes it join
// two again.
func TestADuctJoinsWhateverRoomsItsEndsAreInNow(t *testing.T) {
	tileMap, _, _, _, _ := doorTestMap(t)
	air := New(rooms.Build(tileMap), testTuning())
	air.AddDuct(Duct{Ends: ductEnds})

	for row := 1; row <= 5; row++ {
		tileMap.SetEdge(row, 5, maps.EastEdge, maps.EdgeOpen)
	}
	merged := rooms.Build(tileMap)
	require.Equal(t, merged.At(2, 4), merged.At(2, 7))

	air.roomState(merged.At(2, 4)).Pressure = 0.2
	air.Ventilate(merged, tileMap, 16)
	assert.InDelta(t, 0.2, air.RoomState(merged.At(2, 4)).Pressure, 0.0001, "one room has nothing to trade with itself")

	for row := 1; row <= 5; row++ {
		tileMap.SetEdge(row, 5, maps.EastEdge, maps.EdgeWall)
	}
	split := rooms.Build(tileMap)
	require.NotEqual(t, split.At(2, 4), split.At(2, 7))

	air.roomState(split.At(2, 4)).Pressure = 0
	air.roomState(split.At(2, 7)).Pressure = 1
	air.Ventilate(split, tileMap, 16)
	assert.Greater(t, air.RoomState(split.At(2, 4)).Pressure, float32(0))
}
