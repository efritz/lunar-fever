package world

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/maps/rooms"
	"github.com/efritz/lunar-fever/internal/game/world/air"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// bodiesNear returns the names of the bodies whose bounds come within a few units of a point.
func bodiesNear(ctx *World, point math.Vector) []string {
	ctx.BodyIndex.Refresh()

	var names []string
	ctx.BodyIndex.QueryRadius(point, 4, func(e entity.Entity, _ math.Rect) bool {
		if component, ok := ctx.PhysicsComponentManager.GetComponent(e); ok {
			names = append(names, component.Body.Name)
		}
		return true
	})

	return names
}

func TestBreachOfAWallBetweenRoomsMakesThemOne(t *testing.T) {
	scene := newTestScene()
	ctx := scene.ctx

	// The wall between rooms A and B at the top of the test map.
	wall := v(6*64, 1*64+32)
	from, to := maps.TileCenter(1, 4), maps.TileCenter(1, 7)

	require.Len(t, bodiesNear(ctx, wall), 2, "a wall between two floor tiles is a body on each")
	walls := len(ctx.PhysicsCollection.Entities())
	before, ok := ctx.mesh.Walk(from, to, nil)
	require.True(t, ok)

	var events []WallBreachedEvent
	ctx.WallBreached.Subscribe(func(e WallBreachedEvent) { events = append(events, e) })

	require.True(t, Breach(ctx, 1, 5, maps.EastEdge))

	assert.Empty(t, bodiesNear(ctx, wall))
	assert.Len(t, ctx.PhysicsCollection.Entities(), walls-2)
	assert.True(t, ctx.TileMap.EdgeIs(1, 5, maps.EastEdge, maps.EdgeOpen))
	assert.Equal(t, ctx.Rooms.At(1, 5), ctx.Rooms.At(1, 6))
	assert.Equal(t, []WallBreachedEvent{
		{
			EdgeRef: maps.EdgeRef{Row: 1, Col: 5, Edge: maps.EastEdge},
			Sides:   [2]air.Side{{Room: 1, Pressure: 1}, {Room: 4, Pressure: 1}},
			Merges:  []rooms.Merge{{From: 4, Into: 1}},
		},
	}, events)

	// The way from one side to the other went round by the door, and now goes straight.
	after, ok := ctx.mesh.Walk(from, to, nil)
	require.True(t, ok)
	assert.Less(t, after, before)
	assert.InDelta(t, to.Sub(from).Len(), after, 1)

	assert.False(t, Breach(ctx, 1, 5, maps.EastEdge), "there is nothing left on the edge")
	assert.Len(t, events, 1)
}

func TestBreachOfADoorTakesItsBodies(t *testing.T) {
	scene := newTestScene()
	ctx := scene.ctx
	doors := len(ctx.DoorCollection.Entities())

	require.True(t, Breach(ctx, 3, 5, maps.EastEdge))

	assert.Len(t, ctx.DoorCollection.Entities(), doors-2)
	assert.Equal(t, ctx.Rooms.At(3, 5), ctx.Rooms.At(3, 6))
}

func TestBreachOfTheHullOpensARoomToTheOutside(t *testing.T) {
	scene := newTestScene()
	ctx := scene.ctx

	var events []WallBreachedEvent
	ctx.WallBreached.Subscribe(func(e WallBreachedEvent) { events = append(events, e) })

	// The wall above the top left tile of room A, which only that tile has a body for.
	require.Len(t, bodiesNear(ctx, v(64+32, 64)), 1)
	require.True(t, Breach(ctx, 0, 1, maps.SouthEdge))

	assert.Empty(t, bodiesNear(ctx, v(64+32, 64)))
	assert.Empty(t, events[0].Merges)
	require.Len(t, ctx.Rooms.Openings(), 1)
	assert.Equal(t, maps.Tile{Row: 1, Col: 1}, ctx.Rooms.Openings()[0].Tile)
}

func TestBreachWhereNothingStandsDoesNothing(t *testing.T) {
	scene := newTestScene()
	ctx := scene.ctx
	base := ctx.Base

	assert.False(t, Breach(ctx, 2, 2, maps.EastEdge), "open floor")
	assert.False(t, Breach(ctx, 0, 0, maps.EastEdge), "off the base")
	assert.False(t, Breach(ctx, -5, 40, maps.SouthEdge), "off the map")
	assert.Same(t, base, ctx.Base)
}

func TestTheRoomsOfNodesFollowABreach(t *testing.T) {
	scene := newTestScene()
	ctx := scene.ctx

	check := func() {
		require.Len(t, ctx.nodeRooms, len(ctx.Base.NavigationGraph.Nodes))
		for i, node := range ctx.Base.NavigationGraph.Nodes {
			if node.Door {
				assert.Equal(t, rooms.Outside, ctx.nodeRooms[i])
			} else {
				assert.NotEqual(t, rooms.Outside, ctx.nodeRooms[i], "triangle %d at %v", i, node.Center)
			}
		}
	}

	check()
	require.True(t, Breach(ctx, 1, 5, maps.EastEdge))
	check()
}
