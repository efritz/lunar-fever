package render

import (
	stdmath "math"
	"strconv"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
	"github.com/efritz/lunar-fever/internal/engine/window/rendering"
	"github.com/efritz/lunar-fever/internal/game/client"
)

const (
	// healthHudMargin is how far the display stands from the left and bottom of the window,
	// and healthHudPadding how far its plate reaches past the bar on every side.
	healthHudMargin  = float32(16)
	healthHudPadding = float32(4)

	// healthHudBarWidth and healthHudBarHeight are the size of the bar itself.
	healthHudBarWidth  = float32(120)
	healthHudBarHeight = float32(10)

	// healthHudNumberWidth is the room kept on the plate, right of the bar, for the number.
	healthHudNumberWidth = float32(30)
	healthHudNumberScale = float32(0.3)
)

// healthHudRenderSystem draws the health of the player in the bottom left corner of the
// window: a bar and the number it stands for. It is part of the interface, so it is drawn in
// the space of the window and stays put as the camera moves.
type healthHudRenderSystem struct {
	*client.GameContext

	// shown is the number last drawn and number its digits laid out, kept so that a frame on
	// which the number has not changed formats and lays out nothing.
	shown  int
	number *rendering.PreparedText
}

func NewHealthHudRenderSystem(ctx *client.GameContext) system.System {
	return &healthHudRenderSystem{GameContext: ctx, shown: -1}
}

func (s *healthHudRenderSystem) Process(elapsedMs int64) {
	for _, entity := range s.PlayerCollection.Entities() {
		healthComponent, ok := s.HealthComponentManager.GetComponent(entity)
		if !ok {
			continue
		}

		fraction := healthFraction(healthComponent)
		plate, whole, left := healthHud(fraction)

		if number := healthNumber(healthComponent.Health); number != s.shown || s.number == nil {
			s.shown = number
			s.number = s.Font.Prepare(
				whole.Max.X+healthHudPadding+2, whole.Max.Y, strconv.Itoa(number),
				rendering.WithTextScale(healthHudNumberScale),
				rendering.WithTextColor(rendering.White),
			)
		}

		s.SpriteBatch.Begin()
		fillRect(s.SpriteBatch, plate, healthBarBacking)
		fillRect(s.SpriteBatch, whole, healthBarBacking)
		fillRect(s.SpriteBatch, left, healthColor(fraction))
		s.SpriteBatch.DrawPrepared(s.number)
		s.SpriteBatch.End()
	}
}

// healthHud returns where the player's health is drawn in the window: the plate behind it,
// the whole of the bar, and the part of the bar that stands for the given fraction of
// health.
func healthHud(fraction float32) (plate, whole, left math.Rect) {
	x := healthHudMargin + healthHudPadding
	y := constants.DisplayHeight - healthHudMargin - healthHudPadding - healthHudBarHeight
	whole, left = healthBar(x, y, healthHudBarWidth, healthHudBarHeight, fraction)

	plate = math.Rect{
		Min: math.Vector{X: whole.Min.X - healthHudPadding, Y: whole.Min.Y - healthHudPadding},
		Max: math.Vector{X: whole.Max.X + healthHudPadding + healthHudNumberWidth, Y: whole.Max.Y + healthHudPadding},
	}

	return plate, whole, left
}

// healthNumber returns the health to show as a number. It is rounded up, so that a body
// with any health left is never shown as having none, and the dead are shown zero.
func healthNumber(health float32) int {
	if health <= 0 {
		return 0
	}

	return int(stdmath.Ceil(float64(health)))
}
