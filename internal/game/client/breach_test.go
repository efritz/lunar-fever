package client

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
	"github.com/efritz/lunar-fever/internal/engine/window"
	"github.com/efritz/lunar-fever/internal/engine/window/input"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/maps/navmesh"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/efritz/lunar-fever/internal/game/world/level"
	"github.com/go-gl/glfw/v3.3/glfw"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// breachTestMap returns a block of floor two tiles on a side in the top left corner of a
// map, so that the hull on its north and west lies along the sides of the map and the hull
// on its south and east does not. A wall stands between the two tiles of its top row.
//
//	      col 0   col 1
//	row 0   .   |   .
//	row 1   .       .
func breachTestMap() *maps.TileMap {
	m := maps.NewTileMap(3, 3)
	for row := range 2 {
		for col := range 2 {
			m.AddFloor(row, col)
		}
	}
	m.SetEdge(0, 0, maps.EastEdge, maps.EdgeWall)

	return m
}

func TestPickBreachTarget(t *testing.T) {
	tileMap := breachTestMap()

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

// breachGameContext returns a game context over the breach test map, with its walls built.
func breachGameContext(t *testing.T) *GameContext {
	t.Helper()

	engineCtx := &window.Context{
		InputContext: input.Context{Keyboard: input.NewKeyboardState(), Mouse: input.NewMouseState()},
	}
	tileMap := breachTestMap()
	ctx := NewGameContext(engineCtx, tileMap, navmesh.Construct(tileMap))
	level.Populate(ctx.World, level.Level{TileMap: tileMap, Player: math.Vector{X: 32, Y: 96}})

	return ctx
}

// point puts the mouse on a point of the world.
func point(ctx *GameContext, x, y float32) {
	ctx.Mouse.OnPositionChange(float64(x), float64(y))
	ctx.Mouse.Update()
}

func TestBreachKeySystem(t *testing.T) {
	ctx := breachGameContext(t)
	s := NewBreachKeySystem(ctx)

	var events []world.WallBreachedEvent
	ctx.WallBreached.Subscribe(func(e world.WallBreachedEvent) { events = append(events, e) })

	// Over the interior wall with the overlay off, the key does nothing
	point(ctx, 61, 32)
	press(ctx, breachKey)
	s.Process(8)
	assert.Empty(t, events)
	assert.True(t, ctx.TileMap.EdgeIs(0, 0, maps.EastEdge, maps.EdgeWall))

	// With the overlay on and no key, nothing either
	ctx.Debug = true
	release(ctx, breachKey)
	s.Process(8)
	assert.Empty(t, events)

	// In the middle of a tile there is no wall to take
	point(ctx, 32, 32)
	press(ctx, breachKey)
	s.Process(8)
	assert.Empty(t, events)

	base := ctx.Base
	release(ctx, breachKey)
	point(ctx, 61, 32)
	press(ctx, breachKey)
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
	release(ctx, breachKey)
	press(ctx, breachKey)
	s.Process(8)
	assert.Len(t, events, 1)
}

// The wall on the north of the top row is the south edge of a row that is off the map.
func TestBreachKeySystemBreachesTheHullAtTheSideOfTheMap(t *testing.T) {
	ctx := breachGameContext(t)
	ctx.Debug = true
	s := NewBreachKeySystem(ctx)

	var events []world.WallBreachedEvent
	ctx.WallBreached.Subscribe(func(e world.WallBreachedEvent) { events = append(events, e) })

	bodies := len(ctx.PhysicsCollection.Entities())
	require.True(t, ctx.TileMap.HasBarrier(-1, 1, maps.SouthEdge.Side()))

	point(ctx, 96, 4)
	press(ctx, breachKey)
	s.Process(8)

	require.Len(t, events, 1)
	assert.Equal(t, -1, events[0].Row)
	assert.Equal(t, 1, events[0].Col)
	assert.Equal(t, maps.SouthEdge, events[0].Edge)
	assert.False(t, ctx.TileMap.HasBarrier(-1, 1, maps.SouthEdge.Side()))
	assert.Less(t, len(ctx.PhysicsCollection.Entities()), bodies, "the body of the wall is gone with it")
}

func TestBreachShakesTheCamera(t *testing.T) {
	ctx := breachGameContext(t)
	system.Init(NewBreachFeedbackSystem(ctx))

	before := ctx.Camera.Bounds()
	ctx.CameraDirector.Process(8)
	assert.Equal(t, before, ctx.Camera.Bounds(), "the camera is still before a breach")

	// Nothing stands on the edge, so nothing is breached and nothing shakes
	require.False(t, world.Breach(ctx.World, 1, 0, maps.EastEdge))
	assert.Zero(t, ctx.CameraDirector.currentMagnitude)

	// The shake answers a breach however it was made, not only the key
	require.True(t, world.Breach(ctx.World, 0, 0, maps.EastEdge))
	assert.Equal(t, breachShakeMagnitude, ctx.CameraDirector.currentMagnitude)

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

// The systems of a game are wired so that the key breaches and the breach shakes.
func TestGameplayBreachesWithTheKey(t *testing.T) {
	engineCtx := &window.Context{
		InputContext: input.Context{Keyboard: input.NewKeyboardState(), Mouse: input.NewMouseState()},
	}
	tileMap := breachTestMap()
	g := newGameplay(engineCtx, nil, level.Level{TileMap: tileMap, Player: math.Vector{X: 32, Y: 96}})
	g.updateSystemManager.Init()

	g.Debug = true
	g.Mouse.OnPositionChange(61, 32)
	g.Mouse.Update()
	g.Keyboard.OnKeyChange(glfw.KeyX, glfw.Press)
	g.Keyboard.Update()

	base := g.Base
	g.Update(8, true)

	assert.True(t, tileMap.EdgeIs(0, 0, maps.EastEdge, maps.EdgeOpen))
	assert.NotSame(t, base, g.Base)
	assert.Greater(t, g.CameraDirector.currentMagnitude, float32(0))
}
