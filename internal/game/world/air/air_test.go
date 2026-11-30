package air

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/maps/rooms"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// What the air does to the bodies of a world, through every system, is followed by the
// tests of the decompression system in package world_test. These hold the numbers that
// only this package knows.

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

	a := New(partition)
	a.VentOpenings(partition, tileMap)
	require.Len(t, a.Bursts, 1)
	assert.Equal(t, room, a.Bursts[0].Room)

	out := a.PressureForce(maps.TileCenter(1, 1))
	assert.Zero(t, out.X)
	assert.InDelta(t, -burstForce, out.Y, 0.001)
	assert.True(t, a.Swept(maps.TileCenter(1, 1)))
}

func TestAirTooThinForABurstIsGoneAtOnce(t *testing.T) {
	tileMap, partition, room := holedTestMap(t)

	a := New(partition)
	a.roomState(room).Pressure = minBurstStrength / 2
	a.VentOpenings(partition, tileMap)

	assert.Empty(t, a.Bursts)
	assert.Zero(t, a.RoomState(room).Pressure)
}

func TestRoomsThatBecomeOneShareTheirAirByTheirSizes(t *testing.T) {
	a := New(rooms.Build(maps.NewTestMap()))
	a.roomState(1).Pressure = 0
	a.roomState(2).Pressure = 0.4

	a.MergeRooms([]rooms.Room{{ID: 1, Tiles: 6}, {ID: 2, Tiles: 2}}, []rooms.Merge{{From: 2, Into: 1}})

	assert.InDelta(t, 0.1, a.RoomState(1).Pressure, 0.0001)
	assert.Zero(t, a.RoomState(2).Pressure, "the room that is gone holds nothing")
}

func TestTheOutsideHasNoAir(t *testing.T) {
	a := New(rooms.Build(maps.NewTestMap()))

	assert.Zero(t, a.RoomState(rooms.Outside).Pressure)
	assert.InDelta(t, 1, a.RoomState(1).Pressure, 0.0001)
}
