package rooms_test

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/maps/rooms"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func floor(m *maps.TileMap, row1, col1, row2, col2 int) {
	for row := row1; row <= row2; row++ {
		for col := col1; col <= col2; col++ {
			m.AddFloor(row, col)
		}
	}
}

func TestBuildOfAnEmptyMapHasNoRooms(t *testing.T) {
	p := rooms.Build(maps.NewTileMap(4, 4))

	assert.Empty(t, p.Rooms())
	assert.Empty(t, p.Portals())
	assert.Equal(t, rooms.Outside, p.At(1, 1))
}

func TestBuildNumbersTheRoomsOfTheTestMapDownEachColumn(t *testing.T) {
	p := rooms.Build(maps.NewTestMap())

	// Both corridors open into room C without a door, so they are part of it.
	const (
		roomA  rooms.ID = 1
		closet rooms.ID = 2
		roomC  rooms.ID = 3
		roomB  rooms.ID = 4
	)

	require.Len(t, p.Rooms(), 4)
	for i, room := range p.Rooms() {
		assert.Equal(t, rooms.ID(i+1), room.ID)
	}

	assert.Equal(t, roomA, p.At(1, 1))
	assert.Equal(t, roomA, p.At(5, 5))
	assert.Equal(t, roomB, p.At(1, 6))
	assert.Equal(t, roomC, p.At(12, 10))
	assert.Equal(t, roomC, p.At(6, 8), "the straight corridor")
	assert.Equal(t, roomC, p.At(6, 2), "the corridor with a bend")
	assert.Equal(t, closet, p.At(11, 1))
	assert.Equal(t, rooms.Outside, p.At(0, 0))
	assert.Equal(t, rooms.Outside, p.At(7, 5), "between the corridors")

	tiles := map[rooms.ID]int{}
	for _, room := range p.Rooms() {
		tiles[room.ID] = room.Tiles
	}
	assert.Equal(t, map[rooms.ID]int{roomA: 25, roomB: 25, roomC: 32 + 3 + 4, closet: 2}, tiles)

	assert.Equal(t, []rooms.Portal{
		{EdgeRef: maps.EdgeRef{Row: 5, Col: 2, Edge: maps.SouthEdge}, A: roomA, B: roomC},
		{EdgeRef: maps.EdgeRef{Row: 3, Col: 5, Edge: maps.EastEdge}, A: roomA, B: roomB},
		{EdgeRef: maps.EdgeRef{Row: 5, Col: 8, Edge: maps.SouthEdge}, A: roomB, B: roomC},
	}, p.Portals())
}

func TestBuildIsRepeatable(t *testing.T) {
	assert.Equal(t, rooms.Build(maps.NewTestMap()), rooms.Build(maps.NewTestMap()))
}

func TestAWallWithAGapDoesNotSplitARoom(t *testing.T) {
	m := maps.NewTileMap(6, 5)
	floor(m, 1, 1, 3, 4)
	m.SetEdge(1, 2, maps.EastEdge, maps.EdgeWall)
	m.SetEdge(2, 2, maps.EastEdge, maps.EdgeWall)

	require.Len(t, rooms.Build(m).Rooms(), 1)

	m.SetEdge(3, 2, maps.EastEdge, maps.EdgeWall)
	require.Len(t, rooms.Build(m).Rooms(), 2)
}

func TestTheFloorUnderAFixtureBelongsToTheRoomAroundIt(t *testing.T) {
	m := maps.NewTileMap(7, 7)
	floor(m, 1, 1, 5, 5)
	m.PlaceFixture(3, 2, maps.Fixtures[maps.FixtureBench])

	p := rooms.Build(m)

	require.Len(t, p.Rooms(), 1)
	assert.Equal(t, rooms.ID(1), p.At(3, 2))
	assert.Equal(t, 25, p.Rooms()[0].Tiles)
}

func TestAtPoint(t *testing.T) {
	p := rooms.Build(maps.NewTestMap())

	assert.Equal(t, p.At(3, 2), p.AtPoint(maps.TileCenter(3, 2)))
	assert.Equal(t, p.At(1, 6), p.AtPoint(math.Vector{X: 6*64 + 1, Y: 2*64 - 1}))
	assert.Equal(t, rooms.Outside, p.AtPoint(math.Vector{X: -10, Y: 100}))
	assert.Equal(t, rooms.Outside, p.AtPoint(math.Vector{X: 100, Y: -0.5}))
	assert.Equal(t, rooms.Outside, p.AtPoint(math.Vector{X: 1e6, Y: 100}))
}

func TestTheAnchorOfARoomIsOneOfItsTiles(t *testing.T) {
	// An L: the middle of its tiles lies in the corner that is not floor.
	m := maps.NewTileMap(7, 7)
	floor(m, 1, 1, 5, 1)
	floor(m, 5, 2, 5, 5)

	p := rooms.Build(m)
	require.Len(t, p.Rooms(), 1)

	room := p.Rooms()[0]
	assert.Equal(t, room.ID, p.At(room.Anchor.Row, room.Anchor.Col))

	got, ok := p.Room(room.ID)
	assert.True(t, ok)
	assert.Equal(t, room, got)

	_, ok = p.Room(rooms.Outside)
	assert.False(t, ok)
	_, ok = p.Room(7)
	assert.False(t, ok)
}

