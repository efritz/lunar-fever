package world

import (
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"testing"

	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/maps/navmesh"
	"github.com/efritz/lunar-fever/internal/game/maps/rooms"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The wall between rooms A and B at the top of the test map, and the wall of the hull above
// the top left tile of room A.
var (
	wallAB = maps.EdgeRef{Row: 1, Col: 5, Edge: maps.EastEdge}
	hullA  = maps.EdgeRef{Row: 0, Col: 1, Edge: maps.SouthEdge}
)

// newWorldOver returns a world over a tile map with the bodies of its walls and doors.
func newWorldOver(tileMap *maps.TileMap) *World {
	ctx := New(tileMap, navmesh.Construct(tileMap))
	CreateMapBodies(ctx)

	return ctx
}

func breachEdge(t *testing.T, ctx *World, edge maps.EdgeRef) {
	t.Helper()
	require.True(t, Breach(ctx, edge.Row, edge.Col, edge.Edge))
}

func TestSealPutsBackTheWallThatABreachTook(t *testing.T) {
	scene := newTestScene()
	ctx := scene.ctx

	wall := v(6*64, 1*64+32)
	from, to := maps.TileCenter(1, 4), maps.TileCenter(1, 7)
	bodies := len(ctx.PhysicsCollection.Entities())
	before, ok := ctx.mesh.Walk(from, to, nil)
	require.True(t, ok)

	require.False(t, Seal(ctx, wallAB), "nothing has been breached")

	breachEdge(t, ctx, wallAB)
	require.Equal(t, []BreachedEdge{{EdgeRef: wallAB, Stood: maps.EdgeWall}}, ctx.Breaches())
	navigation := ctx.Navigation()

	require.True(t, Seal(ctx, wallAB))

	assert.Empty(t, ctx.Breaches())
	assert.True(t, ctx.TileMap.EdgeIs(1, 5, maps.EastEdge, maps.EdgeWall))
	assert.Len(t, bodiesNear(ctx, wall), 2, "a body on each of the tiles beside it, as before")
	assert.Len(t, ctx.PhysicsCollection.Entities(), bodies)
	assert.NotEqual(t, ctx.Rooms.At(1, 5), ctx.Rooms.At(1, 6), "the rooms are two again")
	assert.Equal(t, navigation+1, ctx.Navigation(), "the mesh was built again")

	// The way from one side to the other goes round by the door once more.
	after, ok := ctx.mesh.Walk(from, to, nil)
	require.True(t, ok)
	assert.InDelta(t, before, after, 1)

	assert.False(t, Seal(ctx, wallAB), "it is sealed")

	// What was sealed can be breached again.
	breachEdge(t, ctx, wallAB)
	assert.Empty(t, bodiesNear(ctx, wall))
}

func TestSealPutsBackADoor(t *testing.T) {
	scene := newTestScene()
	ctx := scene.ctx
	doors := len(ctx.DoorCollection.Entities())

	breachEdge(t, ctx, doorAB)
	require.Equal(t, maps.EdgeDoor, ctx.Breaches()[0].Stood)
	require.True(t, Seal(ctx, doorAB))

	assert.Len(t, ctx.DoorCollection.Entities(), doors)
	assert.True(t, ctx.TileMap.EdgeIs(3, 5, maps.EastEdge, maps.EdgeDoor))
	assert.False(t, ctx.DoorLocked(doorAB))
	assert.True(t, SetDoorLocked(ctx, doorAB, true), "and it is a door like any other")
	assert.True(t, ctx.AnyDoorLocked())
}

func TestSealOfTheHullKeepsTheAirThatIsLeftAndTheRoomFillsAgain(t *testing.T) {
	scene := newTestScene()
	ctx := scene.ctx
	decompression := NewDecompressionSystem(ctx)
	system.Init(decompression)

	breachEdge(t, ctx, hullA)
	require.Len(t, ctx.Bursts, 1)
	require.Len(t, ctx.Rooms.Openings(), 1)

	for range 100 {
		decompression.Process(8)
	}
	left := ctx.RoomState(1).Pressure
	require.Greater(t, left, float32(0))
	require.Less(t, left, float32(1))

	require.True(t, Seal(ctx, hullA))

	assert.Empty(t, ctx.Rooms.Openings())
	assert.Empty(t, ctx.Bursts, "nothing leaves through a wall")
	assert.Zero(t, ctx.PressureForce(maps.TileCenter(1, 1)))

	assert.Equal(t, left, ctx.RoomState(1).Pressure, "the seal itself puts nothing back")

	// A twentieth of a room each second, so a second later it has that much more
	for range 125 {
		decompression.Process(8)
	}
	assert.InDelta(t, left+0.05, ctx.RoomState(1).Pressure, 0.001)

	for range 20 * 125 {
		decompression.Process(8)
	}
	assert.Equal(t, float32(1), ctx.RoomState(1).Pressure, "it fills, and no further")
	assert.Equal(t, float32(1), ctx.RoomState(4).Pressure, "a room that lost nothing gains nothing")
}

func TestARoomWithAHoleInItsHullDoesNotFill(t *testing.T) {
	scene := newTestScene()
	ctx := scene.ctx
	decompression := NewDecompressionSystem(ctx)
	system.Init(decompression)

	breachEdge(t, ctx, hullA)
	for range 30 * 125 {
		decompression.Process(8)
	}

	assert.Zero(t, ctx.RoomState(1).Pressure)
	assert.Empty(t, ctx.Bursts)
}

func TestRoomsThatSharedTheirAirFillAgain(t *testing.T) {
	scene := newTestScene()
	ctx := scene.ctx
	decompression := NewDecompressionSystem(ctx)
	system.Init(decompression)

	// Room A is emptied and sealed, and at once the wall between it and room B goes: the
	// two are one room at half its pressure, with no hole to the outside.
	breachEdge(t, ctx, hullA)
	for range 2000 {
		decompression.Process(8)
	}
	require.True(t, Seal(ctx, hullA))
	breachEdge(t, ctx, wallAB)
	require.InDelta(t, 0.5, ctx.RoomState(1).Pressure, 0.01)

	for range 5 * 125 {
		decompression.Process(8)
	}
	assert.InDelta(t, 0.75, ctx.RoomState(1).Pressure, 0.01)
	assert.Zero(t, ctx.RoomState(4).Pressure, "the room that was taken in holds nothing, and is not filled")

	for range 6 * 125 {
		decompression.Process(8)
	}
	assert.Equal(t, float32(1), ctx.RoomState(1).Pressure)
}

func TestSealBetweenRoomsLeavesEachTheAirTheyShared(t *testing.T) {
	scene := newTestScene()
	ctx := scene.ctx
	decompression := NewDecompressionSystem(ctx)
	system.Init(decompression)

	// Room A loses its air, and then the wall between it and room B goes: the two are one
	// room, with the air of B between them.
	breachEdge(t, ctx, hullA)
	for range 2000 {
		decompression.Process(8)
	}
	require.Zero(t, ctx.RoomState(1).Pressure)
	require.True(t, Seal(ctx, hullA))

	breachEdge(t, ctx, wallAB)
	shared := ctx.RoomState(1).Pressure
	require.InDelta(t, 0.5, shared, 0.01)

	require.True(t, Seal(ctx, wallAB))

	a, b := ctx.Rooms.At(1, 5), ctx.Rooms.At(1, 6)
	require.NotEqual(t, a, b)
	assert.NotEqual(t, rooms.Outside, b)
	assert.Equal(t, shared, ctx.RoomState(a).Pressure)
	assert.Equal(t, shared, ctx.RoomState(b).Pressure, "the room cut off is not sealed afresh at full pressure")
	assert.Empty(t, ctx.Bursts)
}

func TestSealIsRefusedWhileABodyIsInTheHole(t *testing.T) {
	scene := newTestScene()
	ctx := scene.ctx

	breachEdge(t, ctx, wallAB)

	from, to := wallAB.Ends()
	player := CreatePlayer(ctx, from.Add(to).Divs(2))
	physicsComponent, ok := ctx.PhysicsComponentManager.GetComponent(player)
	require.True(t, ok)

	assert.False(t, CanSeal(ctx, wallAB))
	assert.False(t, Seal(ctx, wallAB))
	assert.Len(t, ctx.Breaches(), 1)

	physicsComponent.Body.Position = maps.TileCenter(1, 4)
	assert.True(t, CanSeal(ctx, wallAB), "beside it is not in it")
	assert.True(t, Seal(ctx, wallAB))
}

func TestADoorSealedIntoALockedDoorwayIsLocked(t *testing.T) {
	tileMap := maps.NewTileMap(6, 6)
	for row := 1; row <= 4; row++ {
		for col := 1; col <= 4; col++ {
			tileMap.AddFloor(row, col)
		}
	}
	for col := 1; col <= 4; col++ {
		tileMap.SetEdge(2, col, maps.SouthEdge, maps.EdgeWall)
	}
	left, right := maps.EdgeRef{Row: 2, Col: 2, Edge: maps.SouthEdge}, maps.EdgeRef{Row: 2, Col: 3, Edge: maps.SouthEdge}
	tileMap.SetEdge(left.Row, left.Col, left.Edge, maps.EdgeDoor)
	tileMap.SetEdge(right.Row, right.Col, right.Edge, maps.EdgeDoor)

	ctx := newWorldOver(tileMap)

	breachEdge(t, ctx, right)
	require.True(t, SetDoorLocked(ctx, left, true))
	require.True(t, Seal(ctx, right))

	assert.True(t, ctx.DoorLocked(right), "doors side by side are one doorway")

	require.True(t, SetDoorLocked(ctx, right, false))
	assert.False(t, ctx.DoorLocked(left))
}

func TestABreachIsSomethingToWorkAt(t *testing.T) {
	scene := newTestScene()
	ctx := scene.ctx
	beside := maps.TileCenter(1, 5)

	_, ok := InteractableInReach(ctx, beside)
	require.False(t, ok, "a wall is nothing to work at")

	breachEdge(t, ctx, wallAB)

	target, ok := InteractableInReach(ctx, beside)
	require.True(t, ok)
	assert.Equal(t, Interactable{Kind: InteractableBreach, Position: v(384, 96), Breach: wallAB}, target)
	assert.Equal(t, []Choice{{Action: ActionSealBreach, Enabled: true}}, Choices(ctx, entity.Entity{}, target))
	assert.Equal(t, "Seal", ActionSealBreach.Label())

	_, ok = InteractableInReach(ctx, maps.TileCenter(1, 2))
	assert.False(t, ok, "out of reach")

	// The door further down the same wall is nearer from beside it.
	target, ok = InteractableInReach(ctx, maps.TileCenter(3, 5))
	require.True(t, ok)
	assert.Equal(t, InteractableDoorway, target.Kind)

	player := CreatePlayer(ctx, beside)
	target, ok = InteractableFor(ctx, player)
	require.True(t, ok)
	require.True(t, Interact(ctx, player, target, ActionSealBreach))
	assert.Empty(t, ctx.Breaches())

	assert.False(t, Interact(ctx, player, target, ActionSealBreach), "there is no hole left to seal")
	_, ok = InteractableInReach(ctx, beside)
	assert.False(t, ok)
}

func TestSealIsDisabledWhileSomethingIsInTheHole(t *testing.T) {
	scene := newTestScene()
	ctx := scene.ctx

	breachEdge(t, ctx, wallAB)
	from, to := wallAB.Ends()
	CreatePlayer(ctx, from.Add(to).Divs(2))

	target, ok := InteractableInReach(ctx, maps.TileCenter(1, 5))
	require.True(t, ok)
	assert.Equal(t, []Choice{{Action: ActionSealBreach, Enabled: false}}, Choices(ctx, entity.Entity{}, target))
}
