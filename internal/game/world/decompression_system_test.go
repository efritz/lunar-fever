package world_test

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/engine/core/physics"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/maps/rooms"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/efritz/lunar-fever/internal/game/world/worldtest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The wall above the top left tile of room A of the test map, which is part of the hull.
func breachHullOfRoomA(t *testing.T, ctx *world.World) {
	t.Helper()
	require.True(t, world.Breach(ctx, 0, 1, maps.SouthEdge))
}

func TestAHoleInTheHullPullsTheBodiesOfItsRoomTowardIt(t *testing.T) {
	scene := worldtest.NewTestMapScene()
	ctx := scene.World

	near := scene.AddNpc(maps.TileCenter(2, 1)).Body()
	across := scene.AddNpc(maps.TileCenter(5, 4)).Body()
	nextDoor := scene.AddNpc(maps.TileCenter(3, 8)).Body()
	acrossStart, nextDoorStart := across.Position, nextDoor.Position

	scene.Run(200)
	require.Equal(t, acrossStart, across.Position, "nothing moves a body in a sealed room")

	breachHullOfRoomA(t, ctx)
	require.Len(t, ctx.Bursts, 1)
	assert.Equal(t, rooms.ID(1), ctx.Bursts[0].Room)
	assert.InDelta(t, 1, ctx.Bursts[0].Strength, 0.001)

	// Straight out through the hole from the tile under it, and along the top of the wall
	// stub from the tiles beside that.
	out := ctx.PressureForce(maps.TileCenter(1, 1))
	assert.Zero(t, out.X)
	assert.InDelta(t, -world.BurstForce, out.Y, 0.001)

	along := ctx.PressureForce(maps.TileCenter(1, 3))
	assert.Less(t, along.X, float32(0))
	assert.Zero(t, along.Y)
	assert.Less(t, along.Len(), out.Len(), "weaker further from the hole")

	assert.Zero(t, ctx.PressureForce(nextDoorStart), "the room next door is sealed")
	// A body from the next tile along is drawn to the middle of the hole, and one that is
	// through it is pushed on clear of it.
	beside := ctx.PressureForce(worldtest.V(2*64-4, 64+32))
	assert.Less(t, beside.X, float32(0))
	assert.Less(t, beside.Y, float32(0))
	assert.Equal(t, out, ctx.PressureForce(worldtest.V(64+32, 40)))
	assert.Zero(t, ctx.PressureForce(worldtest.V(64+32, 8)), "but not far")
	assert.Zero(t, ctx.PressureForce(worldtest.V(2*64+32, 32)), "nothing pushes on the rest of the outside")
	assert.True(t, ctx.Swept(across.Position))
	assert.False(t, ctx.Swept(nextDoorStart))

	scene.Run(1000)

	assert.Equal(t, rooms.Outside, ctx.Rooms.AtPoint(near.Position), "carried out through the hole")
	assert.Greater(t, acrossStart.Sub(across.Position).Len(), float32(16), "an npc with nowhere to go is carried along")
	assert.Equal(t, nextDoorStart, nextDoor.Position)
	assert.Less(t, ctx.RoomState(1).Pressure, float32(0.6))
	assert.InDelta(t, 1, ctx.RoomState(4).Pressure, 0.001)
}

func TestABurstEndsWhenTheRoomIsEmpty(t *testing.T) {
	scene := worldtest.NewTestMapScene()
	ctx := scene.World
	body := scene.AddNpc(maps.TileCenter(5, 5)).Body()

	breachHullOfRoomA(t, ctx)
	scene.Run(10000)

	assert.Empty(t, ctx.Bursts)
	assert.Zero(t, ctx.RoomState(1).Pressure)
	assert.False(t, ctx.Swept(body.Position))

	at := body.Position
	scene.Run(500)
	assert.Equal(t, at, body.Position, "and the bodies left in it come to rest")
}

func TestAHoleBetweenRoomsOfTheSamePressureMovesNothing(t *testing.T) {
	scene := worldtest.NewTestMapScene()
	ctx := scene.World
	body := scene.AddNpc(maps.TileCenter(1, 5)).Body()
	at := body.Position

	require.True(t, world.Breach(ctx, 1, 5, maps.EastEdge))
	scene.Run(500)

	assert.Empty(t, ctx.Bursts)
	assert.Equal(t, at, body.Position)
	assert.InDelta(t, 1, ctx.RoomState(1).Pressure, 0.001)
}