func TestUpdateKeepsTheLowestIdOfRoomsThatBecomeOne(t *testing.T) {
	m := maps.NewTestMap()
	p := rooms.Build(m)

	// The wall between rooms A (1) and B (4), beside their door.
	m.SetEdge(1, 5, maps.EastEdge, maps.EdgeOpen)
	merges := p.Update(m)

	assert.Equal(t, []rooms.Merge{{From: 4, Into: 1}}, merges)
	assert.Equal(t, rooms.ID(1), p.At(1, 6))
	assert.Equal(t, rooms.ID(2), p.At(11, 1), "the closet keeps its id")
	assert.Equal(t, rooms.ID(3), p.At(12, 10), "room C keeps its id")

	require.Len(t, p.Rooms(), 3)
	room, ok := p.Room(1)
	require.True(t, ok)
	assert.Equal(t, 50, room.Tiles)
	_, ok = p.Room(4)
	assert.False(t, ok)

	// The door that was between A and B now leads from the room to itself.
	assert.Equal(t, []rooms.Portal{
		{EdgeRef: maps.EdgeRef{Row: 5, Col: 2, Edge: maps.SouthEdge}, A: 1, B: 3},
		{EdgeRef: maps.EdgeRef{Row: 3, Col: 5, Edge: maps.EastEdge}, A: 1, B: 1},
		{EdgeRef: maps.EdgeRef{Row: 5, Col: 8, Edge: maps.SouthEdge}, A: 1, B: 3},
	}, p.Portals())
}

func TestUpdateOfAnUnchangedMapChangesNothing(t *testing.T) {
	m := maps.NewTestMap()
	p := rooms.Build(m)

	assert.Empty(t, p.Update(m))
	assert.Equal(t, rooms.Build(m), p)
}

func TestUpdateJoinsARoomJoinedThroughSeveralWalls(t *testing.T) {
	m := maps.NewTestMap()
	p := rooms.Build(m)

	// Every room but the closet, through both doors of room C.
	m.SetEdge(5, 2, maps.SouthEdge, maps.EdgeOpen)
	m.SetEdge(5, 8, maps.SouthEdge, maps.EdgeOpen)

	assert.Equal(t, []rooms.Merge{{From: 3, Into: 1}, {From: 4, Into: 1}}, p.Update(m))
	require.Len(t, p.Rooms(), 2)
}

func TestUpdateGivesTheFarSideOfANewWallAnIdThatWasNeverUsed(t *testing.T) {
	m := maps.NewTestMap()
	p := rooms.Build(m)

	m.SetEdge(1, 5, maps.EastEdge, maps.EdgeOpen)
	p.Update(m)

	for col := 3; col <= 10; col++ {
		m.SetEdge(10, col, maps.SouthEdge, maps.EdgeWall)
	}

	assert.Empty(t, p.Update(m))
	assert.Equal(t, rooms.ID(3), p.At(9, 3))
	assert.Equal(t, rooms.ID(5), p.At(11, 3), "not 4, which was room B")
}

func TestAHoleInTheHullIsAnOpening(t *testing.T) {
	m := maps.NewTestMap()
	p := rooms.Build(m)
	require.Empty(t, p.Openings())

	// The wall above the top left tile of room A is the south edge of the tile above it.
	m.SetEdge(0, 1, maps.SouthEdge, maps.EdgeOpen)

	assert.Empty(t, p.Update(m))
	require.Len(t, p.Openings(), 1)

	opening := p.Openings()[0]
	assert.Equal(t, rooms.ID(1), opening.Room)
	assert.Equal(t, maps.Tile{Row: 1, Col: 1}, opening.Tile)

	row, col := opening.Side.Neighbor(opening.Tile.Row, opening.Tile.Col)
	assert.Equal(t, maps.Tile{Row: 0, Col: 1}, maps.Tile{Row: row, Col: col})
}

func TestUpdateKeepsTheIdOfARoomWhoseTilesJoinPartOfAnother(t *testing.T) {
	// A row of six tiles: room 1 is the first four and room 2 the last two.
	m := maps.NewTileMap(8, 3)
	floor(m, 1, 1, 1, 6)
	m.SetEdge(1, 4, maps.EastEdge, maps.EdgeWall)
	p := rooms.Build(m)
	require.Equal(t, rooms.ID(2), p.At(1, 5))

	// The wall moves one tile to the left, so that room 2 gains a tile of room 1.
	m.SetEdge(1, 4, maps.EastEdge, maps.EdgeOpen)
	m.SetEdge(1, 3, maps.EastEdge, maps.EdgeWall)

	assert.Empty(t, p.Update(m))
	assert.Equal(t, rooms.ID(1), p.At(1, 3))
	assert.Equal(t, rooms.ID(2), p.At(1, 4))
	assert.Equal(t, rooms.ID(2), p.At(1, 6))
}
