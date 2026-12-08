package render

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/stretchr/testify/assert"
)

func TestHealthFraction(t *testing.T) {
	for _, c := range []struct {
		name      string
		health    float32
		maxHealth float32
		expected  float32
	}{
		{"full", 100, 100, 1},
		{"half", 50, 100, 0.5},
		{"dead", 0, 100, 0},
		{"hurt past death", -20, 100, 0},
		{"more than its most", 120, 100, 1},
		{"nothing to have", 10, 0, 0},
	} {
		t.Run(c.name, func(t *testing.T) {
			assert.Equal(t, c.expected, healthFraction(&world.HealthComponent{Health: c.health, MaxHealth: c.maxHealth}))
		})
	}
}

func TestHealthColorChangesAsHealthFalls(t *testing.T) {
	well, hurt, critical := healthColor(1), healthColor(0.5), healthColor(0.1)

	assert.NotEqual(t, well, hurt)
	assert.NotEqual(t, hurt, critical)
	assert.Equal(t, well, healthColor(healthHurtFraction), "a bar is green down to the fraction at which it is hurt")
	assert.Equal(t, hurt, healthColor(healthCriticalFraction), "and amber down to the one at which it is critical")
	assert.Equal(t, critical, healthColor(0))
}

func TestNpcHealthBarIsCenteredOverTheNpc(t *testing.T) {
	whole, left := npcHealthBar(math.Vector{X: 100, Y: 200}, 0.25)

	assert.Equal(t, float32(100), whole.Center().X)
	assert.Equal(t, npcHealthBarWidth, whole.Width())
	assert.Equal(t, npcHealthBarHeight, whole.Height())
	assert.Less(t, whole.Max.Y, float32(200)-24, "the bar clears the badge, which reaches 24 above the middle")

	assert.Equal(t, whole.Min, left.Min, "what is left is measured from the left end")
	assert.Equal(t, whole.Max.Y, left.Max.Y)
	assert.InDelta(t, npcHealthBarWidth/4, left.Width(), 0.001)
}

func TestHealthHudIsInsideTheWindow(t *testing.T) {
	plate, whole, left := healthHud(0.5)

	assert.Equal(t, healthHudMargin, plate.Min.X)
	assert.Equal(t, float32(constants.DisplayHeight)-healthHudMargin, plate.Max.Y)
	assert.True(t, plate.Contains(whole.Min) && plate.Contains(whole.Max), "the bar is on its plate")
	assert.GreaterOrEqual(t, plate.Max.X-whole.Max.X, healthHudNumberWidth, "with room beside it for the number")
	assert.InDelta(t, healthHudBarWidth/2, left.Width(), 0.001)
}

func TestHealthNumber(t *testing.T) {
	assert.Equal(t, 100, healthNumber(100))
	assert.Equal(t, 1, healthNumber(0.2), "a body with any health left is not shown as having none")
	assert.Equal(t, 0, healthNumber(0))
	assert.Equal(t, 0, healthNumber(-15))
}

func TestTheAirMonitorSaysThePressureOxygenAndSuit(t *testing.T) {
	assert.Equal(t, []string{"P 1.00  O2 100%"}, readAir(1, 0, false).lines())
	assert.Equal(t, []string{"P 0.07  O2 7%"}, readAir(0.07, 0, false).lines())
	assert.Equal(t, []string{"P 0.50  O2 50%", "SUIT O2 87%"}, readAir(0.5, 0.865, true).lines(), "the suit is rounded up, so that some air is never shown as none")

	assert.NotEqual(t, monitorColor(readAir(1, 0, false), 0), monitorColor(readAir(0.1, 0, false), 0), "thin air is another color")
	assert.NotEqual(t, monitorColor(readAir(1, 0.9, true), 1), monitorColor(readAir(1, 0.1, true), 1), "a suit that is nearly empty is another color")
}