func TestAHoleIntoAnEmptyRoomPullsFromTheFullOne(t *testing.T) {
	scene := worldtest.NewTestMapScene()
	ctx := scene.World

	breachHullOfRoomA(t, ctx)
	scene.Run(10000)
	require.Empty(t, ctx.Bursts)

	inFull := scene.AddNpc(maps.TileCenter(1, 8)).Body()
	inEmpty := scene.AddNpc(maps.TileCenter(4, 2)).Body()

	// Rooms A and B are the same size, so the air of B fills both to a half. It then goes
	// on out through the hull, which is still open.
	require.True(t, world.Breach(ctx, 1, 5, maps.EastEdge))
	assert.InDelta(t, 0.5, ctx.RoomState(1).Pressure, 0.001)
	require.Len(t, ctx.Bursts, 2)

	between := ctx.Bursts[0]
	assert.Equal(t, maps.Tile{Row: 1, Col: 6}, between.Tile)
	assert.InDelta(t, 1, between.Strength, 0.001)
	assert.Less(t, between.Force(inFull.Position).X, float32(0), "toward the hole, to the west")
	assert.Zero(t, between.Force(inEmpty.Position), "and not from the side the air goes to")

	hull := ctx.Bursts[1]
	assert.NotZero(t, hull.Force(inFull.Position), "the hole in the hull empties the whole of the room now")
	assert.NotZero(t, hull.Force(inEmpty.Position))

	scene.Run(20000)
	assert.Empty(t, ctx.Bursts)
	assert.Zero(t, ctx.RoomState(1).Pressure)
}

func TestABurstGoesRoundAFixture(t *testing.T) {
	tileMap := maps.NewTileMap(7, 7)
	for row := 1; row <= 5; row++ {
		for col := 1; col <= 5; col++ {
			tileMap.AddFloor(row, col)
		}
	}
	tileMap.PlaceFixture(2, 3, maps.Fixtures[maps.FixtureBench])

	ctx := worldtest.NewScene(tileMap).World

	require.True(t, world.Breach(ctx, 0, 3, maps.SouthEdge))
	require.Len(t, ctx.Bursts, 1)

	// The bench is one tile wide and two long, right under the hole.
	assert.Zero(t, ctx.Bursts[0].Force(maps.TileCenter(2, 3)), "nothing stands on the fixture")
	assert.Zero(t, ctx.Bursts[0].Force(maps.TileCenter(3, 3)))
	below := ctx.Bursts[0].Force(maps.TileCenter(4, 3))
	assert.NotZero(t, below.X, "sideways, round the fixture")
	assert.Zero(t, below.Y)
}

func TestAStaticBodyIsNotPushed(t *testing.T) {
	assert.True(t, physics.NewBody("wall", []physics.Fixture{physics.NewBasicFixture(0, 0, 8, 8, 0, 0.5, 0, 0)}).Static())
	assert.False(t, physics.NewBody("crate", []physics.Fixture{physics.NewBasicFixture(0, 0, 8, 8, 1, 0.5, 0, 0)}).Static())
}

// openWorld returns a world over a map that is all floor, to its edges, with every system
// running.
func openWorld(size int) *worldtest.Scene {
	tileMap := maps.NewTileMap(size, size)
	for row := 0; row < size; row++ {
		for col := 0; col < size; col++ {
			tileMap.AddFloor(row, col)
		}
	}

	return worldtest.NewScene(tileMap)
}

func TestABodyIsPushedClearOfAHoleAtTheEdgeOfTheMap(t *testing.T) {
	for name, hole := range map[string]struct {
		row, col int
		edge     maps.TileEdge
	}{
		"north": {-1, 1, maps.SouthEdge},
		"west":  {1, -1, maps.EastEdge},
		"south": {2, 1, maps.SouthEdge},
		"east":  {1, 2, maps.EastEdge},
	} {
		t.Run(name, func(t *testing.T) {
			scene := openWorld(3)
			body := scene.AddNpc(maps.TileCenter(1, 1)).Body()

			require.True(t, world.Breach(scene.World, hole.row, hole.col, hole.edge))
			scene.Run(3000)

			position := body.Position
			past := max(-position.X, -position.Y, position.X-3*64, position.Y-3*64)
			assert.Greater(t, past, float32(32), "ended at %v", position)
		})
	}
}

func TestARoomOpenToTheOutsideIsLeftWithNoAir(t *testing.T) {
	scene := worldtest.NewTestMapScene()
	ctx := scene.World

	breachHullOfRoomA(t, ctx)
	scene.Run(10000)
	require.Zero(t, ctx.RoomState(1).Pressure)

	// The closet is two tiles to the fifty of rooms A and B, so its air is too little for
	// a burst once it is spread through them.
	require.True(t, world.Breach(ctx, 1, 5, maps.EastEdge))
	scene.Run(30000)
	require.Zero(t, ctx.RoomState(1).Pressure)

	ctx.SetPressure(2, 0.3)
	ctx.SetPressure(1, 0)
	ctx.MergeRoomStates(ctx.Rooms.Rooms(), []rooms.Merge{{From: 2, Into: 1}})
	require.Less(t, ctx.RoomState(1).Pressure, world.MinBurstStrength)
	require.NotZero(t, ctx.RoomState(1).Pressure)

	require.True(t, world.Breach(ctx, 2, 5, maps.EastEdge))
	assert.Zero(t, ctx.RoomState(1).Pressure)
}

func TestAHoleThatAMapComesWithLetsTheAirOut(t *testing.T) {
	tileMap := maps.NewTestMap()
	tileMap.SetEdge(0, 1, maps.SouthEdge, maps.EdgeOpen)

	scene := worldtest.NewScene(tileMap)
	ctx := scene.World

	require.Len(t, ctx.Bursts, 1)
	scene.Run(10000)

	assert.Zero(t, ctx.RoomState(1).Pressure)
	assert.InDelta(t, 1, ctx.RoomState(4).Pressure, 0.001)
}
