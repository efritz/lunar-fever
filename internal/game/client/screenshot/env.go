package screenshot

import (
	"fmt"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/window"
	"github.com/efritz/lunar-fever/internal/game/client"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/go-gl/glfw/v3.3/glfw"
)

// Env is what the actions of a script are done to: the engine's context, which holds the
// keyboard and the mouse, and the game, if the screen has one.
type Env struct {
	Ctx  *window.Context
	Game *client.GameContext
}

// Do does an action of a script, other than a screenshot, which the runner takes when every
// view is on the window.
func (e *Env) Do(a Action) error {
	switch a.Kind {
	case KindPress:
		e.Ctx.Keyboard.OnKeyChange(a.Key, glfw.Press)

	case KindRelease:
		e.Ctx.Keyboard.OnKeyChange(a.Key, glfw.Release)

	case KindButton:
		action := glfw.Press
		if a.Release {
			action = glfw.Release
		}

		e.Ctx.Mouse.OnButtonChange(a.Button, action)

	case KindType:
		for _, r := range a.Text {
			e.Ctx.Keyboard.OnChar(r)
		}

	case KindMouse:
		e.Ctx.Mouse.OnPositionChange(float64(a.Point.X), float64(a.Point.Y))

	case KindBreach:
		return e.breach(a.Point)

	case KindDebug:
		if e.Game == nil {
			return fmt.Errorf("debug needs a game on the screen")
		}

		e.Game.Debug.Only(a.Displays)

	case KindShot:
		return fmt.Errorf("a shot is taken by the runner and not done")

	default:
		return fmt.Errorf("unknown action %d", a.Kind)
	}

	return nil
}

// breach breaches the wall or door nearest a point of the window.
func (e *Env) breach(point math.Vector) error {
	if e.Game == nil {
		return fmt.Errorf("breach needs a game on the screen")
	}

	at := e.Game.Camera.Unproject(point)
	edge, ok := nearestBarrier(e.Game.TileMap, at)
	if !ok {
		return fmt.Errorf("no wall or door is at %v of the window, which is %v of the world", point, at)
	}

	if !world.Breach(e.Game.World, edge.Row, edge.Col, edge.Edge) {
		return fmt.Errorf("the wall at %v of the window could not be breached", point)
	}

	return nil
}

// nearestBarrier returns the wall or door nearest a point of the world among the four edges of
// the tile that the point is in, however far that is. It is not the pick of the debug
// overlay, which wants a mouse to be near a wall: a script gives a point and wants the wall
// that it is at.
func nearestBarrier(tileMap *maps.TileMap, point math.Vector) (maps.EdgeRef, bool) {
	// A point above or to the left of the map is still in a tile, which reaches the walls on
	// the top and left of the hull
	tile := maps.TileAt(point)
	offset := point.Sub(maps.TileOrigin(tile.Row, tile.Col))

	// In the order of maps.TileSides
	distances := [len(maps.TileSides)]float32{offset.Y, constants.TileSize - offset.Y, offset.X, constants.TileSize - offset.X}

	var (
		best         maps.EdgeRef
		bestDistance = float32(constants.TileSize)
		found        bool
	)
	for i, side := range maps.TileSides {
		edge := maps.EdgeOnSide(tile, side)
		if distances[i] >= bestDistance || !tileMap.HasBarrier(edge.Row, edge.Col, edge.Edge.Side()) {
			continue
		}

		best, bestDistance, found = edge, distances[i], true
	}

	return best, found
}
