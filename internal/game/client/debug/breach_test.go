package debug

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
	"github.com/efritz/lunar-fever/internal/game/client"
	"github.com/efritz/lunar-fever/internal/game/client/clienttest"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPickBreachTarget(t *testing.T) {
	tileMap := clienttest.BreachMap()

	for _, tc := range []struct {
		name     string
		point    math.Vector
		expected maps.EdgeRef
		ok       bool
	}{
		{"west of an interior wall", math.Vector{X: 61, Y: 32}, maps.EdgeRef{0, 0, maps.EastEdge}, true},
		{"east of an interior wall", math.Vector{X: 67, Y: 32}, maps.EdgeRef{0, 0, maps.EastEdge}, true},
		{"on an interior wall", math.Vector{X: 64, Y: 32}, maps.EdgeRef{0, 0, maps.EastEdge}, true},

		{"inside the north hull", math.Vector{X: 32, Y: 5}, maps.EdgeRef{-1, 0, maps.SouthEdge}, true},
		{"outside the north hull, off the map", math.Vector{X: 32, Y: -5}, maps.EdgeRef{-1, 0, maps.SouthEdge}, true},
		{"inside the west hull", math.Vector{X: 5, Y: 96}, maps.EdgeRef{1, -1, maps.EastEdge}, true},
		{"outside the west hull, off the map", math.Vector{X: -5, Y: 96}, maps.EdgeRef{1, -1, maps.EastEdge}, true},
		{"inside the south hull", math.Vector{X: 96, Y: 123}, maps.EdgeRef{1, 1, maps.SouthEdge}, true},
		{"outside the south hull", math.Vector{X: 96, Y: 133}, maps.EdgeRef{1, 1, maps.SouthEdge}, true},
		{"inside the east hull", math.Vector{X: 123, Y: 96}, maps.EdgeRef{1, 1, maps.EastEdge}, true},
		{"outside the east hull", math.Vector{X: 133, Y: 96}, maps.EdgeRef{1, 1, maps.EastEdge}, true},

		// Both edges are walled and equally near: south comes before east.
		{"the diagonal of a corner of the hull", math.Vector{X: 118, Y: 118}, maps.EdgeRef{1, 1, maps.SouthEdge}, true},
		{"the diagonal of the corner at the origin", math.Vector{X: 10, Y: 10}, maps.EdgeRef{-1, 0, maps.SouthEdge}, true},
		{"off the diagonal of a corner", math.Vector{X: 120, Y: 118}, maps.EdgeRef{1, 1, maps.EastEdge}, true},

		// The south edge of the tile is nearer and has nothing on it.
		{"a corner with one edge open", math.Vector{X: 54, Y: 60}, maps.EdgeRef{0, 0, maps.EastEdge}, true},

		{"the middle of a tile", math.Vector{X: 32, Y: 32}, maps.EdgeRef{}, false},
		{"just out of reach of a wall", math.Vector{X: 64 - breachPickDistance - 1, Y: 32}, maps.EdgeRef{}, false},
		{"an open edge between floor tiles", math.Vector{X: 62, Y: 96}, maps.EdgeRef{}, false},
		{"far off the map", math.Vector{X: 500, Y: -500}, maps.EdgeRef{}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			target, ok := pickBreachTarget(tileMap, tc.point)
			assert.Equal(t, tc.ok, ok)
			assert.Equal(t, tc.expected, target)

			// The same point picks the same edge every time.
			again, _ := pickBreachTarget(tileMap, tc.point)
			assert.Equal(t, target, again)
		})
	}
}

// What is picked is what world.Breach takes: every target stands on a barrier.
func TestPickBreachTargetOnlyPicksBarriers(t *testing.T) {
	tileMap := maps.NewTestMap()

	picked := 0
	for y := float32(-32); y < float32(tileMap.Height()*64+32); y += 7 {
		for x := float32(-32); x < float32(tileMap.Width()*64+32); x += 7 {
			target, ok := pickBreachTarget(tileMap, math.Vector{X: x, Y: y})
			if !ok {
				continue
			}

			picked++
			require.True(t, tileMap.HasBarrier(target.Row, target.Col, target.Edge.Side()), "target %+v at (%v, %v)", target, x, y)
			assert.LessOrEqual(t, edgeMark(target).DistanceTo(math.Vector{X: x, Y: y}), breachPickDistance, "target %+v at (%v, %v)", target, x, y)
		}
	}
	assert.NotZero(t, picked)
}

