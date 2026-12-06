// Package clienttest builds what the tests of the game's systems start from: a game context
// with no window behind it, whose keyboard and mouse the test works directly.
package clienttest

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/core/audio"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/engine/window"
	windowaudio "github.com/efritz/lunar-fever/internal/engine/window/audio"
	"github.com/efritz/lunar-fever/internal/engine/window/input"
	"github.com/efritz/lunar-fever/internal/game/client"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/maps/navmesh"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/efritz/lunar-fever/internal/game/world/level"
	"github.com/go-gl/glfw/v3.3/glfw"
)

// EngineContext returns an engine context with a keyboard and a mouse and no window, and
// nothing to play sounds on (see RecordAudio).
func EngineContext() *window.Context {
	return &window.Context{
		InputContext: input.Context{Keyboard: input.NewKeyboardState(), Mouse: input.NewMouseState()},
	}
}

// RecordAudio has the sounds of a game played to a recorder, which it returns, for a test to
// look at what the game asked for.
func RecordAudio(ctx *client.GameContext) *audio.Recorder {
	recorder := &audio.Recorder{}
	ctx.AudioContext = windowaudio.NewContext(recorder)

	return recorder
}

// GameContext returns a game context over an empty map with a player in it.
func GameContext(t *testing.T) (*client.GameContext, entity.Entity) {
	t.Helper()

	tileMap := maps.NewTileMap(4, 4)
	ctx := client.NewGameContext(EngineContext(), tileMap, navmesh.Construct(tileMap))

	return ctx, world.CreatePlayer(ctx.World, math.Vector{X: 100, Y: 100})
}

// BreachGameContext returns a game context over the breach map, with its walls built and a
// player on its bottom row.
func BreachGameContext(t *testing.T) *client.GameContext {
	t.Helper()

	tileMap := BreachMap()
	ctx := client.NewGameContext(EngineContext(), tileMap, navmesh.Construct(tileMap))
	level.Populate(ctx.World, BreachLevel(tileMap))

	return ctx
}

// DoorGameContext returns a game context over the door map, with its walls built and a
// player in the bottom left tile, beside the door. The rover is far off the map, out of
// the player's reach.
func DoorGameContext(t *testing.T) (*client.GameContext, entity.Entity) {
	t.Helper()

	tileMap := DoorMap()
	ctx := client.NewGameContext(EngineContext(), tileMap, navmesh.Construct(tileMap))
	level.Populate(ctx.World, level.Level{TileMap: tileMap, Player: maps.TileCenter(1, 1), Rovers: []math.Vector{{X: 1000, Y: 1000}}})

	return ctx, ctx.PlayerCollection.Entities()[0]
}

// DoorMapDoor is the door of the door map. Its doorway is centered on (128, 96).
var DoorMapDoor = maps.EdgeRef{Row: 1, Col: 1, Edge: maps.EastEdge}

// DoorMap returns two rooms of two tiles each, side by side, with a door between their
// bottom tiles.
//
//	      col 0   col 1   col 2   col 3
//	row 0   .       .   |   .       .
//	row 1   .       .   D   .       .
func DoorMap() *maps.TileMap {
	m := maps.NewTileMap(5, 3)
	for row := range 2 {
		for col := range 4 {
			m.AddFloor(row, col)
		}
	}
	m.SetEdge(0, 1, maps.EastEdge, maps.EdgeWall)
	m.SetEdge(1, 1, maps.EastEdge, maps.EdgeWall)
	m.SetEdge(DoorMapDoor.Row, DoorMapDoor.Col, DoorMapDoor.Edge, maps.EdgeDoor)

	return m
}

// BreachLevel returns a level over the breach map with the player on its bottom row.
func BreachLevel(tileMap *maps.TileMap) level.Level {
	return level.Level{TileMap: tileMap, Player: math.Vector{X: 32, Y: 96}}
}

// BreachMap returns a block of floor two tiles on a side in the top left corner of a
// map, so that the hull on its north and west lies along the sides of the map and the hull
// on its south and east does not. A wall stands between the two tiles of its top row.
//
//	      col 0   col 1
//	row 0   .   |   .
//	row 1   .       .
func BreachMap() *maps.TileMap {
	m := maps.NewTileMap(3, 3)
	for row := range 2 {
		for col := range 2 {
			m.AddFloor(row, col)
		}
	}
	m.SetEdge(0, 0, maps.EastEdge, maps.EdgeWall)

	return m
}

// Press makes a key newly down on the next update.
func Press(ctx *client.GameContext, key glfw.Key) {
	ctx.Keyboard.OnKeyChange(key, glfw.Press)
	ctx.Keyboard.Update()
}

func Release(ctx *client.GameContext, key glfw.Key) {
	ctx.Keyboard.OnKeyChange(key, glfw.Release)
	ctx.Keyboard.Update()
}

// Point puts the mouse on a point of the window, which is the same point of the world while
// the camera is where it starts.
func Point(ctx *client.GameContext, x, y float32) {
	ctx.Mouse.OnPositionChange(float64(x), float64(y))
	ctx.Mouse.Update()
}
