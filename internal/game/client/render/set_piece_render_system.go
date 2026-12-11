package render

import (
	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
	"github.com/efritz/lunar-fever/internal/engine/window/rendering"
	"github.com/efritz/lunar-fever/internal/game/client"
	"github.com/efritz/lunar-fever/internal/game/client/maprender"
	"github.com/efritz/lunar-fever/internal/game/maps"
)

// setPieceHalfSize is half the width and height a receiving locker or terminal is drawn with,
// in the middle of its tile: about half a tile, as the editor draws it.
const setPieceHalfSize = float32(constants.TileSize / 4)

// setPieceRimWidth is how far the rim of a set piece with no sprite reaches in from its edge.
const setPieceRimWidth = float32(3)

// alarmHalfSize is half the side of the button of an alarm, which is drawn against the face of
// its wall, and raisedAlarmBlinkMs how long a blink of one that is raised lasts, lit and then not.
const (
	alarmHalfSize      = float32(10)
	raisedAlarmBlinkMs = int64(500)
)

// raisedAlarmColor is the middle of an alarm that has been raised, while it is lit.
var raisedAlarmColor = rendering.Color{1, 0.15, 0.1, 1}

// setPieceRenderSystem draws the receiving lockers, the racks of suits, the terminals, and the alarms of the base, each as the
// sprite of its item, or as a square of its color if its kind has none. An alarm is smaller, and
// drawn against the wall it is a button on. They are not solid, so
// bodies cross them, and are drawn under the bodies.
type setPieceRenderSystem struct {
	*client.GameContext
}

func NewSetPieceRenderSystem(ctx *client.GameContext) system.System {
	return &setPieceRenderSystem{GameContext: ctx}
}

func (s *setPieceRenderSystem) Process(elapsedMs int64) {
	view := s.Camera.Bounds()

	s.SpriteBatch.Begin()

	for _, locker := range s.Lockers() {
		kind := maps.ItemLocker
		if locker.Rack {
			kind = maps.ItemRack
		}

		s.draw(view, kind, locker.Position)
	}

	for _, terminal := range s.Terminals() {
		s.draw(view, maps.ItemTerminal, terminal.Position)
	}

	// An alarm is a button on its wall, and one that is raised blinks red in its middle. The blink
	// is worked out from the clock of the world, so it stops with the world under the radial menu.
	lit := s.Clock()%raisedAlarmBlinkMs < raisedAlarmBlinkMs/2
	for _, alarm := range s.Alarms() {
		at := alarm.Button.Sub(alarm.Wall.Direction().Muls(alarmHalfSize))
		s.drawSized(view, maps.ItemAlarm, at, alarmHalfSize)
		if alarm.Raised && lit {
			half := alarmHalfSize / 2
			s.SpriteBatch.FillRect(at.X-half, at.Y-half, 2*half, 2*half, raisedAlarmColor)
		}
	}

	s.SpriteBatch.End()
}

// draw draws an item of a kind with its middle at a position, if any of it is in view.
func (s *setPieceRenderSystem) draw(view math.Rect, kind maps.ItemKind, at math.Vector) {
	s.drawSized(view, kind, at, setPieceHalfSize)
}

// drawSized draws an item of a kind as a square with its middle at a position and half a side of
// half, if any of it is in view.
func (s *setPieceRenderSystem) drawSized(view math.Rect, kind maps.ItemKind, at math.Vector, half float32) {
	if !view.Intersects(math.BoundsOf(
		math.Vector{X: at.X - half, Y: at.Y - half},
		math.Vector{X: at.X + half, Y: at.Y + half},
	)) {
		return
	}

	if texture, ok := s.Sprites.Item(kind); ok {
		s.SpriteBatch.Draw(texture, at.X-half, at.Y-half, 2*half, 2*half)
		return
	}

	s.SpriteBatch.FillRect(at.X-half, at.Y-half, 2*half, 2*half, objectRimColor)
	s.SpriteBatch.FillRect(
		at.X-half+setPieceRimWidth, at.Y-half+setPieceRimWidth,
		2*(half-setPieceRimWidth), 2*(half-setPieceRimWidth),
		maprender.ItemColor(kind),
	)
}
