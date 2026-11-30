package render

import (
	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/window/rendering"
	"github.com/efritz/lunar-fever/internal/game/world"
)

const (
	// npcHealthBarWidth and npcHealthBarHeight are the size of the bar over an npc, and
	// npcHealthBarRise how far above the middle of the npc its top edge is. That clears
	// the head and the badge of the npc, which reach 24 units above its middle.
	npcHealthBarWidth  = float32(28)
	npcHealthBarHeight = float32(4)
	npcHealthBarRise   = float32(31)

	// healthHurtFraction and healthCriticalFraction are the fractions of its health below
	// which a bar turns from green to amber, and from amber to red.
	healthHurtFraction     = float32(0.6)
	healthCriticalFraction = float32(0.3)
)

// healthBarBacking is the color of the part of a health bar that stands for health lost.
var healthBarBacking = rendering.Color{0, 0, 0, 0.6}

// healthFraction returns how much of its health an entity has left, from zero to one.
func healthFraction(c *world.HealthComponent) float32 {
	if c.MaxHealth <= 0 {
		return 0
	}

	return max(0, min(1, c.Health/c.MaxHealth))
}

// healthColor returns the color of a bar that is the given fraction full: green for a body
// that is well, amber for one that is hurt, and red for one that is close to death.
func healthColor(fraction float32) rendering.Color {
	switch {
	case fraction < healthCriticalFraction:
		return rendering.Color{0.95, 0.25, 0.2, 1}
	case fraction < healthHurtFraction:
		return rendering.Color{1, 0.75, 0.1, 1}
	default:
		return rendering.Color{0.2, 0.9, 0.3, 1}
	}
}

// healthBar returns the whole of a bar, and the part of it, from the left, that stands for
// the given fraction of health.
func healthBar(x, y, w, h, fraction float32) (whole, left math.Rect) {
	whole = math.Rect{Min: math.Vector{X: x, Y: y}, Max: math.Vector{X: x + w, Y: y + h}}
	left = whole
	left.Max.X = x + w*fraction

	return whole, left
}

// npcHealthBar returns the bar of an npc whose middle is at the given position. The bar is
// centered over the npc and does not turn with it.
func npcHealthBar(position math.Vector, fraction float32) (whole, left math.Rect) {
	return healthBar(position.X-npcHealthBarWidth/2, position.Y-npcHealthBarRise, npcHealthBarWidth, npcHealthBarHeight, fraction)
}

// fillRect fills a rectangle with one color.
func fillRect(batch *rendering.SpriteBatch, r math.Rect, color rendering.Color) {
	batch.FillRect(r.Min.X, r.Min.Y, r.Width(), r.Height(), color)
}
