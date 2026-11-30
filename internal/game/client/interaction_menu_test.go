package client

import (
	stdmath "math"
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/stretchr/testify/assert"
)

func TestWedgeAt(t *testing.T) {
	up, right, down, left := math.Vector{Y: -30}, math.Vector{X: 30}, math.Vector{Y: 30}, math.Vector{X: -30}

	for _, tc := range []struct {
		name     string
		offset   math.Vector
		wedges   int
		expected int
	}{
		{"no wedges", up, 0, -1},
		{"the middle", math.Vector{X: 3, Y: -4}, 4, -1},
		{"one wedge is the whole ring", down, 1, 0},
		{"two: the top half", up, 2, 0},
		{"two: the top half, off to one side", math.Vector{X: -30, Y: -1}, 2, 0},
		{"two: the bottom half", down, 2, 1},
		{"two: the bottom half, off to one side", math.Vector{X: -30, Y: 1}, 2, 1},
		{"four: up", up, 4, 0},
		{"four: clockwise to the right", right, 4, 1},
		{"four: down", down, 4, 2},
		{"four: left", left, 4, 3},
		{"four: just left of straight up", math.Vector{X: -1, Y: -30}, 4, 0},
		{"three: up", up, 3, 0},
		{"three: down and right", math.Vector{X: 30, Y: 20}, 3, 1},
		{"three: down and left", math.Vector{X: -30, Y: 20}, 3, 2},
		{"far past the ring", math.Vector{X: 5000}, 4, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.expected, WedgeAt(tc.offset, tc.wedges, 10))
		})
	}
}

func TestEveryWedgeIsFoundAtItsOwnAngle(t *testing.T) {
	for wedges := 1; wedges <= 8; wedges++ {
		for wedge := range wedges {
			offset := math.UnitVector(WedgeAngle(wedge, wedges)).Muls(50)
			assert.Equal(t, wedge, WedgeAt(offset, wedges, 10), "%d of %d", wedge, wedges)
		}

		assert.InDelta(t, 2*stdmath.Pi, float64(wedges)*float64(WedgeSweep(wedges)), 1e-5)
	}
}

func TestInteractionMenuChoosesWhatTheMousePointsAt(t *testing.T) {
	menu := NewInteractionMenu()
	assert.False(t, menu.Open())
	_, ok := menu.Chosen()
	assert.False(t, ok)

	target := world.Interactable{Position: math.Vector{X: 200, Y: 300}}
	menu.Show(target, []world.Choice{
		{Action: world.ActionLockDoor, Enabled: false},
		{Action: world.ActionUnlockDoor, Enabled: true},
	})
	assert.True(t, menu.Open())
	assert.Equal(t, -1, menu.Highlighted)
	_, ok = menu.Chosen()
	assert.False(t, ok, "nothing is pointed at")

	menu.Point(math.Vector{X: 200, Y: 340})
	assert.Equal(t, 1, menu.Highlighted)
	action, ok := menu.Chosen()
	assert.True(t, ok)
	assert.Equal(t, world.ActionUnlockDoor, action)

	menu.Point(math.Vector{X: 200, Y: 260})
	assert.Equal(t, 0, menu.Highlighted)
	_, ok = menu.Chosen()
	assert.False(t, ok, "it cannot be done")

	menu.Point(math.Vector{X: 202, Y: 301})
	assert.Equal(t, -1, menu.Highlighted, "back on the middle")

	menu.Point(math.Vector{X: 200, Y: 340})
	menu.Close()
	assert.False(t, menu.Open())
	_, ok = menu.Chosen()
	assert.False(t, ok)
}
