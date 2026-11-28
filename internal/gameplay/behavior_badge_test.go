package gameplay

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/gameplay/world"
	"github.com/stretchr/testify/assert"
)

func TestBehaviorColors(t *testing.T) {
	behaviors := []world.NpcBehavior{
		world.NpcBehaviorReroute,
		world.NpcBehaviorWait,
		world.NpcBehaviorHold,
		world.NpcBehaviorShove,
	}

	// Every behavior has an opaque badge color of its own
	colors := map[[3]float32]world.NpcBehavior{}
	for _, behavior := range behaviors {
		c := behaviorColor(behavior)
		assert.Equal(t, float32(1), c.A)

		key := [3]float32{c.R, c.G, c.B}
		_, dup := colors[key]
		assert.False(t, dup, "behavior %d shares a color", behavior)
		colors[key] = behavior
	}
}

func TestBehaviorColorOfUnknownBehavior(t *testing.T) {
	assert.Equal(t, behaviorColor(world.NpcBehaviorReroute), behaviorColor(world.NpcBehavior(42)))
}

func TestBehaviorBadgePosition(t *testing.T) {
	x, y := behaviorBadgePosition(math.Vector{X: 100, Y: 200})
	assert.Equal(t, float32(110), x)
	assert.Equal(t, float32(176), y)
}