func TestBreachTargetMarkIsThePortalMarkOfItsEdge(t *testing.T) {
	target := maps.EdgeRef{Row: -1, Col: 2, Edge: maps.SouthEdge}
	assert.Equal(t, edgeMark(maps.EdgeRef{Row: -1, Col: 2, Edge: maps.SouthEdge}), edgeMark(target))
	assert.InDelta(t, 0, edgeMark(target).Center().Y, 1e-5, "the north hull of the top row lies along the top of the map")
}

func TestBreachKeySystem(t *testing.T) {
	ctx := clienttest.BreachGameContext(t)
	s := NewBreachKeySystem(ctx)

	var events []world.WallBreachedEvent
	ctx.WallBreached.Subscribe(func(e world.WallBreachedEvent) { events = append(events, e) })

	// Over the interior wall with the overlay off, the key does nothing
	clienttest.Point(ctx, 61, 32)
	clienttest.Press(ctx, breachKey)
	s.Process(8)
	assert.Empty(t, events)
	assert.True(t, ctx.TileMap.EdgeIs(0, 0, maps.EastEdge, maps.EdgeWall))

	// With the overlay on and no key, nothing either
	ctx.Debug.Show(client.DebugBreach)
	clienttest.Release(ctx, breachKey)
	s.Process(8)
	assert.Empty(t, events)

	// In the middle of a tile there is no wall to take
	clienttest.Point(ctx, 32, 32)
	clienttest.Press(ctx, breachKey)
	s.Process(8)
	assert.Empty(t, events)

	base := ctx.Base
	clienttest.Release(ctx, breachKey)
	clienttest.Point(ctx, 61, 32)
	clienttest.Press(ctx, breachKey)
	s.Process(8)
	require.Len(t, events, 1)
	assert.Equal(t, 0, events[0].Row)
	assert.Equal(t, 0, events[0].Col)
	assert.Equal(t, maps.EastEdge, events[0].Edge)
	assert.True(t, ctx.TileMap.EdgeIs(0, 0, maps.EastEdge, maps.EdgeOpen))
	assert.NotSame(t, base, ctx.Base, "the world has a new mesh, which is why nothing in the game keeps the old one")

	// Holding the key does not breach again, and neither does a press where the wall was
	ctx.Keyboard.Update()
	s.Process(8)
	clienttest.Release(ctx, breachKey)
	clienttest.Press(ctx, breachKey)
	s.Process(8)
	assert.Len(t, events, 1)
}

// The wall on the north of the top row is the south edge of a row that is off the map.
func TestBreachKeySystemBreachesTheHullAtTheSideOfTheMap(t *testing.T) {
	ctx := clienttest.BreachGameContext(t)
	ctx.Debug.Show(client.DebugBreach)
	s := NewBreachKeySystem(ctx)

	var events []world.WallBreachedEvent
	ctx.WallBreached.Subscribe(func(e world.WallBreachedEvent) { events = append(events, e) })

	bodies := len(ctx.PhysicsCollection.Entities())
	require.True(t, ctx.TileMap.HasBarrier(-1, 1, maps.SouthEdge.Side()))

	clienttest.Point(ctx, 96, 4)
	clienttest.Press(ctx, breachKey)
	s.Process(8)

	require.Len(t, events, 1)
	assert.Equal(t, -1, events[0].Row)
	assert.Equal(t, 1, events[0].Col)
	assert.Equal(t, maps.SouthEdge, events[0].Edge)
	assert.False(t, ctx.TileMap.HasBarrier(-1, 1, maps.SouthEdge.Side()))
	assert.Less(t, len(ctx.PhysicsCollection.Entities()), bodies, "the body of the wall is gone with it")
}

func TestBreachShakesTheCamera(t *testing.T) {
	ctx := clienttest.BreachGameContext(t)
	system.Init(NewBreachFeedbackSystem(ctx))

	before := ctx.Camera.Bounds()
	ctx.CameraDirector.Process(8)
	assert.Equal(t, before, ctx.Camera.Bounds(), "the camera is still before a breach")

	// Nothing stands on the edge, so nothing is breached and nothing shakes
	require.False(t, world.Breach(ctx.World, 1, 0, maps.EastEdge))
	assert.Zero(t, ctx.CameraDirector.Shake())

	// The shake answers a breach however it was made, not only the key
	require.True(t, world.Breach(ctx.World, 0, 0, maps.EastEdge))
	assert.Equal(t, breachShakeMagnitude, ctx.CameraDirector.Shake())

	for range 8 {
		ctx.CameraDirector.Process(8)
	}
	assert.NotEqual(t, before, ctx.Camera.Bounds())

	// It dies away
	for range int(breachShakeMagnitude) {
		ctx.CameraDirector.Process(8)
	}
	settled := ctx.Camera.Bounds()
	ctx.CameraDirector.Process(8)
	assert.Equal(t, settled, ctx.Camera.Bounds())
}
