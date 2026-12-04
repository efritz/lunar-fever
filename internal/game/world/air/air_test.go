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
	air := New(partition)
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
	air := New(partition)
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
	air := New(partition)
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
	air := New(partition)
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

	air := New(partition)
	air.VentOpenings(partition, tileMap)
	for range 3000 {
		air.Equalize(partition, tileMap, openDoors(door), 16)
		air.Vent(16)
	}

	// Room A is topped up from room B as fast as it loses air, until room B has none to give.
	assert.Less(t, air.RoomState(a).Pressure, float32(0.05))
	assert.Less(t, air.RoomState(b).Pressure, float32(0.05), "room B empties through room A")
}
