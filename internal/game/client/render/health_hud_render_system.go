package render

import (
	stdmath "math"
	"strconv"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
	"github.com/efritz/lunar-fever/internal/engine/window/rendering"
	"github.com/efritz/lunar-fever/internal/game/client"
	"github.com/efritz/lunar-fever/internal/game/world"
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

	// monitor is the air monitor beside the plate, and monitored what it was laid out for, so
	// that a frame on which none of it has changed formats and lays out nothing.
	monitor   []*rendering.PreparedText
	monitored airReading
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
		s.drawMonitor(entity, plate)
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

// airReading is what the air monitor says, in the whole numbers it shows, so that it is laid out
// again only when one of them changes.
type airReading struct {
	// Pressure is the pressure of the room in hundredths, and Suit the air left in the suit in
	// percent, or -1 for a body that wears none.
	Pressure int
	Suit     int
}

// readAir returns what the monitor shows for a pressure and for the air left in a suit, which is
// not asked for when there is none.
func readAir(pressure, suitLeft float32, suited bool) airReading {
	reading := airReading{Pressure: int(stdmath.Round(float64(pressure) * 100)), Suit: -1}
	if suited {
		reading.Suit = int(stdmath.Ceil(float64(suitLeft) * 100))
	}

	return reading
}

// monitorLines is what the monitor says: the pressure of the room and the oxygen in it, which is as
// much as the pressure is of a full atmosphere, and, for a body in a suit, the air left in it.
func (r airReading) lines() []string {
	lines := []string{"P " + strconv.Itoa(r.Pressure/100) + "." + twoDigits(r.Pressure%100) + "  O2 " + strconv.Itoa(r.Pressure) + "%"}
	if r.Suit >= 0 {
		lines = append(lines, "SUIT O2 "+strconv.Itoa(r.Suit)+"%")
	}

	return lines
}

func twoDigits(n int) string {
	if n < 10 {
		return "0" + strconv.Itoa(n)
	}

	return strconv.Itoa(n)
}

// drawMonitor draws the air monitor to the right of the plate of the health: the pressure where
// the body is and the oxygen in it, and the air left in the suit if it wears one.
func (s *healthHudRenderSystem) drawMonitor(player entity.Entity, plate math.Rect) {
	left, suited := world.SuitOxygen(s.World, player)
	reading := readAir(world.AirAround(s.World, player), left, suited)

	if reading != s.monitored || s.monitor == nil {
		s.monitored = reading
		s.monitor = s.monitor[:0]

		for i, line := range reading.lines() {
			s.monitor = append(s.monitor, s.Font.Prepare(
				plate.Max.X+healthHudPadding*2, plate.Max.Y-healthHudPadding-float32(i)*healthHudMonitorLine, line,
				rendering.WithTextScale(healthHudNumberScale),
				rendering.WithTextColor(monitorColor(reading, i)),
			))
		}
	}

	for _, line := range s.monitor {
		s.SpriteBatch.DrawPrepared(line)
	}
}

// healthHudMonitorLine is the height of a line of the monitor.
const healthHudMonitorLine = float32(12)

// monitorColor is the color of a line of the monitor: white where the air can be breathed, and
// red where it is thin, or where the air in a suit is low.
func monitorColor(r airReading, line int) rendering.Color {
	low := r.Pressure < int(world.BreathablePressure*100)
	if line == 1 {
		low = r.Suit < 20
	}

	if low {
		return rendering.Color{R: 1, G: 0.35, B: 0.3, A: 1}
	}

	return rendering.White
}
